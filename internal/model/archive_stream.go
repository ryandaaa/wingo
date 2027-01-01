package model

import (
	"archive/tar"
	"bufio"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

// ArchiveFormat uses explicit extensions; each parser independently validates
// the actual archive container. A gzip stream alone is not claimed as a tar.
func ArchiveFormat(p string) string {
	n := strings.ToLower(filepath.Base(p))
	switch {
	case strings.HasSuffix(n, ".tar.gz"), strings.HasSuffix(n, ".tgz"):
		return "tar.gz"
	case strings.HasSuffix(n, ".tar"):
		return "tar"
	case strings.HasSuffix(n, ".7z"):
		return "7z"
	case strings.HasSuffix(n, ".zip"):
		return "zip"
	}
	return ""
}

func IsBrowseArchive(p string) bool { return ArchiveFormat(p) != "" }

func ArchiveBase(p string) string {
	n := filepath.Base(p)
	if strings.HasSuffix(strings.ToLower(n), ".tar.gz") {
		return n[:len(n)-7]
	}
	return strings.TrimSuffix(n, filepath.Ext(n))
}

// ZIP has independently attributed compressed sizes. TAR and compressed
// streams do not; avoid attributing the entire gzip member to each file.
func (a Archive) PackedEntriesKnown() bool { return a.Format == "" || a.Format == "zip" }

// Validate every header, including unselected entries. Reject ambiguous case
// and file/directory collisions in any ancestor before writing anything.
func validateStreamEntries(entries []ArchiveEntry) (uint64, error) {
	if len(entries) > MaxArchiveEntries {
		return 0, errors.New("Archive exceeds 20,000 entries")
	}
	var total uint64
	explicit, dirs := map[string]bool{}, map[string]bool{}
	spelling := map[string]string{}
	for _, e := range entries {
		n, err := archiveName(e.Name)
		if err != nil || n != e.Name {
			return 0, fmt.Errorf("unsafe archive path: %q", e.Name)
		}
		if e.Directory && e.Size != 0 {
			return 0, fmt.Errorf("unexpected directory contents: %q", n)
		}
		if e.Size > MaxArchiveBytes-total {
			return 0, errors.New("Archive exceeds 4 GiB preview limit")
		}
		total += e.Size
		k := strings.ToLower(n)
		if _, ok := explicit[k]; ok {
			return 0, fmt.Errorf("duplicate archive path: %q", n)
		}
		if dirs[k] && !e.Directory {
			return 0, fmt.Errorf("file used as directory: %q", n)
		}
		explicit[k] = e.Directory
		for parent := n; parent != "."; parent = path.Dir(parent) {
			key := strings.ToLower(parent)
			if old, ok := spelling[key]; ok && old != parent {
				return 0, fmt.Errorf("case collision: %q / %q", old, parent)
			}
			spelling[key] = parent
			if parent == n {
				continue
			}
			if dir, ok := explicit[key]; ok && !dir {
				return 0, fmt.Errorf("file used as directory: %q", parent)
			}
			dirs[key] = true
		}
	}
	return total, nil
}

const maxTarDecodedBytes = int64(MaxArchiveBytes) + (128 << 20)
const maxTarTail = 128 << 20

// openStreamFile is checked on the opened descriptor, not a second path open.
func openStreamFile(p string) (*os.File, int64, error) {
	pre, e := os.Stat(p)
	if e != nil {
		return nil, 0, e
	}
	if !pre.Mode().IsRegular() || pre.Size() < 0 || pre.Size() > int64(MaxArchiveBytes) {
		return nil, 0, errors.New("Archive must be a regular file up to 4 GiB")
	}
	f, e := os.Open(p)
	if e != nil {
		return nil, 0, e
	}
	st, e := f.Stat()
	if e != nil {
		f.Close()
		return nil, 0, e
	}
	if !os.SameFile(pre, st) || !st.Mode().IsRegular() || st.Size() < 0 || st.Size() > int64(MaxArchiveBytes) {
		f.Close()
		return nil, 0, errors.New("Archive must be a regular file up to 4 GiB")
	}
	return f, st.Size(), nil
}

type tarVisit func(ArchiveEntry, io.Reader) error

// walkTar bounds decoded payload + metadata, disallows links/special/sparse
// entries, validates gzip's CRC by reading to its actual EOF, and uses the same
// file descriptor for each pass. No content is persisted during browsing.
func walkTar(ctx context.Context, f *os.File, format string, visit tarVisit) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if _, e := f.Seek(0, io.SeekStart); e != nil {
		return e
	}
	buf := bufio.NewReaderSize(cancelReader{ctx, f}, 64<<10)
	var decoded io.Reader = buf
	var gz *gzip.Reader
	if format == "tar.gz" {
		var err error
		gz, err = gzip.NewReader(buf)
		if err != nil {
			return err
		}
		defer gz.Close()
		gz.Multistream(false)
		decoded = gz
	}
	limited := &io.LimitedReader{R: cancelReader{ctx, decoded}, N: maxTarDecodedBytes + 1}
	tr := tar.NewReader(limited)
	var count int
	var total uint64
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		h, e := tr.Next()
		if e == io.EOF {
			break
		}
		if e != nil {
			return e
		}
		count++
		if count > MaxArchiveEntries {
			return errors.New("Archive exceeds 20,000 entries")
		}
		n, e := archiveName(h.Name)
		if e != nil {
			return e
		}
		dir := h.Typeflag == tar.TypeDir
		if !dir && h.Typeflag != tar.TypeReg && h.Typeflag != tar.TypeRegA {
			return fmt.Errorf("unsupported special entry: %q", h.Name)
		}
		for key := range h.PAXRecords {
			if strings.HasPrefix(key, "GNU.sparse.") {
				return errors.New("Sparse TAR entries are not supported")
			}
		}
		if h.Size < 0 || uint64(h.Size) > MaxArchiveBytes-total || dir && h.Size != 0 {
			return errors.New("Archive exceeds safe size limit")
		}
		total += uint64(h.Size)
		e = visit(ArchiveEntry{Name: n, Directory: dir, Size: uint64(h.Size), Modified: h.ModTime}, tr)
		if e != nil {
			return e
		}
		// Force reading all members, including skipped bodies, so cancellation
		// and truncated/corrupt data propagate instead of silently seeking.
		if _, e = io.Copy(io.Discard, cancelReader{ctx, tr}); e != nil {
			return e
		}
	}
	// TAR's two end blocks may precede padding and the gzip checksum. Reject
	// nonzero trailing content / concatenated gzip archives, and cap padding.
	var tail int64
	p := make([]byte, 32<<10)
	for {
		n, e := limited.Read(p)
		tail += int64(n)
		if tail > maxTarTail || limited.N <= 0 {
			return errors.New("Archive exceeds decoded stream limit")
		}
		for _, v := range p[:n] {
			if v != 0 {
				return errors.New("Unexpected data after TAR end")
			}
		}
		if e == io.EOF {
			break
		}
		if e != nil {
			return e
		}
	}
	if gz != nil {
		if _, e := buf.Peek(1); e != io.EOF {
			if e != nil {
				return e
			}
			return errors.New("Unexpected data after gzip member")
		}
	}
	if limited.N <= 0 {
		return errors.New("Archive exceeds decoded stream limit")
	}
	decodedBytes := maxTarDecodedBytes + 1 - limited.N
	if decodedBytes < 1024 || decodedBytes%512 != 0 {
		return errors.New("Incomplete TAR stream")
	}
	return ctx.Err()
}

