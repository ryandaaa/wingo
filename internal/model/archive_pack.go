package model

import (
	"archive/zip"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type packEntry struct {
	Source, Name string
	Info         os.FileInfo
}

// PackArchive streams a bounded selection into a new ZIP. It never overwrites
// an existing archive, never traverses symlinks, and does not remove sources.
// Temporary output is opened exclusively; cancellation/error removes only our
// incomplete archive. No archive input is executed.
func PackArchive(ctx context.Context, sources []string, dest string) error {
	if len(sources) == 0 || len(sources) > MaxArchiveEntries {
		return errors.New("Choose one or more files or folders")
	}
	dest, e := filepath.Abs(dest)
	if e != nil {
		return e
	}
	if !strings.EqualFold(filepath.Ext(dest), ".zip") {
		return errors.New("Destination must end in .zip")
	}
	if _, e = os.Lstat(dest); e == nil {
		return errors.New("Destination already exists")
	} else if !os.IsNotExist(e) {
		return e
	}
	seen := map[string]bool{}
	var entries []packEntry
	var total uint64
	for _, src := range sources {
		abs, e := filepath.Abs(src)
		if e != nil {
			return e
		}
		name := filepath.Base(abs)
		if _, e := archiveName(name); e != nil {
			return e
		}
		if seen[strings.ToLower(name)] {
			return fmt.Errorf("Duplicate selected name: %s", name)
		}
		// Prevent self-inclusion or selection of a parent of the destination.
		if rel, e := filepath.Rel(abs, dest); e == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return errors.New("Choose destination outside the selected folders")
		}
		err := filepath.WalkDir(abs, func(p string, d os.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if e = ctx.Err(); e != nil {
				return e
			}
			if len(entries) >= MaxArchiveEntries {
				return errors.New("Selection exceeds 20,000 entries")
			}
			f, e := d.Info()
			if e != nil {
				return e
			}
			if !f.IsDir() && !f.Mode().IsRegular() {
				return fmt.Errorf("Unsupported special entry: %s", p)
			}
			rel, e := filepath.Rel(abs, p)
			if e != nil {
				return e
			}
			arc := name
			if rel != "." {
				arc += "/" + filepath.ToSlash(rel)
			}
			if _, e = archiveName(arc); e != nil {
				return e
			}
			key := strings.ToLower(arc)
			if seen[key] {
				return fmt.Errorf("Duplicate archive entry: %s", arc)
			}
			seen[key] = true
			if !f.IsDir() {
				if uint64(f.Size()) > MaxArchiveBytes-total {
					return errors.New("Selection exceeds 4 GiB")
				}
				total += uint64(f.Size())
			}
			entries = append(entries, packEntry{p, arc, f})
			return nil
		})
		if err != nil {
			return err
		}
	}
	f, e := os.OpenFile(dest, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	identity, statErr := f.Stat()
	if statErr != nil {
		f.Close()
		return statErr
	}
	done := false
	defer func() {
		f.Close()
		if !done {
			if now, e := os.Lstat(dest); e == nil && os.SameFile(identity, now) {
				os.Remove(dest)
			}
		}
	}()
	z := zip.NewWriter(&archiveLimitWriter{ctx: ctx, w: f, left: int64(MaxArchiveBytes)})

	for _, v := range entries {
		if e = ctx.Err(); e != nil {
			return e
		}
		hdr, e := zip.FileInfoHeader(v.Info)
		if e != nil {
			return e
		}
		hdr.Name = v.Name
		// File modes sanitize to normal portable permissions.
		if v.Info.IsDir() {
			hdr.Name += "/"
			hdr.SetMode(os.ModeDir | 0755)
			if _, e = z.CreateHeader(hdr); e != nil {
				return e
			}
			continue
		}
		hdr.Method = zip.Deflate
		hdr.SetMode(0644)
		in, e := os.Open(v.Source)
		if e != nil {
			return e
		}
		// Verify identity against the scanned file, so replacement between scan
		// and open cannot silently archive a different target.
		current, e := in.Stat()
		if e != nil || !current.Mode().IsRegular() || !os.SameFile(v.Info, current) || current.Size() != v.Info.Size() || !current.ModTime().Equal(v.Info.ModTime()) {
			in.Close()
			return fmt.Errorf("File changed during packing: %s", v.Source)
		}
		w, e := z.CreateHeader(hdr)
		if e != nil {
			in.Close()
			return e
		}
		n, e := io.Copy(w, io.LimitReader(cancelReader{ctx, in}, v.Info.Size()+1))
		after, se := in.Stat()
		in.Close()
		if se != nil || !after.ModTime().Equal(v.Info.ModTime()) || after.Size() != v.Info.Size() {
			return fmt.Errorf("File changed during packing: %s", v.Source)
		}
		if e != nil {
			return e
		}
		if n != v.Info.Size() {
			return fmt.Errorf("File changed during packing: %s", v.Source)
		}
	}
	if e = z.Close(); e != nil {
		return e
	}
	if e = f.Sync(); e != nil {
		return e
	}
	if e = f.Close(); e != nil {
		return e
	}
	done = true
	return nil
}

type archiveLimitWriter struct {
	ctx  context.Context
	w    io.Writer
	left int64
}

func (w *archiveLimitWriter) Write(p []byte) (int, error) {
	if e := w.ctx.Err(); e != nil {
		return 0, e
	}
	if int64(len(p)) > w.left {
		return 0, errors.New("ZIP output exceeds 4 GiB limit")
	}
	n, e := w.w.Write(p)
	w.left -= int64(n)
	return n, e
}
