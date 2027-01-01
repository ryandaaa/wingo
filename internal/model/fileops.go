package model

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type FileClipboard struct {
	Path string
	Cut  bool
}
type FileMove struct{ From, To string }

func (e *Explorer) checked(path string) (string, error) {
	if e.ReadOnly {
		return "", errors.New("read-only preview")
	}
	if path == "" || !Inside(e.Root, path) {
		return "", errors.New("outside preview workspace")
	}
	r, err := filepath.EvalSymlinks(e.Root)
	if err != nil {
		return "", err
	}
	p, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", err
	}
	if !Inside(r, p) {
		return "", errors.New("outside preview workspace")
	}
	// Keep the same root spelling for selection, clipboard, recycle and
	// undo records, while retaining the canonical destination basename.
	// EvalSymlinks on Windows also expands DOS aliases; comparing the
	// returned long path directly against a short root breaks copy/paste.
	if !SamePathSpelling(e.Root, r) || !SamePathSpelling(path, p) {
		return "", errors.New("linked paths are not writable in preview")
	}
	relative, err := filepath.Rel(r, p)
	if err != nil {
		return "", err
	}
	stable := filepath.Join(e.Root, relative)
	if !SamePathSpelling(stable, p) {
		return "", errors.New("selected path changed")
	}
	info, err := os.Lstat(path)
	if err != nil {
		return "", err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return "", errors.New("symbolic links are not writable in preview")
	}
	return stable, nil
}
func (e *Explorer) checkedCurrentSelection() (string, error) {
	paths := e.SelectedPaths()
	if len(paths) != 1 {
		return "", errors.New("select one visible item")
	}
	return e.checked(paths[0])
}
func (e *Explorer) destination(parent, name string) (string, error) {
	if !validName(name) {
		return "", errors.New("invalid name")
	}
	p, err := e.checked(parent)
	if err != nil {
		return "", err
	}
	dst := filepath.Join(p, name)
	if _, err = os.Lstat(dst); err == nil {
		return "", errors.New("an item with that name already exists")
	} else if !os.IsNotExist(err) {
		return "", err
	}
	return dst, nil
}
func validName(name string) bool {
	if name == "" || name == "." || name == ".." || strings.ContainsAny(name, `/\:<>|?*"`) || strings.HasSuffix(name, ".") || strings.HasSuffix(name, " ") {
		return false
	}
	upper := strings.ToUpper(strings.Split(name, ".")[0])
	switch upper {
	case "CON", "PRN", "AUX", "NUL", "CONIN$", "CONOUT$", "CLOCK$", "COM¹", "COM²", "COM³", "LPT¹", "LPT²", "LPT³":
		return false
	}
	if len(upper) == 4 && (strings.HasPrefix(upper, "COM") || strings.HasPrefix(upper, "LPT")) && upper[3] >= '1' && upper[3] <= '9' {
		return false
	}
	for _, r := range name {
		if r < 32 {
			return false
		}
	}
	return true
}
func (e *Explorer) Copy(cut bool) error {
	if len(e.SelectedPaths()) > 1 {
		return e.copyBatch(cut)
	}
	p, err := e.checkedCurrentSelection()
	if err != nil {
		return err
	}
	if p == e.Root {
		return errors.New("cannot copy preview root")
	}
	e.Clipboard = FileClipboard{p, cut}
	e.BatchClipboard = nil
	return nil
}
func (e *Explorer) Paste() error {
	if len(e.BatchClipboard) > 1 {
		return e.pasteBatch()
	}
	if e.Clipboard.Path == "" {
		return errors.New("clipboard is empty")
	}
	src, err := e.checked(e.Clipboard.Path)
	if err != nil {
		return err
	}
	dst, err := e.destination(e.Tab().Current.Path, filepath.Base(src))
	if err != nil {
		return err
	}
	if Inside(src, dst) {
		return errors.New("cannot copy a folder into itself")
	}
	if e.Clipboard.Cut {
		if err = os.Rename(src, dst); err != nil {
			return err
		}
		e.recordUndo([]FileMove{{dst, src}})
		e.Clipboard = FileClipboard{}
	} else {
		dir, err := os.MkdirTemp(filepath.Dir(dst), ".wingo-copy-")
		if err != nil {
			return err
		}
		defer os.RemoveAll(dir)
		tmp := filepath.Join(dir, "item")
		if err = copyTree(src, tmp); err != nil {
			return err
		}
		if _, err = os.Lstat(dst); !os.IsNotExist(err) {
			return errors.New("destination changed")
		}
		if err = os.Rename(tmp, dst); err != nil {
			return err
		}
	}
	e.Select(dst)
	return nil
}
func copyTree(src, dst string) error {
	info, err := os.Lstat(src)
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return errors.New("symbolic link copy not supported in preview")
	}
	if info.IsDir() {
		if err = os.Mkdir(dst, 0700); err != nil {
			return err
		}
		ds, err := os.ReadDir(src)
		if err != nil {
			return err
		}
		for _, d := range ds {
			if err = copyTree(filepath.Join(src, d.Name()), filepath.Join(dst, d.Name())); err != nil {
				return err
			}
		}
		return nil
	}
	if !info.Mode().IsRegular() {
		return errors.New("unsupported file type")
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	closeErr := out.Close()
	if err != nil {
		return err
	}
	return closeErr
}
func (e *Explorer) Rename(name string) error {
	if len(e.SelectedPaths()) > 1 {
		return errors.New("rename one item at a time")
	}
	p, err := e.checkedCurrentSelection()
	if err != nil {
		return err
	}
	if p == e.Root {
		return errors.New("cannot rename preview root")
	}
	if filepath.Base(p) == name {
		return nil
	}
	dst, err := e.destination(filepath.Dir(p), name)
	if err != nil {
		return err
	}
	if err = os.Rename(p, dst); err != nil {
		return err
	}
	e.recordUndo([]FileMove{{dst, p}})
	e.Select(dst)
	return nil
}
func (e *Explorer) Recycle() error {
	if len(e.SelectedPaths()) > 1 {
		return e.recycleBatch()
	}
	p, err := e.checkedCurrentSelection()
	if err != nil {
		return err
	}
	bin := filepath.Join(e.Root, "Recycle Bin")
	if Inside(bin, p) || Inside(p, bin) {
		return errors.New("cannot recycle this item")
	}
	name := filepath.Base(p)
	dst, err := e.destination(bin, name)
	for i := 2; err != nil && i < 1000; i++ {
		if !strings.Contains(err.Error(), "already exists") {
			return err
		}
		dst, err = e.destination(bin, fmt.Sprintf("%s (%d)", name, i))
	}
	if err != nil {
		return err
	}
	if err = os.Rename(p, dst); err != nil {
		return err
	}
	if e.Recycled == nil {
		e.Recycled = map[string]string{}
	}
	e.Recycled[dst] = p
	e.recordUndo([]FileMove{{dst, p}})
	e.Select("")
	return nil
}
func (e *Explorer) Restore() error {
	if len(e.SelectedPaths()) > 1 {
		return e.restoreBatch()
	}
	p, err := e.checkedCurrentSelection()
	if err != nil {
		return err
	}
	dst, ok := e.Recycled[p]
	if !ok {
		return errors.New("no original location in preview")
	}
	to, err := e.destination(filepath.Dir(dst), filepath.Base(dst))
	if err != nil {
		return err
	}
	if err = os.Rename(p, to); err != nil {
		return err
	}
	delete(e.Recycled, p)
	e.Select("")
	return nil
}

