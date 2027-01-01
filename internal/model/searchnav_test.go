package model

import (
	"fmt"
	"testing"
)

func testSearchState(t *testing.T) *State {
	t.Helper()
	s := New(t.TempDir())
	s.NativeMode = true
	s.Explorer.Async = true
	s.Explorer.ReadOnly = true
	s.Panel = "Start"
	return s
}
func TestSearchStartTypingAndRank(t *testing.T) {
	s := testSearchState(t)
	s.Apps = []App{{Name: "Notepad++"}, {Name: "My Pad"}, {Name: "Pad"}, {Name: "Launchpad"}, {Name: "Padding"}}
	for _, r := range "pad" {
		s.Input(r)
	}
	if s.Query != "pad" || s.Focus != "search" {
		t.Fatal(s.Query, s.Focus)
	}
	r := s.SearchRows()
	want := []string{"Pad", "Padding", "My Pad", "Launchpad", "Notepad++"}
	if len(r) != len(want) {
		t.Fatal(r)
	}
	for i, w := range want {
		if r[i].App.Name != w {
			t.Fatal(i, r[i], w)
		}
	}
	if s.SearchSelection(r, false) != r[0].Action {
		t.Fatal("first row not selected")
	}
	s.StepSearch(1, 2)
	if s.SearchSelection(r, false) != r[1].Action || s.PanelScroll != 0 {
		t.Fatal("down")
	}
	s.StepSearch(1, 2)
	if s.SearchSelection(r, false) != r[2].Action || s.PanelScroll != 1 {
		t.Fatal("scroll to focused row")
	}
	s.StepSearch(-1, 2)
	s.StepSearch(-1, 2)
	if s.SearchSelection(r, false) != r[0].Action || s.PanelScroll != 0 {
		t.Fatal("up")
	}
	s.Input('x')
	if s.SearchCursor != "" || s.PanelScroll != 0 || len(s.SearchRows()) != 0 {
		t.Fatal("edit retained stale choice")
	}
}
func TestSearchExplicitChoiceCannotLaunchReplacement(t *testing.T) {
	s := testSearchState(t)
	s.Query = "viewer"
	s.SetFocus("search")
	s.Apps = []App{{Name: "Viewer", Path: "one.exe"}, {Name: "Viewer Beta", Path: "old.exe"}}
	r := s.SearchRows()
	s.StepSearch(1, 5)
	old := r[1].Action
	if old != s.SearchSelection(r, false) {
		t.Fatal("selection")
	}
	s.Apps[1].Path = "new.exe" // mutation in place, not just a new slice
	r = s.SearchRows()
	if s.SearchSelection(r, false) != "" {
		t.Fatal("stale action implicitly replaced")
	}
	if _, ok := s.ResolveSearchRow(old); ok {
		t.Fatal("old path still launchable")
	}
	s.StepSearch(1, 5)
	if s.SearchSelection(r, false) != r[0].Action {
		t.Fatal("explicit reselection")
	}
	s.ResetSearchCursor()
	s.Panel = "Quick"
	if _, ok := s.ResolveSearchRow(r[0].Action); ok {
		t.Fatal("launch outside search")
	}
}
func TestSearchCalculatorCanStepToMatchingApp(t *testing.T) {
	s := testSearchState(t)
	s.Query = "2+2"
	s.Apps = []App{{Name: "2+2 Tools"}}
	r := s.SearchRows()
	if s.SearchSelection(r, true) != SearchCalcAction {
		t.Fatal("calc default")
	}
	s.StepSearch(1, 5)
	if s.SearchSelection(r, true) != r[0].Action {
		t.Fatal("calc to row")
	}
	s.StepSearch(-1, 5)
	if s.SearchSelection(r, true) != SearchCalcAction {
		t.Fatal("row to calc")
	}
}
func BenchmarkSearchCached512(b *testing.B) {
	s := New(b.TempDir())
	s.NativeMode = true
	s.Explorer.Async = true
	s.Explorer.ReadOnly = true
	s.Panel = "Search"
	s.Query = "app"
	for i := 0; i < 512; i++ {
		s.Apps = append(s.Apps, App{Name: fmt.Sprintf("App %03d", i), Path: fmt.Sprintf("app%03d.exe", i)})
	}
	s.SearchRows()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if len(s.SearchRows()) != 512 {
			b.Fatal("rows")
		}
	}
}
