package model

import (
	"errors"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
)

type BatchRenameDraft struct {
	Root, Folder, Prefix string
	Tab                  int
	Entries              []Entry
}

type BatchRenameItem struct {
	Entry Entry
	Name  string
}

func (s *State) CanBatchRename() bool {
	e := &s.Explorer
	n := len(e.SelectedPaths())
	return s.Window == "Files" && s.NativeMode && e.LiveEdit && e.CanEdit() &&
		e.Tab().Current.Path != "" && e.Tab().Special == "" && !s.FileJob.Active && n >= 2 && n <= 128
}

// Look up the selected entries in one listing pass; do not rescan a large
// folder once per selected item, or run filesystem reads on every paint.
func (s *State) batchRenameEntries() []Entry {
	if !s.CanBatchRename() {
		return nil
	}
	e := &s.Explorer
	paths := e.SelectedPaths()
	want := map[string]bool{}
	for _, path := range paths {
		want[path] = true
	}
	rows, err := e.Read(e.Tab().Current.Path, "")
	if err != nil {
		return nil
	}
	out := make([]Entry, 0, len(paths))
	for _, item := range rows {
		if !want[item.Path] {
			continue
		}
		if !item.InfoKnown || item.Link || item.Dir || !strings.EqualFold(filepath.Dir(item.Path), e.Tab().Current.Path) {
			return nil
		}
		out = append(out, item)
		if len(out) == len(paths) {
			break
		}
	}
	if len(out) != len(paths) {
		return nil
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name) })
	return out
}

func (s *State) BeginBatchRename() bool {
	rows := s.batchRenameEntries()
	if len(rows) < 2 {
		return false
	}
	e := &s.Explorer
	s.BatchRename = BatchRenameDraft{Root: e.Root, Folder: e.Tab().Current.Path, Tab: e.Active, Prefix: "File", Entries: rows}
	s.Panel = "Batch rename"
	s.PanelScroll = 0
	s.Menu = ContextMenu{}
	s.SetFocus("batch-rename")
	s.SelectAll()
	return true
}

func (d BatchRenameDraft) Plan() ([]BatchRenameItem, error) {
	if len(d.Entries) < 2 || len(d.Entries) > 128 || !validName(d.Prefix) {
		return nil, errors.New("Enter a valid name prefix")
	}
	source := map[string]bool{}
	for _, e := range d.Entries {
		if e.Dir || e.Link || !e.InfoKnown || !strings.EqualFold(filepath.Dir(e.Path), d.Folder) || !Inside(d.Root, e.Path) {
			return nil, errors.New("Only ordinary files in this folder can be renamed")
		}
		k := strings.ToLower(filepath.Base(e.Path))
		if source[k] {
			return nil, errors.New("Duplicate selected name")
		}
		source[k] = true
	}
	// Stable ordering and padded sequence preserve the selected file's extension.
	width := 2
	if len(d.Entries) >= 100 {
		width = 3
	}
	out := make([]BatchRenameItem, 0, len(d.Entries))
	for i, e := range d.Entries {
		name := fmt.Sprintf("%s_%0*d%s", d.Prefix, width, i+1, filepath.Ext(e.Name))
		if !validName(name) || source[strings.ToLower(name)] {
			return nil, errors.New("A generated name is invalid or overlaps the selection")
		}
		out = append(out, BatchRenameItem{Entry: e, Name: name})
	}
	return out, nil
}

func (s *State) BatchRenamePathsMatch() bool {
	d, e := s.BatchRename, &s.Explorer
	if !s.CanBatchRename() || s.Panel != "Batch rename" || d.Tab != e.Active || !strings.EqualFold(d.Root, e.Root) || !strings.EqualFold(d.Folder, e.Tab().Current.Path) {
		return false
	}
	paths := e.SelectedPaths()
	if len(paths) != len(d.Entries) {
		return false
	}
	seen := map[string]bool{}
	for _, path := range paths {
		seen[path] = true
	}
	for _, item := range d.Entries {
		if !seen[item.Path] {
			return false
		}
	}
	return true
}

func (s *State) BatchRenameMatchesSelection() bool {
	if !s.BatchRenamePathsMatch() {
		return false
	}
	current := s.batchRenameEntries()
	if len(current) != len(s.BatchRename.Entries) {
		return false
	}
	for i, item := range s.BatchRename.Entries {
		now := current[i]
		if now.Path != item.Path || now.Size != item.Size || !now.Modified.Equal(item.Modified) {
			return false
		}
	}
	return true
}

func (s *State) CloseBatchRename() {
	s.BatchRename = BatchRenameDraft{}
	s.Panel = ""
	s.SetFocus("")
}