func readTarArchive(ctx context.Context, f *os.File, p, format string, packed int64, emit func(ArchiveProgress)) (Archive, error) {
	a := Archive{Path: p, Format: format, Compressed: uint64(packed)}
	last := time.Time{}
	e := walkTar(ctx, f, format, func(v ArchiveEntry, _ io.Reader) error {
		a.Entries = append(a.Entries, v)
		if emit != nil && time.Since(last) >= 100*time.Millisecond {
			emit(ArchiveProgress{Stage: "Reading and validating TAR entries", Done: len(a.Entries)})
			last = time.Now()
		}
		return nil
	})
	if e != nil {
		return a, e
	}
	a.Total, e = validateStreamEntries(a.Entries)
	if emit != nil {
		emit(ArchiveProgress{Stage: "Checking names and conflicts", Done: len(a.Entries), Count: len(a.Entries)})
	}
	return a, e
}

func readStreamArchive(ctx context.Context, p, format string, emit func(ArchiveProgress)) Archive {
	a := Archive{Path: p, Format: format}
	if emit != nil {
		emit(ArchiveProgress{Stage: "Opening archive stream"})
	}
	f, packed, e := openStreamFile(p)
	if e == nil {
		defer f.Close()
		a, e = readTarArchive(ctx, f, p, format, packed, emit)
	}
	if e != nil {
		a.Error = e.Error()
		a.Entries = nil
	}
	return a
}

