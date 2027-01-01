package model

import "path/filepath"

func (t *Tab) IsSelected(p string) bool {
	if p == t.Current.Selected {
		return true
	}
	for _, v := range t.Multi {
		if p == v {
			return true
		}
	}
	return false
}
func (e *Explorer) SelectedPaths() []string {
	if e.FindLocked {
		return nil
	}
	t := e.Tab()
	if len(t.Multi) > 0 {
		out := make([]string, 0, len(t.Multi))
		for _, p := range t.Multi {
			if t.matchesSelectionFilter(p) {
				out = append(out, p)
			}
		}
		return out
	}
	if t.Current.Selected != "" && t.matchesSelectionFilter(t.Current.Selected) {
		return []string{t.Current.Selected}
	}
	return nil
}
func (e *Explorer) SelectPaths(paths []string) {
	if e.FindLocked {
		return
	}
	t := e.Tab()
	t.Multi = make([]string, 0, len(paths))
	for _, p := range paths {
		if t.matchesSelectionFilter(p) {
			t.Multi = append(t.Multi, p)
		}
	}
	t.Current.Selected = ""
	if len(t.Multi) > 0 {
		t.Current.Selected = t.Multi[len(t.Multi)-1]
	}
	t.Anchor = t.Current.Selected
}
func (e *Explorer) SelectAllPaths() {
	if e.FindLocked {
		return
	}
	t := e.Tab()
	v, err := e.Read(t.Current.Path, t.Query)
	if err != nil {
		return
	}
	paths := make([]string, 0, min(10000, len(v)))
	for _, entry := range v {
		if len(paths) >= 10000 {
			break
		}
		paths = append(paths, entry.Path)
	}
	e.SelectPaths(paths)
}
func (e *Explorer) SelectModified(path string, ctrl, shift bool) {
	if e.FindLocked {
		return
	}
	t := e.Tab()
	if !ctrl && !shift || filepath.Dir(path) != t.Current.Path {
		e.Select(path)
		return
	}
	if shift && t.Anchor != "" && filepath.Dir(t.Anchor) == t.Current.Path {
		rows, err := e.Read(t.Current.Path, t.Query)
		if err == nil {
			a, b := -1, -1
			for i, row := range rows {
				if row.Path == t.Anchor {
					a = i
				}
				if row.Path == path {
					b = i
				}
			}
			if a >= 0 && b >= 0 {
				anchor := t.Anchor
				var v []string
				if ctrl {
					v = e.SelectedPaths()
				}
				seen := map[string]bool{}
				for _, p := range v {
					seen[p] = true
				}
				for i := min(a, b); i <= max(a, b) && len(v) < 10000; i++ {
					if !seen[rows[i].Path] {
						v = append(v, rows[i].Path)
						seen[rows[i].Path] = true
					}
				}
				e.SelectPaths(v)
				t.Current.Selected = path
				t.Anchor = anchor
				return
			}
		}
	}
	if ctrl {
		old := e.SelectedPaths()
		v := make([]string, 0, len(old)+1)
		found := false
		for _, p := range old {
			if p == path {
				found = true
				continue
			}
			if filepath.Dir(p) == t.Current.Path {
				v = append(v, p)
			}
		}
		if !found && len(v) < 10000 {
			v = append(v, path)
		}
		e.SelectPaths(v)
		t.Anchor = path
		return
	}
	e.Select(path)
}
