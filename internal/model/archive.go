package model

import (
	"archive/zip"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode/utf8"
)

const MaxArchiveEntries = 20000
const MaxArchiveBytes uint64 = 4 << 30

type ArchiveEntry struct {
	Name             string
	Directory        bool
	Size, Compressed uint64
	Modified         time.Time
}
type ArchiveProgress struct {
	Stage             string
	Done, Count       int
	Bytes, TotalBytes uint64
}
type Archive struct {
	Progress                                     ArchiveProgress
	Query, Sort, Anchor                          string
	Descending                                   bool
	Selected                                     map[string]bool
	Back, Forward                                []string
	ExtractPanel, ExtractSelectedOnly, OpenAfter bool
	ExtractParent                                string
	ExtractCount                                 int
	ExtractError                                 string
	CancelRequested                              bool
	Path, Folder, Error, Extracted, Format       string
	Entries                                      []ArchiveEntry
	Total, Compressed                            uint64
	Scroll                                       int
	Busy, Extracting                             bool
}

// Windows-compatible validation on every host, not just filepath.IsLocal on
// Linux: avoid drive paths, ADS, reserved device names, ambiguous trailing
// dots/spaces, symlinks, case collisions and file/directory conflicts.
func archiveName(raw string) (string, error) {
	name := strings.TrimSuffix(raw, "/")
	if len(name) == 0 || len(name) > 1800 || !utf8.ValidString(name) || strings.ContainsAny(name, "\\:*?\x00<>|\"") || strings.HasPrefix(name, "/") {
		return "", fmt.Errorf("unsafe archive path: %q", raw)
	}
	for _, s := range strings.Split(name, "/") {
		if s == "" || s == "." || s == ".." || len(s) > 240 || strings.TrimRight(s, ". ") != s {
			return "", fmt.Errorf("unsafe archive path: %q", raw)
		}
		for _, r := range s {
			if r < 32 {
				return "", fmt.Errorf("unsafe archive path: %q", raw)
			}
		}
		stem := strings.ToUpper(strings.TrimSpace(strings.SplitN(s, ".", 2)[0]))
		switch stem {
		case "CON", "PRN", "AUX", "NUL", "CONIN$", "CONOUT$":
			return "", fmt.Errorf("reserved device path: %q", raw)
		}
		if strings.HasPrefix(stem, "COM") || strings.HasPrefix(stem, "LPT") {
			if len([]rune(stem)) == 4 && strings.ContainsRune("123456789¹²³", []rune(stem)[3]) {
				return "", fmt.Errorf("reserved device path: %q", raw)
			}
		}
	}
	return name, nil
}

