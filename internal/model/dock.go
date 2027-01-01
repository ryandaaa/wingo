package model

func (s *State) WindowApp() string {
	switch s.Window {
	case "Capture":
		return "Screenshot"
	case "Archive":
		return "Archives"
	case "Photo":
		return "Photos"
	case "Calc":
		return "Calculator"
	case "Registry":
		return "Registry Editor"
	case "Events":
		return "Event Viewer"
	case "Devices":
		return "Device Manager"
	case "Tasks":
		return "Task Manager"
	case "Disk":
		return "Disk usage"
	}
	return s.Window
}
func (s *State) DockNames() []string {
	all := append([]string(nil), s.DockApps...)
	if n := s.WindowApp(); n != "" {
		seen := false
		for _, v := range all {
			if v == n {
				seen = true
				break
			}
		}
		if !seen {
			all = append(all, n)
		}
	}
	return all
}
func (s *State) DockPresentation(w, h float64) (DockLayout, []string, []string) {
	names := s.DockNames()
	d := dockLayout(w, h+s.DockHideTravel(), len(names), !s.NativeMode || s.OverlayBrutal)
	visible := append([]string(nil), names[:min(d.VisibleApps, len(names))]...)
	active := s.WindowApp()
	if s.Foreground != "" {
		active = s.Foreground
	}
	if active != "" && len(visible) > 0 {
		inside := false
		exists := false
		for _, n := range visible {
			if n == active {
				inside = true
			}
		}
		for _, n := range names {
			if n == active {
				exists = true
			}
		}
		if !inside && exists {
			visible[len(visible)-1] = active
		}
	}
	var hidden []string
	for _, n := range names {
		seen := false
		for _, v := range visible {
			if n == v {
				seen = true
				break
			}
		}
		if !seen {
			hidden = append(hidden, n)
		}
	}
	return d, visible, hidden
}
