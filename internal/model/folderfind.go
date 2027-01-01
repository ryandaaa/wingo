package model

import (
	"path/filepath"
	"strings"
)

// FolderFindKey captures the exact current folder and typed query. A result
// from another tab, location, revision, or query cannot replace this view.
type FolderFindKey struct {
	Root, Folder, Query string
	Tab                 int
	Generation          uint64
}
type FolderFindView struct {
	Key                         FolderFindKey
	Active, Loading, Partial    bool
	Indexed, Inspected, Skipped int
	Error, Selected             string
	Rows                        []IndexEntry
}

func (s *State) FolderFindKey() (FolderFindKey, bool) {
	ex := &s.Explorer
	t := ex.Tab()
	q := strings.TrimSpace(t.Query)
	if s.Window != "Files" || t.Special != "" || t.Current.Path == "" || q == "" || len(q) > 2048 || !filepath.IsAbs(t.Current.Path) || !Inside(ex.Root, t.Current.Path) {
		return FolderFindKey{}, false
	}
	return FolderFindKey{ex.Root, t.Current.Path, q, ex.Active, ex.Listing.Generation}, true
}
func (s *State) FolderFindAvailable() bool {
	_, ok := s.FolderFindKey()
	return s.NativeMode && s.Explorer.Async && ok && !s.FileJob.Active
}
func (s *State) FolderFindActive() bool {
	k, ok := s.FolderFindKey()
	return s.FolderFind.Active && ok && k == s.FolderFind.Key
}
func (s *State) BeginFolderFind() (FolderFindKey, bool) {
	k, ok := s.FolderFindKey()
	if !ok || !s.FolderFindAvailable() {
		return FolderFindKey{}, false
	}
	s.FolderFind = FolderFindView{Key: k, Active: true, Loading: true}
	s.Explorer.Select("")
	s.Explorer.Tab().Current.Scroll = 0
	s.Explorer.Detail = false
	s.Explorer.FindLocked = true
	s.SetFocus("file")
	s.Panel = ""
	s.Menu = ContextMenu{}
	return k, true
}
func (s *State) EndFolderFind() {
	if s.Explorer.Tab().Current.Path == s.FolderFind.Key.Folder {
		s.Explorer.Tab().Current.Scroll = 0
	}
	s.FolderFind = FolderFindView{}
	s.Explorer.FindLocked = false
}
func (s *State) ApplyFolderFind(k FolderFindKey, rows []IndexEntry, progress IndexProgress, partial bool, message string) bool {
	if !s.FolderFindActive() || k != s.FolderFind.Key {
		return false
	}
	view := &s.FolderFind
	view.Loading = false
	view.Partial = partial
	view.Indexed = progress.Indexed
	view.Inspected = progress.Inspected
	view.Skipped = progress.Skipped
	view.Error = message
	view.Rows = nil
	view.Selected = ""
	if message != "" {
		return true
	}
	for _, r := range rows {
		if r.Path == k.Folder || !Inside(k.Folder, r.Path) {
			continue
		}
		view.Rows = append(view.Rows, r)
		if len(view.Rows) == 512 {
			view.Partial = true
			break
		}
	}
	return true
}
func (s *State) FolderFindContains(path string) bool {
	if !s.FolderFindActive() || s.FolderFind.Loading || s.FolderFind.Error != "" {
		return false
	}
	for _, r := range s.FolderFind.Rows {
		if r.Path == path {
			return true
		}
	}
	return false
}
