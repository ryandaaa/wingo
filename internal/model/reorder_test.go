package model

import (
	"reflect"
	"testing"
)

func TestTabReorderKeepsActiveAndHistory(t *testing.T) {
	e := NewExplorer(t.TempDir())
	e.Tabs = []Tab{{Query: "one"}, {Query: "two"}, {Query: "three"}}
	e.Active = 1
	if !e.ReorderTab(0, 2, true) || e.Active != 0 || e.Tab().Query != "two" || e.Tabs[2].Query != "one" {
		t.Fatal(e.Active, e.Tabs)
	}
	if !e.ReorderTab(0, 2, true) || e.Active != 2 || e.Tab().Query != "two" {
		t.Fatal(e.Active, e.Tabs)
	}
}
func TestDockReorderRunning(t *testing.T) {
	s := New(t.TempDir())
	s.DockPinned = []string{"Files", "Nada", "Studio"}
	s.DockApps = []string{"Files", "Nada", "Studio", "Other"}
	if !s.ReorderDockPin("Studio", "Files", false) || !reflect.DeepEqual(s.DockApps, []string{"Studio", "Files", "Nada", "Other"}) {
		t.Fatal(s.DockApps)
	}
	if s.ReorderDockPin("Other", "Files", false) {
		t.Fatal("running-only item should not be reordered")
	}
}
