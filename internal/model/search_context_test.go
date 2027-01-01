package model

import "testing"

func TestSearchContextPreservesAppPinsAndStableOpen(t *testing.T) {
	s := testSearchState(t)
	s.Query = "viewer"
	s.Apps = []App{{Name: "Viewer", Path: "viewer.exe"}}
	row := s.SearchRows()[0]
	s.Context(row.Action, 20, 20)
	seenOpen, seenPin, seenDock := false, false, false
	for _, item := range s.Menu.Items {
		if item.Action == row.Action {
			seenOpen = true
		}
		if item.Action == "pin:Viewer" {
			seenPin = true
		}
		if item.Action == "dockpin:Viewer" {
			seenDock = true
		}
	}
	if !seenOpen || !seenPin || !seenDock {
		t.Fatal(s.Menu)
	}
	s.Apps[0].Path = "replacement.exe"
	s.Context(row.Action, 20, 20)
	if len(s.Menu.Items) != 0 {
		t.Fatal("stale menu reopened")
	}
}
