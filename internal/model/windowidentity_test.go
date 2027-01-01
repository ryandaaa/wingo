package model

import "testing"

func TestWindowActionIdentityReuse(t *testing.T) {
	first := WindowIdentity{PID: 42, TID: 9, ProcessStarted: 222, Class: "ExampleWindow", Path: "C:/Example.exe"}
	copy := first
	copy.Class = "examplewindow"
	copy.Path = "c:/example.exe"
	if !first.Equal(copy) {
		t.Fatal("same identity rejected")
	}
	token := first.Token(8, "Example title")
	id, got, ok := ParseWindowActionTarget(WindowActionTarget(8, token))
	if !ok || id != 8 || got != token {
		t.Fatal("action token lost")
	}
	if _, _, ok := ParseWindowActionTarget("8"); ok {
		t.Fatal("untagged live target accepted")
	}
	reused := copy
	reused.ProcessStarted++
	if first.Equal(reused) || reused.Token(8, "Example title") == token {
		t.Fatal("recycled process accepted")
	}
	if first.Token(8, "Other title") == token || first.Token(9, "Example title") == token {
		t.Fatal("different visible target shares token")
	}
	if (WindowIdentity{}).Token(8, "x") != "" {
		t.Fatal("invalid target token")
	}
}

func TestWindowGroupKeyboardAnchorAndContext(t *testing.T) {
	s := New(t.TempDir())
	s.Surface = SurfaceDock
	s.NativeMode = true
	s.DockApps = []string{"A", "B", "C", "D"}
	s.GroupName = "C"
	s.WindowGroups = map[string][]WindowRef{"C": {{ID: 1, Token: "abc", Title: "First", CanMinimize: true, CanMaximize: true, CanResize: true}, {ID: 2, Token: "def", Title: "Second", Minimized: true}}}
	s.GroupSelection = s.WindowGroups["C"][0].ActionID()
	s.StepGroupWindow(1, 1)
	w, ok := s.SelectedGroupWindow()
	if !ok || w.ID != 2 || s.PanelScroll != 1 {
		t.Fatal(w, s.PanelScroll)
	}
	s.GroupSelection = "gone"
	if _, ok := s.SelectedGroupWindow(); ok {
		t.Fatal("stale selected row silently changed target")
	}
	s.StepGroupWindow(-1, 1)
	if w, ok := s.SelectedGroupWindow(); !ok || w.ID != 1 {
		t.Fatal(w)
	}
	x := s.WindowGroupPanelX(800, 600, 420)
	if x < 12 || x+420 > 788 {
		t.Fatal("unclamped popup", x)
	}
	s.Context("activate-window:"+s.GroupSelection, 50, 50)
	found := false
	for _, item := range s.Menu.Items {
		if item.Action == "window:close:"+s.GroupSelection {
			found = true
		}
	}
	if !found {
		t.Fatal("target close action missing")
	}
	s.Context("app:C", 50, 50)
	for _, item := range s.Menu.Items {
		if item.Action == "shell:return" {
			return
		}
	}
	t.Fatal("Return to Windows missing")
}
