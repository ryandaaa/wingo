package model

// An outside click on the owned desktop closes only the shell's transient
// controls. File/desktop selection and running-window state are unchanged.
func (s *State) DismissDesktopPane() bool {
	if s.Panel == "" && len(s.Menu.Items) == 0 {
		return false
	}
	if s.Panel == "Window switcher" {
		s.SwitcherWindows = nil
	}
	s.Panel = ""
	s.Focus = ""
	s.Hover = ""
	s.Menu = ContextMenu{}
	s.PanelScrollIndicator = false
	return true
}
