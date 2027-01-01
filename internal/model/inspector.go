package model

import (
	"errors"
	"path/filepath"
	"sort"
	"strings"
)

type InspectorTarget struct {
	Path             string
	Selected, Folder bool
	Entry            Entry
	Known            bool
}

// Inspect the single selected item, or the current directory if no item is
// selected. A Home/namespace/multi-selection is not a fictitious folder.
func (s *State) InspectorTarget() (InspectorTarget, bool) {
	e := &s.Explorer
	if s.Window != "Files" || !e.DetailsVisible() || e.NamespaceKey() != "" || e.FindLocked || len(e.SelectedPaths()) > 1 {
		return InspectorTarget{}, false
	}
	p := e.Tab().Current.Selected
	selected := p != ""
	if !selected {
		p = e.Tab().Current.Path
	}
	if p == "" || !filepath.IsAbs(p) || !Inside(e.Root, p) {
		return InspectorTarget{}, false
	}
	out := InspectorTarget{Path: p, Selected: selected, Folder: !selected, Entry: Entry{Path: p, Name: filepath.Base(p), Dir: !selected}}
	// Reading the selected root's parent would escape the current scope.
	if !strings.EqualFold(filepath.Clean(e.Root), filepath.Clean(p)) {
		if v, ok := e.EntryAt(p); ok {
			out.Entry = v
			out.Known = true
			out.Folder = v.Dir && !v.Link
		}
	}
	return out, true
}

func (e *Explorer) InspectorChildren(path string) ([]Entry, error) {
	if !filepath.IsAbs(path) || !Inside(e.Root, path) {
		return nil, errors.New("outside selected workspace")
	}
	var rows []Entry
	var err error
	if e.Async {
		rows, err = e.readAsync(path)
	} else {
		r := ReadListing(ListingRequest{Path: path})
		rows, err = r.Entries, r.Err
	}
	if err != nil {
		return nil, err
	}
	// Copy the cached backing array before sorting. Gallery and text filters
	// affect the list view, not the actual item's contents or count.
	rows = append([]Entry(nil), rows...)
	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i].Dir != rows[j].Dir {
			return rows[i].Dir
		}
		return naturalCompare(strings.ToLower(rows[i].Name), strings.ToLower(rows[j].Name)) < 0
	})
	return rows, nil
}
func (s *State) InspectorChild(path string) (Entry, bool) {
	t, ok := s.InspectorTarget()
	if !ok || !t.Folder || !strings.EqualFold(filepath.Clean(filepath.Dir(path)), filepath.Clean(t.Path)) || !Inside(s.Explorer.Root, path) {
		return Entry{}, false
	}
	rows, err := s.Explorer.InspectorChildren(t.Path)
	if err != nil {
		return Entry{}, false
	}
	for _, v := range rows {
		if v.Path == path && !v.Link {
			return v, true
		}
	}
	return Entry{}, false
}
func (s *State) ReviewRecentDetails(path string) bool {
	if s.Window != "Files" || s.Explorer.FindLocked || s.Explorer.NamespaceKey() != "" || !Inside(s.Explorer.Root, path) || s.RecentManaged && !s.RecentAllowed {
		return false
	}
	for _, p := range s.Recent {
		if p == path {
			if s.Explorer.Tab().Current.Path != "" {
				s.Explorer.Jump("")
			}
			s.Explorer.Select(path)
			s.Explorer.Detail = true
			s.FilesDetailScroll = 0
			s.Focus = ""
			return true
		}
	}
	return false
}

func (s *State) PicturesSurface() bool {
	t := s.Explorer.Tab()
	return s.Window == "Files" && s.Explorer.NamespaceKey() == "" && !s.Explorer.FindLocked && t.Current.Path != "" &&
		(t.Special == "Gallery" || strings.EqualFold(filepath.Base(t.Current.Path), "Pictures"))
}