// Import is a user-initiated copy into the temporary preview. No external
// source is removed, even if the source clipboard advertises a cut operation.
// Bounded single-level regular-file import keeps this early preview safe.
func (e *Explorer) Import(paths []string) error {
	if e.ReadOnly {
		return errors.New("read-only preview")
	}
	if len(paths) == 0 || len(paths) > 128 {
		return errors.New("select 1–128 files")
	}
	parent := e.Tab().Current.Path
	if parent == "" {
		return errors.New("open a folder first")
	}
	type plan struct{ Src, Dst string }
	var plans []plan
	seen := map[string]bool{}
	var total int64
	for _, p := range paths {
		info, err := os.Lstat(p)
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return errors.New("external preview import supports regular files only")
		}
		total += info.Size()
		if total > 256<<20 {
			return errors.New("preview import is limited to 256 MiB")
		}
		dst, err := e.destination(parent, filepath.Base(p))
		if err != nil {
			return err
		}
		key := strings.ToLower(dst)
		if seen[key] {
			return errors.New("duplicate destination name")
		}
		seen[key] = true
		plans = append(plans, plan{p, dst})
	}
	temp, err := os.MkdirTemp(parent, ".wingo-import-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(temp)
	for i, v := range plans {
		if err = copyTree(v.Src, filepath.Join(temp, fmt.Sprint(i))); err != nil {
			return err
		}
	}
	installed := []string{}
	for i, v := range plans {
		if _, err = os.Lstat(v.Dst); !os.IsNotExist(err) {
			err = errors.New("destination changed")
		} else {
			err = os.Rename(filepath.Join(temp, fmt.Sprint(i)), v.Dst)
		}
		if err != nil {
			for _, p := range installed {
				_ = os.Remove(p)
			}
			return err
		}
		installed = append(installed, v.Dst)
	}
	e.Select(plans[len(plans)-1].Dst)
	return nil
}
