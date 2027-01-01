package model

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"path"
	"path/filepath"

	"github.com/bodgit/sevenzip"
)

const maxArchiveWorkerFrame = 16 << 20

type SevenZipWorkerRequest struct {
	Path      string
	Extract   bool
	Selection []string
}
type SevenZipWorkerResponse struct {
	Entries       []ArchiveEntry
	Total, Packed uint64
	Error         string
}

func archiveFrameWrite(w io.Writer, v any) error {
	b, e := json.Marshal(v)
	if e != nil {
		return e
	}
	if len(b) == 0 || len(b) > maxArchiveWorkerFrame {
		return errors.New("Archive manifest exceeds worker limit")
	}
	var header [4]byte
	binary.LittleEndian.PutUint32(header[:], uint32(len(b)))
	if _, e = io.Copy(w, io.MultiReader(bytes.NewReader(header[:]), bytes.NewReader(b))); e != nil {
		return e
	}
	return nil
}
func archiveFrameRead(r io.Reader, v any) error {
	var header [4]byte
	if _, e := io.ReadFull(r, header[:]); e != nil {
		return e
	}
	n := binary.LittleEndian.Uint32(header[:])
	if n == 0 || n > maxArchiveWorkerFrame {
		return errors.New("Invalid archive worker frame")
	}
	b := make([]byte, n)
	if _, e := io.ReadFull(r, b); e != nil {
		return e
	}
	return json.Unmarshal(b, v)
}
func WriteSevenZipRequest(w io.Writer, p string, extract bool, selection []string) error {
	return archiveFrameWrite(w, SevenZipWorkerRequest{Path: p, Extract: extract, Selection: selection})
}
func ReadSevenZipResponse(r io.Reader, p string) (Archive, error) {
	a := Archive{Path: p, Format: "7z"}
	var v SevenZipWorkerResponse
	if e := archiveFrameRead(r, &v); e != nil {
		return a, e
	}
	if v.Error != "" {
		return a, errors.New(v.Error)
	}
	total, e := validateStreamEntries(v.Entries)
	if e != nil {
		return a, e
	}
	if total != v.Total || v.Packed > MaxArchiveBytes {
		return a, errors.New("Invalid archive worker manifest")
	}
	a.Entries = v.Entries
	a.Total = total
	a.Compressed = v.Packed
	return a, nil
}

// The GUI starts this parser in a single process Windows job with a hard memory
// limit before sending its request. This worker is read-only: all entry data
// goes to a private pipe; no destination path or file write is accepted.
func RunSevenZipWorker(in io.Reader, out io.Writer) error {
	var req SevenZipWorkerRequest
	if e := archiveFrameRead(in, &req); e != nil {
		return e
	}
	fail := func(e error) error { return archiveFrameWrite(out, SevenZipWorkerResponse{Error: e.Error()}) }
	if !filepath.IsAbs(req.Path) || ArchiveFormat(req.Path) != "7z" || len(req.Selection) > MaxArchiveEntries || !req.Extract && req.Selection != nil {
		return fail(errors.New("Invalid 7z request"))
	}
	for _, n := range req.Selection {
		v, e := archiveName(n)
		if e != nil || v != n {
			return fail(errors.New("Invalid selected archive name"))
		}
	}
	f, packed, e := openStreamFile(req.Path)
	if e != nil {
		return fail(e)
	}
	defer f.Close()
	var signature [6]byte
	if _, e = f.ReadAt(signature[:], 0); e != nil || signature != [6]byte{0x37, 0x7a, 0xbc, 0xaf, 0x27, 0x1c} {
		return fail(errors.New("Not a standalone 7z archive"))
	}
	z, e := sevenzip.NewReader(f, packed)
	if e != nil {
		return fail(fmt.Errorf("7z directory: %w", e))
	}
	if len(z.File) > MaxArchiveEntries {
		return fail(errors.New("Archive exceeds 20,000 entries"))
	}
	response := SevenZipWorkerResponse{Packed: uint64(packed)}
	for _, v := range z.File {
		n, e := archiveName(v.Name)
		if e != nil {
			return fail(e)
		}
		dir := v.FileInfo().IsDir()
		if (!dir && !v.Mode().IsRegular()) || v.Attributes&0x400 != 0 {
			return fail(fmt.Errorf("Unsupported special 7z entry: %q", n))
		}
		response.Entries = append(response.Entries, ArchiveEntry{Name: n, Directory: dir, Size: v.UncompressedSize, Modified: v.Modified})
	}
	response.Total, e = validateStreamEntries(response.Entries)
	if e != nil {
		return fail(e)
	}
	selected := archiveSelectionSet(req.Selection)
	if req.Extract && req.Selection != nil {
		if len(req.Selection) == 0 {
			return fail(errors.New("Nothing selected"))
		}
		found := map[string]bool{}
		for _, v := range response.Entries {
			for n := v.Name; n != "." && n != ""; n = path.Dir(n) {
				if selected[n] {
					found[n] = true
				}
			}
		}
		for _, n := range req.Selection {
			if !found[n] {
				return fail(errors.New("Selected archive item no longer exists"))
			}
		}
	}
	if e = archiveFrameWrite(out, response); e != nil {
		return e
	}
	if !req.Extract {
		return nil
	}
	for i, v := range response.Entries {
		if v.Directory || req.Selection != nil && !archiveEntrySelectedMap(v.Name, selected) {
			continue
		}
		f := z.File[i]
		rc, e := f.Open()
		if e != nil {
			return e
		}
		checksum := crc32.NewIEEE()
		n, e := io.CopyN(io.MultiWriter(out, checksum), rc, int64(v.Size))
		ce := rc.Close()
		if e == nil {
			e = ce
		}
		if e != nil {
			return e
		}
		if uint64(n) != v.Size {
			return errors.New("7z entry size mismatch")
		}
		if f.CRC32 != 0 && checksum.Sum32() != f.CRC32 {
			return errors.New("7z entry CRC mismatch")
		}
	}
	return nil
}

// The host, not the parser, owns destination I/O. finish verifies worker EOF
// and successful exit before the extraction can be committed.
func ExtractSevenZipResponse(ctx context.Context, source, parent string, selection []string, a Archive, in io.Reader, finish func() error, emit func(ArchiveProgress)) (string, error) {
	selected := archiveSelectionSet(selection)
	return extractStreamChecked(ctx, source, parent, a, selection, emit, func(visit tarVisit) error {
		for _, v := range a.Entries {
			if e := ctx.Err(); e != nil {
				return e
			}
			var r io.Reader
			if !v.Directory && (selection == nil || archiveEntrySelectedMap(v.Name, selected)) {
				r = io.LimitReader(in, int64(v.Size))
			}
			if e := visit(v, r); e != nil {
				return e
			}
		}
		return finish()
	})
}
