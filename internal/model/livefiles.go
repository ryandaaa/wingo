package model

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// LiveFilePlan only exists for explicitly opted-in real folder editing. Native
// Windows performs the operation. The sandbox methods stay read-only for this
// mode so accidental paths through State.Act cannot mutate real files.
type LiveFilePlan struct {
	Root, Op, Destination, Name string
	Sources                     []string
}

func (e *Explorer) CanEdit() bool {
	return !e.FindLocked && e.NamespaceKey() == "" && e.Tab().Special != "Drives" && (!e.ReadOnly || e.LiveEdit)
}

// Shell parsing may normalize trailing dots, spaces and device-like names.
// Reject those paths rather than operating on a different item than selected.
func shellSafePath(path string) bool {
	if !filepath.IsAbs(path) || strings.HasPrefix(path, `\\?\`) || strings.HasPrefix(path, `\\.\`) {
		return false
	}
	tail := strings.TrimPrefix(path, filepath.VolumeName(path))
	for _, part := range strings.FieldsFunc(tail, func(r rune) bool { return r == '/' || r == '\\' }) {
		if !validName(part) {
			return false
		}
	}
	return true
}
func checkedLivePath(rootInput, root, p string, folder bool) (string, error) {
	if p == "" || !shellSafePath(p) || (!Inside(rootInput, p) && !Inside(root, p)) {
		return "", errors.New("outside selected editable folder")
	}
	info, e := os.Lstat(p)
	if e != nil {
		return "", e
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return "", errors.New("links are not editable in this mode")
	}
	real, e := filepath.EvalSymlinks(p)
	if e != nil {
		return "", e
	}
	if !shellSafePath(real) || !Inside(root, real) || !SamePathSpelling(p, real) {
		return "", errors.New("path resolves outside selected editable folder")
	}
	if folder && !info.IsDir() {
		return "", errors.New("destination is not a folder")
	}
	if !info.IsDir() && !info.Mode().IsRegular() {
		return "", errors.New("unsupported file type")
	}
	return real, nil
}
func (p LiveFilePlan) Validate() (LiveFilePlan, error) {
	rootInput := filepath.Clean(p.Root)
	if !shellSafePath(rootInput) {
		return p, errors.New("invalid editable folder")
	}
	root, e := filepath.EvalSymlinks(rootInput)
	if e != nil {
		return p, e
	}
	if !shellSafePath(root) || !SamePathSpelling(rootInput, root) {
		return p, errors.New("invalid editable folder")
	}
	info, err := os.Stat(root)
	if err != nil || !info.IsDir() {
		return p, errors.New("editable folder is unavailable")
	}
	p.Root = root
	switch p.Op {
	case "newfolder", "copy", "move":
		p.Destination, e = checkedLivePath(rootInput, root, p.Destination, true)
		if e != nil {
			return p, e
		}
	case "rename", "delete":
	default:
		return p, errors.New("unsupported file operation")
	}
	if p.Op == "newfolder" || p.Op == "rename" {
		if !validName(p.Name) {
			return p, errors.New("invalid file name")
		}
	}
	if p.Op == "newfolder" {
		p.Sources = nil
		if _, err := os.Lstat(filepath.Join(p.Destination, p.Name)); !os.IsNotExist(err) {
			return p, errors.New("an item with that name already exists")
		}
		return p, nil
	}
	if len(p.Sources) == 0 || len(p.Sources) > 128 {
		return p, errors.New("select 1–128 items")
	}
	if p.Op == "rename" && len(p.Sources) != 1 {
		return p, errors.New("rename one item at a time")
	}
	out := make([]string, 0, len(p.Sources))
	seen := map[string]bool{}
	for _, source := range p.Sources {
		var src string
		if p.Op == "copy" && !Inside(rootInput, source) && !Inside(root, source) {
			// External clipboard/drop items may be copied, never moved.
			if !shellSafePath(source) {
				return p, errors.New("invalid external path")
			}
			info, err := os.Lstat(source)
			if err != nil {
				return p, err
			}
			if !info.Mode().IsRegular() && !info.IsDir() {
				return p, errors.New("external links are not supported")
			}
			src, err = filepath.EvalSymlinks(source)
			if err != nil {
				return p, err
			}
			if !shellSafePath(src) || !SamePathSpelling(source, src) {
				return p, errors.New("external path is not supported by Windows Shell")
			}
		} else {
			src, e = checkedLivePath(rootInput, root, source, false)
			if e != nil {
				return p, e
			}
		}
		if strings.EqualFold(src, root) {
			return p, errors.New("cannot operate on editable root")
		}
		key := strings.ToLower(src)
		if seen[key] {
			return p, errors.New("duplicate selection")
		}
		seen[key] = true
		if (p.Op == "copy" || p.Op == "move") && Inside(src, p.Destination) {
			return p, errors.New("cannot transfer a folder into itself")
		}
		if p.Op == "move" && strings.EqualFold(filepath.Dir(src), p.Destination) {
			return p, errors.New("already in this folder")
		}
		if p.Op == "rename" {
			dst := filepath.Join(filepath.Dir(src), p.Name)
			if strings.EqualFold(src, dst) {
				return p, errors.New("name is unchanged")
			}
			if _, err := os.Lstat(dst); !os.IsNotExist(err) {
				return p, errors.New("an item with that name already exists")
			}
		}
		out = append(out, src)
	}
	for i, src := range out {
		for j, other := range out {
			if i != j && Inside(src, other) {
				return p, errors.New("nested selection is not supported")
			}
		}
	}
	p.Sources = out
	return p, nil
}

// Only an actual ordinary folder view may request a new scoped editable
// window. The request itself never enables mutations without native consent.
func (e *Explorer) CanEnableLiveEdit() bool {
	if !e.ReadOnly || e.LiveEdit || e.FindLocked || e.NamespaceKey() != "" || e.Tab().Special != "" {
		return false
	}
	path := e.Tab().Current.Path
	if vol := filepath.VolumeName(path); vol != "" && (len(vol) != 2 || len(filepath.Clean(path)) <= 3) {
		return false
	}
	return path != "" && Inside(e.Root, path) && shellSafePath(path)
}
