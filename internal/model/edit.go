package model

import (
	"strings"
	"unicode"
)

type Edit struct{ Caret, Anchor int }

func (s *State) textPtr() *string {
	switch s.Focus {
	case "batch-rename":
		return &s.BatchRename.Prefix
	case "run":
		return &s.RunInput
	case "emoji":
		return &s.Emoji.Query
	case "clip":
		return &s.ClipHistory.Query
	case "calc":
		return &s.CalcInput
	case "calc-unit":
		return &s.CalcUnits.Input
	case "calc-programmer":
		return &s.CalcProg.Input
	case "file":
		return &s.Explorer.Tab().Query
	case "task":
		return &s.TaskQuery
	case "inventory":
		return &s.Inventory.Query
	case "events":
		return &s.EventLog.Query
	case "registry-address":
		return &s.Registry.Address
	case "registry-search":
		return &s.Registry.Query
	case "disk-search":
		return &s.DiskQuery
	case "archive-search":
		return &s.Archive.Query
	case "archive-dest":
		return &s.Archive.ExtractParent
	case "notes-search":
		return &s.NoteSpace.Query
	case "notes-find":
		return &s.NoteSpace.FindQuery
	case "search", "folder", "rename", "address":
		return &s.Query
	}
	return nil
}
func (s *State) TextFocused() bool { return s.textPtr() != nil }
func (s *State) SetFocus(f string) {
	if f != "" && s.Window == "Files" {
		s.Explorer.ResetTypeahead()
	}
	s.Focus = f
	if p := s.textPtr(); p != nil {
		n := len([]rune(*p))
		s.Edit = Edit{n, n}
	} else {
		s.Edit = Edit{}
	}
}
func (s *State) Selection() (int, int) {
	p := s.textPtr()
	if p == nil {
		return 0, 0
	}
	n := len([]rune(*p))
	a, b := max(0, min(n, s.Edit.Caret)), max(0, min(n, s.Edit.Anchor))
	return min(a, b), max(a, b)
}
func (s *State) SelectedText() string {
	p := s.textPtr()
	if p == nil {
		return ""
	}
	a, b := s.Selection()
	return string([]rune(*p)[a:b])
}
func (s *State) SelectAll() {
	if p := s.textPtr(); p != nil {
		s.Edit = Edit{len([]rune(*p)), 0}
	}
}
func (s *State) ReplaceText(v string) {
	p := s.textPtr()
	if p == nil {
		return
	}
	v = strings.Map(func(r rune) rune {
		if r < ' ' || r == 127 {
			return -1
		}
		return r
	}, v)
	confirm := false
	if s.Focus == "calc" && strings.HasSuffix(strings.TrimSpace(v), "=") {
		v = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(v), "="))
		confirm = true
	}
	a, b := s.Selection()
	r := []rune(*p)
	insert := []rune(v)
	if len(insert) > 4096 {
		insert = insert[:4096]
	}
	result := append(append(append([]rune(nil), r[:a]...), insert...), r[b:]...)
	if len(result) > 4096 {
		return
	}
	next := string(result)
	changed := *p != next
	if changed && s.Focus == "run" {
		s.RunRevision++
		s.RunStatus = ""
	}
	*p = next
	s.Edit = Edit{a + len(insert), a + len(insert)}
	if s.Focus == "calc" {
		s.CalcEvaluated = false
		s.CalcError = ""
		s.CalcResult = ""
		if confirm {
			s.EvaluateCalc()
		}
	}
	if s.Focus == "registry-search" {
		s.Registry.KeyScroll = 0
		s.Registry.ValueScroll = 0
		if _, ok := s.Registry.SelectedValue(); !ok {
			s.Registry.Selected = ""
			s.Registry.Detail = RegistryValueDetail{}
		}
	}
	if s.Focus == "events" {
		s.EventLog.Scroll = 0
		if _, ok := s.EventLog.SelectedRecord(); !ok {
			s.EventLog.Selected = ""
			s.EventLog.Detail = EventDetail{}
		}
	}
	if s.Focus == "inventory" {
		s.Inventory.Scroll = 0
	}
	if s.Focus == "notes-find" && changed {
		s.NoteSpace.FindStatus = ""
	}
	if s.Focus == "emoji" {
		s.Emoji.Scroll = 0
		s.Emoji.Cursor = 0
	}
	if s.Focus == "clip" {
		s.ClipHistory.Scroll = 0
	}
	if s.Focus == "disk-search" {
		s.DiskScroll = 0
	}
	if s.Focus == "archive-search" {
		s.Archive.Scroll = 0
		s.Archive.Selected = nil
		s.Archive.Anchor = ""
	}
	if s.Focus == "file" {
		s.Explorer.Tab().Current.Scroll = 0
		if changed {
			// A new result set is a new selection context. In particular,
			// a hidden prior selection must not remain a delete/cut target.
			s.Explorer.Select("")
			s.FilesDetailScroll = 0
		}
	} else if s.Focus == "task" {
		s.TaskScroll = 0
	} else if s.Focus == "search" {
		s.ResetSearchCursor()
	}
}
func (s *State) Input(r rune) {
	if s.Focus == "calc" && r >= ' ' && r != 127 {
		s.CalcKey(string(r))
		return
	}
	if r >= ' ' && r != 127 {
		if s.Focus == "" && len(s.Menu.Items) == 0 {
			if s.IsSearchPanel() {
				s.SetFocus("search")
			} else if s.FolderFindActive() {
				s.SetFocus("file")
			}
		}
		s.ReplaceText(string(r))
	}
}
func (s *State) Erase() {
	if p := s.textPtr(); p != nil {
		a, b := s.Selection()
		if a == b && a > 0 {
			s.Edit = Edit{a, a - 1}
		}
		s.ReplaceText("")
	}
}
func (s *State) DeleteForward() {
	if p := s.textPtr(); p != nil {
		a, b := s.Selection()
		if a == b && b < len([]rune(*p)) {
			s.Edit = Edit{a, b + 1}
		}
		s.ReplaceText("")
	}
}
func wordRune(r rune) bool { return unicode.IsLetter(r) || unicode.IsNumber(r) || r == '_' }
func (s *State) MoveCaret(dir int, byWord, extend bool) {
	p := s.textPtr()
	if p == nil {
		return
	}
	r := []rune(*p)
	pos := max(0, min(len(r), s.Edit.Caret))
	a, b := s.Selection()
	if !extend && !byWord && a != b {
		if dir < 0 {
			pos = a
		} else {
			pos = b
		}
	} else if byWord {
		if dir < 0 {
			for pos > 0 && !wordRune(r[pos-1]) {
				pos--
			}
			for pos > 0 && wordRune(r[pos-1]) {
				pos--
			}
		} else {
			for pos < len(r) && wordRune(r[pos]) {
				pos++
			}
			for pos < len(r) && !wordRune(r[pos]) {
				pos++
			}
		}
	} else {
		pos = max(0, min(len(r), pos+dir))
	}
	s.Edit.Caret = pos
	if !extend {
		s.Edit.Anchor = pos
	}
}
func (s *State) EdgeCaret(end, extend bool) {
	p := s.textPtr()
	if p == nil {
		return
	}
	pos := 0
	if end {
		pos = len([]rune(*p))
	}
	s.Edit.Caret = pos
	if !extend {
		s.Edit.Anchor = pos
	}
}

// DismissFilesAddressEdit returns to the actual current folder's breadcrumbs
// without navigating or retaining a stale selection from the discarded draft.
func (s *State) DismissFilesAddressEdit() bool {
	if s.Window != "Files" || s.Focus != "address" {
		return false
	}
	s.Query = ""
	s.SetFocus("")
	return true
}

func (s *State) FocusAddress() {
	s.Query = s.Explorer.Tab().Current.Path
	if s.Query == "" {
		s.Query = s.Explorer.Root
	}
	s.SetFocus("address")
	s.SelectAll()
}