func extractTarSelection(ctx context.Context, source, parent, format string, selection []string, emit func(ArchiveProgress)) (string, error) {
	f, packed, e := openStreamFile(source)
	if e != nil {
		return "", e
	}
	defer f.Close()
	checked, e := readTarArchive(ctx, f, source, format, packed, emit)
	if e != nil {
		return "", e
	}
	return extractStreamChecked(ctx, source, parent, checked, selection, emit, func(visit tarVisit) error { return walkTar(ctx, f, format, visit) })
}

// Extraction uses a new folder and os.Root exactly as the ZIP path does.
// Revalidate headers from the same opened descriptor in a second stream pass;
// compare every entry against the complete validated manifest. Never overwrite.
func extractStreamChecked(ctx context.Context, source, parent string, checked Archive, selection []string, emit func(ArchiveProgress), walk func(tarVisit) error) (string, error) {
	if e := ctx.Err(); e != nil {
		return "", e
	}
	if parent == "" {
		return "", errors.New("Choose destination parent")
	}
	st, e := os.Stat(parent)
	if e != nil || !st.IsDir() {
		return "", errors.New("Destination folder unavailable")
	}
	selected := archiveSelectionSet(selection)
	if selection != nil {
		if len(selection) == 0 || len(selection) > MaxArchiveEntries {
			return "", errors.New("Select valid archive entries")
		}
		found := map[string]bool{}
		for _, v := range checked.Entries {
			for n := v.Name; n != "." && n != ""; n = path.Dir(n) {
				if selected[n] {
					found[n] = true
				}
			}
		}
		for _, n := range selection {
			v, e := archiveName(n)
			if e != nil || v != n || !found[n] {
				return "", errors.New("Selected archive item is invalid or no longer exists")
			}
		}
	}
	target := func(n string) bool { return selection == nil || archiveEntrySelectedMap(n, selected) }
	progress := ArchiveProgress{Stage: "Extracting into new folder"}
	for _, v := range checked.Entries {
		if target(v.Name) {
			progress.Count++
			progress.TotalBytes += v.Size
		}
	}
	if selection != nil && progress.Count == 0 {
		return "", errors.New("Nothing selected")
	}
	base := ArchiveBase(source)
	if len(base) > 60 {
		base = "WinGo archive"
	}
	dest, e := createExtractionFolder(parent, base)
	if e != nil {
		return "", e
	}
	identity, e := os.Lstat(dest)
	if e != nil {
		return "", e
	}
	success := false
	defer func() {
		if !success {
			if now, err := os.Lstat(dest); err == nil && os.SameFile(identity, now) {
				os.RemoveAll(dest)
			}
		}
	}()
	root, e := os.OpenRoot(dest)
	if e != nil {
		return "", e
	}
	defer root.Close()
	last := time.Now()
	report := func(force bool) {
		if emit != nil && (force || time.Since(last) >= 100*time.Millisecond) {
			emit(progress)
			last = time.Now()
		}
	}
	report(true)
	pos := 0
	e = walk(func(v ArchiveEntry, r io.Reader) error {
		if pos >= len(checked.Entries) {
			return errors.New("Archive changed while reading")
		}
		expect := checked.Entries[pos]
		pos++
		if v.Name != expect.Name || v.Directory != expect.Directory || v.Size != expect.Size || !v.Modified.Equal(expect.Modified) {
			return errors.New("Archive changed while reading")
		}
		if !target(v.Name) {
			return nil
		}
		if e := ctx.Err(); e != nil {
			return e
		}
		rel := filepath.FromSlash(v.Name)
		if v.Directory {
			if e := archiveMkdirAll(root, rel); e != nil {
				return e
			}
		} else {
			if r == nil {
				return errors.New("Archive entry unavailable")
			}
			if e := archiveMkdirAll(root, filepath.Dir(rel)); e != nil {
				return e
			}
			out, e := root.OpenFile(rel, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
			if e != nil {
				return e
			}
			writer := archiveObservedWriter{Writer: out, after: func(n int) { progress.Bytes += uint64(n); report(false) }}
			n, e := io.Copy(writer, io.LimitReader(cancelReader{ctx, r}, int64(v.Size)+1))
			ce := out.Close()
			if e == nil {
				e = ce
			}
			if e != nil {
				return e
			}
			if uint64(n) != v.Size {
				return errors.New("Archive entry size mismatch")
			}
		}
		progress.Done++
		report(false)
		return nil
	})
	if e != nil {
		return "", e
	}
	if pos != len(checked.Entries) || progress.Done != progress.Count || progress.Bytes != progress.TotalBytes {
		return "", errors.New("Archive changed or incomplete")
	}
	if e = ctx.Err(); e != nil {
		return "", e
	}
	report(true)
	success = true
	return dest, nil
}
