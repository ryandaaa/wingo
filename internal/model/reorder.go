package model

// MoveIndex produces the final index when dropping source before/after target.
func MoveIndex(from, target, n int, after bool) (int, bool) {
	if from < 0 || target < 0 || from >= n || target >= n || from == target {
		return from, false
	}
	pos := target
	if after {
		pos++
	}
	if from < pos {
		pos--
	}
	if pos == from {
		return from, false
	}
	return pos, true
}
func (e *Explorer) ReorderTab(from, target int, after bool) bool {
	to, ok := MoveIndex(from, target, len(e.Tabs), after)
	if !ok {
		return false
	}
	v := e.Tabs[from]
	if from < to {
		copy(e.Tabs[from:to], e.Tabs[from+1:to+1])
	} else {
		copy(e.Tabs[to+1:from+1], e.Tabs[to:from])
	}
	e.Tabs[to] = v
	e.revealTab()
	switch {
	case e.Active == from:
		e.Active = to
	case from < e.Active && e.Active <= to:
		e.Active--
	case to <= e.Active && e.Active < from:
		e.Active++
	}
	return true
}
func (s *State) ReorderDockPin(source, target string, after bool) bool {
	from, to := -1, -1
	for i, n := range s.DockPinned {
		if n == source {
			from = i
		}
		if n == target {
			to = i
		}
	}
	pos, ok := MoveIndex(from, to, len(s.DockPinned), after)
	if !ok {
		return false
	}
	n := s.DockPinned[from]
	if from < pos {
		copy(s.DockPinned[from:pos], s.DockPinned[from+1:pos+1])
	} else {
		copy(s.DockPinned[pos+1:from+1], s.DockPinned[pos:from])
	}
	s.DockPinned[pos] = n
	old := s.DockApps
	s.DockApps = append([]string(nil), s.DockPinned...)
	for _, name := range old {
		found := false
		for _, v := range s.DockApps {
			if v == name {
				found = true
				break
			}
		}
		if !found {
			s.DockApps = append(s.DockApps, name)
		}
	}
	return true
}

type DragIndicator struct {
	Target string
	After  bool
	Active bool
}

func (s *State) CanDrag(action string) bool {
	if action == "preview:move" {
		return s.Surface == SurfacePreview && !s.PreviewMax && s.Window != ""
	}
	const prefix = "desktop-icon:"
	if len(action) > len(prefix) && action[:len(prefix)] == prefix {
		return s.DesktopLayer() && s.Window == "" && !s.DesktopIconsHidden && s.HasDesktopIcon(action[len(prefix):])
	}
	if len(action) > 4 && action[:4] == "tab:" {
		return s.Window == "Files"
	}
	if len(action) > 4 && action[:4] == "app:" && !s.IndependentWindow() {
		for _, n := range s.DockPinned {
			if n == action[4:] {
				return true
			}
		}
	}
	return false
}