func scanArchive(r *zip.ReadCloser) (Archive, error) { return scanArchiveObserved(r, nil) }
func scanArchiveObserved(r *zip.ReadCloser, emit func(ArchiveProgress)) (Archive, error) {
	var a Archive
	if len(r.File) > MaxArchiveEntries {
		return a, errors.New("Archive exceeds 20,000 entries")
	}
	seen := map[string]ArchiveEntry{}
	implicit := map[string]bool{}
	last := time.Now()
	report := func(stage string, n, total int, force bool) {
		if emit != nil && (force || time.Since(last) >= 100*time.Millisecond) {
			emit(ArchiveProgress{Stage: stage, Done: n, Count: total})
			last = time.Now()
		}
	}
	report("Checking entry paths", 0, len(r.File), true)
	for i, f := range r.File {
		n, e := archiveName(f.Name)
		if e != nil {
			return a, e
		}
		mode := f.Mode()
		dir := f.FileInfo().IsDir()
		if !dir && !mode.IsRegular() {
			return a, fmt.Errorf("unsupported special entry: %q", f.Name)
		}
		if dir && f.UncompressedSize64 != 0 {
			return a, fmt.Errorf("unexpected directory contents: %q", f.Name)
		}
		key := strings.ToLower(n)
		if _, ok := seen[key]; ok {
			return a, fmt.Errorf("duplicate archive path: %q", n)
		}
		entry := ArchiveEntry{Name: n, Directory: dir, Size: f.UncompressedSize64, Compressed: f.CompressedSize64, Modified: f.Modified}
		seen[key] = entry
		if f.UncompressedSize64 > MaxArchiveBytes-a.Total || f.CompressedSize64 > MaxArchiveBytes-a.Compressed {
			return a, errors.New("Archive exceeds 4 GiB preview limit")
		}
		a.Total += f.UncompressedSize64
		a.Compressed += f.CompressedSize64
		for p := path.Dir(n); p != "."; p = path.Dir(p) {
			k := strings.ToLower(p)
			if v, ok := seen[k]; ok && !v.Directory {
				return a, fmt.Errorf("file used as directory: %q", p)
			}
			implicit[k] = true
		}
		if implicit[key] && !dir {
			return a, fmt.Errorf("file used as directory: %q", n)
		}
		a.Entries = append(a.Entries, entry)
		report("Checking entry paths", i+1, len(r.File), i == len(r.File)-1)
	}
	// Parent spelling must also be unambiguous on case-insensitive systems.
	names := map[string]string{}
	report("Checking name conflicts", 0, len(a.Entries), true)
	for i, v := range a.Entries {
		for p := v.Name; p != "."; p = path.Dir(p) {
			k := strings.ToLower(p)
			if other, ok := names[k]; ok && other != p {
				return a, fmt.Errorf("case collision: %q / %q", other, p)
			}
			names[k] = p
		}
		report("Checking name conflicts", i+1, len(a.Entries), i == len(a.Entries)-1)
	}
	return a, nil
}
func LoadArchive(p string) Archive { return LoadArchiveObserved(p, nil) }
func LoadArchiveObserved(p string, emit func(ArchiveProgress)) Archive {
	return LoadArchiveContext(context.Background(), p, emit)
}
func LoadArchiveContext(ctx context.Context, p string, emit func(ArchiveProgress)) Archive {
	format := ArchiveFormat(p)
	if format == "tar" || format == "tar.gz" {
		return readStreamArchive(ctx, p, format, emit)
	}
	if format == "7z" {
		return Archive{Path: p, Format: format, Error: "7z requires the bounded archive worker"}
	}
	a := Archive{Path: p, Format: "zip"}
	if err := ctx.Err(); err != nil {
		a.Error = err.Error()
		return a
	}
	if emit != nil {
		emit(ArchiveProgress{Stage: "Reading ZIP directory"})
	}
	st, e := os.Stat(p)
	if e != nil {
		a.Error = e.Error()
		return a
	}
	if !st.Mode().IsRegular() || st.Size() > int64(MaxArchiveBytes) {
		a.Error = "ZIP must be a regular file up to 4 GiB"
		return a
	}
	z, e := zip.OpenReader(p)
	if e != nil {
		a.Error = e.Error()
		return a
	}
	defer z.Close()
	a, e = scanArchiveObserved(z, emit)
	a.Path = p
	a.Format = "zip"
	if e == nil {
		e = ctx.Err()
	}
	if e != nil {
		a.Error = e.Error()
		a.Entries = nil
	}
	return a
}
func (a Archive) Visible() []ArchiveEntry {
	prefix := a.Folder
	if prefix != "" {
		prefix += "/"
	}
	grouped := map[string]ArchiveEntry{}
	for _, v := range a.Entries {
		if !strings.HasPrefix(v.Name, prefix) {
			continue
		}
		rest := strings.TrimPrefix(v.Name, prefix)
		if rest == "" {
			continue
		}
		part, _, nested := strings.Cut(rest, "/")
		if !strings.Contains(strings.ToLower(part), strings.ToLower(a.Query)) {
			continue
		}
		n := grouped[part]
		n.Name = part
		if nested || v.Directory {
			n.Directory = true
		}
		if !v.Directory {
			n.Size += v.Size
			n.Compressed += v.Compressed
		}
		if v.Modified.After(n.Modified) {
			n.Modified = v.Modified
		}
		grouped[part] = n
	}
	out := make([]ArchiveEntry, 0, len(grouped))
	for _, v := range grouped {
		out = append(out, v)
	}
	sort.SliceStable(out, func(i, j int) bool {
		l, r := out[i], out[j]
		if l.Directory != r.Directory {
			return l.Directory
		}
		cmp := 0
		switch a.Sort {
		case "size":
			if l.Size < r.Size {
				cmp = -1
			} else if l.Size > r.Size {
				cmp = 1
			}
		case "packed":
			if l.Compressed < r.Compressed {
				cmp = -1
			} else if l.Compressed > r.Compressed {
				cmp = 1
			}
		case "date":
			if l.Modified.Before(r.Modified) {
				cmp = -1
			} else if l.Modified.After(r.Modified) {
				cmp = 1
			}
		}
		if cmp == 0 {
			cmp = strings.Compare(strings.ToLower(l.Name), strings.ToLower(r.Name))
		}
		if a.Descending {
			return cmp > 0
		}
		return cmp < 0
	})
	return out
}
func (a *Archive) resetFolder(folder string) {
	a.Folder = folder
	a.Scroll = 0
	a.Query = ""
	a.Selected = nil
	a.Anchor = ""
}
func (a *Archive) Go(folder string) bool {
	if folder == a.Folder {
		return true
	}
	if folder != "" {
		n, e := archiveName(folder)
		if e != nil || n != folder {
			return false
		}
		found := false
		for _, v := range a.Entries {
			if v.Name == folder && v.Directory || strings.HasPrefix(v.Name, folder+"/") {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	a.Back = append(a.Back, a.Folder)
	if len(a.Back) > 64 {
		a.Back = a.Back[len(a.Back)-64:]
	}
	a.Forward = nil
	a.resetFolder(folder)
	return true
}
func (a *Archive) Enter(name string) {
	for _, v := range a.Visible() {
		if v.Name == name && v.Directory {
			a.Go(path.Join(a.Folder, name))
			return
		}
	}
}
func (a *Archive) Up() {
	if a.Folder != "" {
		f := path.Dir(a.Folder)
		if f == "." {
			f = ""
		}
		a.Go(f)
	}
}
func (a *Archive) NavigateBack() {
	if len(a.Back) > 0 {
		f := a.Back[len(a.Back)-1]
		a.Back = a.Back[:len(a.Back)-1]
		a.Forward = append(a.Forward, a.Folder)
		a.resetFolder(f)
	}
}
func (a *Archive) NavigateForward() {
	if len(a.Forward) > 0 {
		f := a.Forward[len(a.Forward)-1]
		a.Forward = a.Forward[:len(a.Forward)-1]
		a.Back = append(a.Back, a.Folder)
		a.resetFolder(f)
	}
}
func (a *Archive) SortBy(key string) {
	if key != "name" && key != "size" && key != "packed" && key != "date" {
		return
	}
	if a.Sort == key || a.Sort == "" && key == "name" {
		a.Descending = !a.Descending
	} else {
		a.Sort = key
		a.Descending = false
	}
	a.Scroll = 0
}
func (a *Archive) Select(name string, ctrl, shift bool) bool {
	rows := a.Visible()
	at, anchor := -1, -1
	for i, v := range rows {
		if v.Name == name {
			at = i
		}
		if path.Join(a.Folder, v.Name) == a.Anchor {
			anchor = i
		}
	}
	if at < 0 {
		return false
	}
	id := path.Join(a.Folder, name)
	if !ctrl && !shift || a.Selected == nil {
		a.Selected = map[string]bool{}
	}
	if shift && anchor >= 0 {
		for i := min(at, anchor); i <= max(at, anchor); i++ {
			a.Selected[path.Join(a.Folder, rows[i].Name)] = true
		}
	} else if ctrl && a.Selected[id] {
		delete(a.Selected, id)
		a.Anchor = id
	} else {
		a.Selected[id] = true
		a.Anchor = id
	}
	return true
}
func (a Archive) SelectedPaths() []string {
	out := []string{}
	for _, r := range a.Visible() {
		n := path.Join(a.Folder, r.Name)
		if a.Selected[n] {
			out = append(out, n)
		}
	}
	return out
}
func (a *Archive) SelectAll() {
	a.Selected = map[string]bool{}
	for _, v := range a.Visible() {
		a.Selected[path.Join(a.Folder, v.Name)] = true
	}
}
func (a Archive) SelectionTotals() (count int, bytes, packed uint64) {
	ids := archiveSelectionSet(a.SelectedPaths())
	for _, v := range a.Entries {
		if v.Directory {
			continue
		}
		if !a.ExtractSelectedOnly || archiveEntrySelectedMap(v.Name, ids) {
			count++
			bytes += v.Size
			packed += v.Compressed
		}
	}
	return
}
func archiveSelectionSet(ids []string) map[string]bool {
	out := make(map[string]bool, len(ids))
	for _, id := range ids {
		out[id] = true
	}
	return out
}
func archiveEntrySelectedMap(name string, ids map[string]bool) bool {
	for n := name; n != "." && n != "" && n != "/"; n = path.Dir(n) {
		if ids[n] {
			return true
		}
	}
	return false
}

// Extraction uses a private newly created sibling, never writes to an existing
// directory and never executes archive contents. Revalidate from the same open
// archive descriptor immediately prior to extraction. os.Root guards traversal
// even if malicious filesystem aliases exist.
func ExtractArchive(ctx context.Context, source string) (string, error) {
	return ExtractArchiveObserved(ctx, source, nil)
}
func ExtractArchiveObserved(ctx context.Context, source string, emit func(ArchiveProgress)) (string, error) {
	return ExtractArchiveSelectionObserved(ctx, source, filepath.Dir(source), nil, emit)
}
func ExtractArchiveSelectionObserved(ctx context.Context, source, parent string, selection []string, emit func(ArchiveProgress)) (string, error) {
	format := ArchiveFormat(source)
	if format == "tar" || format == "tar.gz" {
		return extractTarSelection(ctx, source, parent, format, selection, emit)
	}
	if format == "7z" {
		return "", errors.New("7z requires the bounded archive worker")
	}
	if emit != nil {
		emit(ArchiveProgress{Stage: "Reopening ZIP directory"})
	}
	st, err := os.Stat(source)
	if err != nil {
		return "", err
	}
	if !st.Mode().IsRegular() || st.Size() > int64(MaxArchiveBytes) {
		return "", errors.New("ZIP must be a regular file up to 4 GiB")
	}
	z, e := zip.OpenReader(source)
	if e != nil {
		return "", e
	}
	defer z.Close()
	checked, e := scanArchiveObserved(z, emit)
	if e != nil {
		return "", e
	}
	if e = ctx.Err(); e != nil {
		return "", e
	}
	if parent == "" {
		return "", errors.New("Choose destination parent")
	}
	info, e := os.Stat(parent)
	if e != nil || !info.IsDir() {
		return "", errors.New("Destination folder unavailable")
	}
	selectedSet := archiveSelectionSet(selection)
	if selection != nil {
		if len(selection) == 0 || len(selection) > MaxArchiveEntries {
			return "", errors.New("Select valid ZIP entries")
		}
		found := map[string]bool{}
		for _, entry := range checked.Entries {
			for n := entry.Name; n != "." && n != ""; n = path.Dir(n) {
				if selectedSet[n] {
					found[n] = true
				}
			}
		}
		for _, id := range selection {
			n, err := archiveName(id)
			if err != nil || n != id || !found[id] {
				return "", errors.New("Selected ZIP item is invalid or no longer exists")
			}
		}
	}
	targets := make([]*zip.File, 0, len(z.File))
	var measured uint64
	for _, f := range z.File {
		n, _ := archiveName(f.Name)
		if selection == nil || archiveEntrySelectedMap(n, selectedSet) {
			targets = append(targets, f)
			measured += f.UncompressedSize64
		}
	}
	if len(targets) == 0 && selection != nil {
		return "", errors.New("Nothing selected")
	}
	base := strings.TrimSuffix(filepath.Base(source), filepath.Ext(source))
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
	progress := ArchiveProgress{Stage: "Extracting into new folder", Count: len(targets), TotalBytes: measured}
	last := time.Now()
	report := func(force bool) {
		if emit != nil && (force || time.Since(last) >= 100*time.Millisecond) {
			emit(progress)
			last = time.Now()
		}
	}
	report(true)
	for i, f := range targets {
		if e = ctx.Err(); e != nil {
			return "", e
		}
		name, _ := archiveName(f.Name)
		if f.FileInfo().IsDir() {
			if e = archiveMkdirAll(root, filepath.FromSlash(name)); e != nil {
				return "", e
			}
			progress.Done = i + 1
			report(i == len(targets)-1)
			continue
		}
		rel := filepath.FromSlash(name)
		if e = archiveMkdirAll(root, filepath.Dir(rel)); e != nil {
			return "", e
		}
		in, e := f.Open()
		if e != nil {
			return "", e
		}
		out, e := root.OpenFile(rel, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if e != nil {
			in.Close()
			return "", e
		}
		writer := archiveObservedWriter{Writer: out, after: func(n int) { progress.Bytes += uint64(n); report(false) }}
		count, e := io.Copy(writer, io.LimitReader(cancelReader{ctx, in}, int64(f.UncompressedSize64)+1))
		in.Close()
		ce := out.Close()
		if e == nil {
			e = ce
		}
		if e != nil {
			return "", e
		}
		if uint64(count) != f.UncompressedSize64 {
			return "", errors.New("Archive entry size mismatch")
		}
		progress.Done = i + 1
		report(i == len(targets)-1)
	}
	success = true
	return dest, nil
}

type cancelReader struct {
	ctx context.Context
	r   io.Reader
}

func (r cancelReader) Read(b []byte) (int, error) {
	if e := r.ctx.Err(); e != nil {
		return 0, e
	}
	return r.r.Read(b)
}

func archiveMkdirAll(root *os.Root, rel string) error {
	if rel == "." {
		return nil
	}
	if err := archiveMkdirAll(root, filepath.Dir(rel)); err != nil {
		return err
	}
	if err := root.Mkdir(rel, 0700); err != nil {
		if !os.IsExist(err) {
			return err
		}
		st, e := root.Stat(rel)
		if e != nil {
			return e
		}
		if !st.IsDir() {
			return fmt.Errorf("not a directory: %s", rel)
		}
	}
	return nil
}

type archiveObservedWriter struct {
	io.Writer
	after func(int)
}

func (w archiveObservedWriter) Write(p []byte) (int, error) {
	n, err := w.Writer.Write(p)
	if n > 0 && w.after != nil {
		w.after(n)
	}
	return n, err
}

func createExtractionFolder(parent, base string) (string, error) {
	if !validName(base) {
		base = "Extracted archive"
	}
	for i := 1; i <= 1000; i++ {
		name := base
		if i > 1 {
			name = fmt.Sprintf("%s (%d)", base, i)
		}
		dest := filepath.Join(parent, name)
		err := os.Mkdir(dest, 0700)
		if err == nil {
			return dest, nil
		}
		if !os.IsExist(err) {
			return "", err
		}
	}
	return "", errors.New("No available extraction folder name")
}
