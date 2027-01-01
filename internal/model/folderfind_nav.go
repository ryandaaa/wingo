package model

// SameScope excludes query text but includes tab and listing generation.
func (a FolderFindKey) SameScope(b FolderFindKey) bool {
	return a.Root == b.Root && a.Folder == b.Folder && a.Tab == b.Tab && a.Generation == b.Generation
}
func (s *State) RequeryFolderFind(k FolderFindKey) bool {
	cur, ok := s.FolderFindKey()
	if !ok || k != cur || !s.FolderFind.Active || !k.SameScope(s.FolderFind.Key) {
		return false
	}
	v := &s.FolderFind
	v.Key = k
	v.Loading = true
	v.Error = ""
	v.Partial = false
	v.Rows = nil
	v.Selected = ""
	s.Explorer.Tab().Current.Scroll = 0
	return true
}
func (s *State) SelectFolderFind(path string) bool {
	if !s.FolderFindContains(path) {
		return false
	}
	s.FolderFind.Selected = path
	return true
}
func (s *State) SelectedFolderFind() (string, bool) {
	p := s.FolderFind.Selected
	return p, p != "" && s.FolderFindContains(p)
}
func (s *State) StepFolderFind(delta, visible int) {
	if !s.FolderFindActive() || s.FolderFind.Loading || s.FolderFind.Error != "" || len(s.FolderFind.Rows) == 0 || delta == 0 {
		return
	}
	rows := s.FolderFind.Rows
	pos := -1
	for i, r := range rows {
		if r.Path == s.FolderFind.Selected {
			pos = i
			break
		}
	}
	if pos < 0 {
		pos = 0
		if delta < 0 {
			pos = len(rows) - 1
		}
	} else {
		pos = max(0, min(len(rows)-1, pos+delta))
	}
	s.FolderFind.Selected = rows[pos].Path
	if visible > 0 {
		scroll := &s.Explorer.Tab().Current.Scroll
		if pos < *scroll {
			*scroll = pos
		}
		if pos >= *scroll+visible {
			*scroll = pos - visible + 1
		}
		*scroll = min(max(0, len(rows)-visible), max(0, *scroll))
	}
}
