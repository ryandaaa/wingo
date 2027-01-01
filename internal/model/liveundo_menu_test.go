package model

import "testing"

func TestLiveUndoMenuScope(t *testing.T) {
	s := New(t.TempDir())
	s.Window = "Files"
	s.Explorer.ReadOnly = true
	s.Explorer.LiveEdit = true
	s.Explorer.LiveUndoAvailable = true
	s.Context("noop", 10, 10)
	found := false
	for _, v := range s.Menu.Items {
		if v.Action == "fileop:undo" {
			found = true
		}
	}
	if !found {
		t.Fatal("undo unavailable")
	}
	s.Explorer.ShowNamespace(RecycleNamespace)
	s.Context("noop", 10, 10)
	for _, v := range s.Menu.Items {
		if v.Action == "fileop:undo" {
			t.Fatal("undo exposed in read-only namespace")
		}
	}
}
