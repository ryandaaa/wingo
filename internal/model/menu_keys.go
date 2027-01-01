package model

import "slices"

// ContextMenuVisibleRows matches the renderer's logical-height budget.
func ContextMenuVisibleRows(count int, height float64) int {
	return max(1, min(count, int((height-24)/38)))
}

// MoveKey focuses one visible menu row. Arrow navigation wraps, and Home/End
// use the same scrolling geometry as a pointer-driven menu.
func (m *ContextMenu) MoveKey(direction string, visible int) {
	n := len(m.Items)
	if n == 0 {
		m.KeyIndex, m.Scroll = 0, 0
		return
	}
	visible = max(1, min(n, visible))
	m.Scroll = max(0, min(m.Scroll, n-visible))
	i := m.KeyIndex
	if i < 1 || i > n || i <= m.Scroll || i > m.Scroll+visible {
		i = 0
	}
	switch direction {
	case "home":
		i = 1
	case "end":
		i = n
	case "down":
		if i == 0 {
			i = m.Scroll + 1
		} else {
			i = i%n + 1
		}
	case "up":
		if i == 0 {
			i = m.Scroll + visible
		} else {
			i = (i+n-2)%n + 1
		}
	default:
		return
	}
	m.KeyIndex = i
	if i <= m.Scroll {
		m.Scroll = i - 1
	} else if i > m.Scroll+visible {
		m.Scroll = i - visible
	}
}

// KeyAction requires an explicit visible keyboard highlight. Enter with no
// highlight, even after opening a mouse menu, doesn't execute an action.
func (m ContextMenu) KeyAction(visible int) (string, bool) {
	i := m.KeyIndex
	if i < 1 || i > len(m.Items) || i <= m.Scroll || i > m.Scroll+visible {
		return "", false
	}
	a := m.Items[i-1].Action
	return a, a != ""
}

type FilesMenuContext struct {
	Tab                                                 int
	Root, Folder, Special, Query, Primary, FindSelected string
	Selection                                           []string
}

func (s *State) filesMenuContext() FilesMenuContext {
	t := s.Explorer.Tab()
	find, _ := s.SelectedFolderFind()
	return FilesMenuContext{
		Tab: s.Explorer.Active, Root: s.Explorer.Root, Folder: t.Current.Path,
		Special: t.Special, Query: t.Query, Primary: t.Current.Selected, FindSelected: find,
		Selection: s.Explorer.SelectedPaths(),
	}
}
func (s *State) BindFilesMenu() {
	if s.Window == "Files" && len(s.Menu.Items) > 0 {
		v := s.filesMenuContext()
		s.Menu.FilesContext = &v
	}
}
func (s *State) FilesMenuCurrent() bool {
	if s.Window != "Files" || s.Menu.FilesContext == nil {
		return false
	}
	a, b := s.Menu.FilesContext, s.filesMenuContext()
	return a.Tab == b.Tab && a.Root == b.Root && a.Folder == b.Folder &&
		a.Special == b.Special && a.Query == b.Query && a.Primary == b.Primary &&
		a.FindSelected == b.FindSelected && slices.Equal(a.Selection, b.Selection)
}
