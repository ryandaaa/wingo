package model

import (
	"errors"
	"os"
	"path"
	"path/filepath"
)

const MaxArchiveDragBytes uint64 = 256 << 20
const MaxArchiveDragItems = 128

// ArchiveDragPlan only allows siblings in the currently visible archive
// folder. Dragging an already-selected row preserves multi-selection; an
// unselected row starts a fresh single-row selection.
func (a *Archive) ArchiveDragPlan(row string) ([]string, error) {
	if a.Busy || a.Extracting || a.ExtractPanel || a.Path == "" || a.Error != "" {
		return nil, errors.New("Archive unavailable")
	}
	if n, e := archiveName(row); e != nil || n != row || path.Base(n) != n {
		return nil, errors.New("Invalid archive row")
	}
	found := false
	for _, v := range a.Visible() {
		if v.Name == row {
			found = true
			break
		}
	}
	if !found {
		return nil, errors.New("Archive selection changed")
	}
	id := path.Join(a.Folder, row)
	if !a.Selected[id] {
		if !a.Select(row, false, false) {
			return nil, errors.New("Archive selection changed")
		}
	}
	ids := a.SelectedPaths()
	if len(ids) == 0 || len(ids) > MaxArchiveDragItems {
		return nil, errors.New("Drag up to 128 items, or use Extract selected")
	}
	subset := archiveSelectionSet(ids)
	var total uint64
	files := 0
	for _, v := range a.Entries {
		if !archiveEntrySelectedMap(v.Name, subset) {
			continue
		}
		files++
		if v.Size > MaxArchiveDragBytes-total {
			return nil, errors.New("Selection exceeds 256 MiB; use Extract selected")
		}
		total += v.Size
	}
	if files > 2048 {
		return nil, errors.New("Selection has too many files for drag; use Extract selected")
	}
	return ids, nil
}

// Build the exact sibling paths for native copy-only drag from the already
// validated extraction tree. No path from the archive is ever used directly
// outside this fresh staging destination.
func ArchiveDragPreparedEntries(dest, folder string, selected []string) (string, []Entry, error) {
	if len(selected) == 0 || len(selected) > MaxArchiveDragItems {
		return "", nil, errors.New("Invalid archive drag selection")
	}
	if folder != "" {
		if v, e := archiveName(folder); e != nil || v != folder {
			return "", nil, errors.New("Invalid archive folder")
		}
	}
	parent := dest
	if folder != "" {
		parent = filepath.Join(dest, filepath.FromSlash(folder))
	}
	root, e := os.OpenRoot(parent)
	if e != nil {
		return "", nil, e
	}
	defer root.Close()
	entries := make([]Entry, 0, len(selected))
	seen := map[string]bool{}
	for _, v := range selected {
		name := path.Base(v)
		if n, e := archiveName(v); e != nil || n != v || path.Join(folder, name) != v || seen[name] {
			return "", nil, errors.New("Archive selection changed")
		}
		seen[name] = true
		st, e := root.Lstat(name)
		if e != nil || !IndexItemAllowed(st) || (!st.IsDir() && !st.Mode().IsRegular()) {
			return "", nil, errors.New("A prepared archive item is unavailable")
		}
		entries = append(entries, Entry{Path: filepath.Join(parent, name), Name: name, Dir: st.IsDir(), InfoKnown: true, Modified: st.ModTime(), Size: st.Size()})
	}
	return parent, entries, nil
}
