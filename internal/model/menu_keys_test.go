package model

import "testing"

func TestMenuKeysVisibleOnlyAndWrap(t *testing.T) {
	m := ContextMenu{Items: []MenuItem{{Action: "a"}, {Action: "b"}, {Action: "c"}, {Action: "d"}, {Action: "e"}}}
	if _, ok := m.KeyAction(2); ok {
		t.Fatal("unhighlighted item executed")
	}
	m.MoveKey("down", 2)
	if a, ok := m.KeyAction(2); !ok || a != "a" {
		t.Fatal(m)
	}
	m.MoveKey("end", 2)
	if a, ok := m.KeyAction(2); !ok || a != "e" || m.Scroll != 3 {
		t.Fatal(m)
	}
	m.MoveKey("down", 2)
	if a, ok := m.KeyAction(2); !ok || a != "a" || m.Scroll != 0 {
		t.Fatal(m)
	}
	m.MoveKey("up", 2)
	if a, ok := m.KeyAction(2); !ok || a != "e" || m.Scroll != 3 {
		t.Fatal(m)
	}
	m.Scroll = 0 // external scroll/viewport transition
	if _, ok := m.KeyAction(2); ok {
		t.Fatal("invisible item executable")
	}
	m.MoveKey("down", 2)
	if a, ok := m.KeyAction(2); !ok || a != "a" {
		t.Fatal(m)
	}
	m.MoveKey("home", 4)
	if m.KeyIndex != 1 || m.Scroll != 0 {
		t.Fatal(m)
	}
	m = ContextMenu{}
	m.MoveKey("end", 1)
	if _, ok := m.KeyAction(1); ok {
		t.Fatal("empty menu")
	}
}

func TestFilesMenuBindingRefusesChangedSelection(t *testing.T) {
	s := New(t.TempDir())
	s.Window = "Files"
	s.Explorer.Jump(s.Explorer.Root)
	s.Explorer.Select("a")
	s.Context("select:a", 10, 10)
	if !s.FilesMenuCurrent() {
		t.Fatal("initial binding unavailable")
	}
	s.Explorer.Select("b")
	if s.FilesMenuCurrent() {
		t.Fatal("changed selection reused menu")
	}
	s.Explorer.Select("a")
	s.Explorer.Tab().Query = "other"
	if s.FilesMenuCurrent() {
		t.Fatal("changed filter reused menu")
	}
}
