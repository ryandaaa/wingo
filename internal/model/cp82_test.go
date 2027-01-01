package model

import "testing"

func TestTopBarPermanentUntilManualToggle(t *testing.T) {
	s := New(t.TempDir())
	s.Surface = SurfaceDock
	s.OverlayBrutal = true
	s.BrutalActive = true
	s.DockAlwaysVisible = false
	if !s.TopBarVisible() {
		t.Fatal("desktop should show")
	}
	s.Panel = "Window switcher"
	if !s.TopBarVisible() {
		t.Fatal("bar not permanent")
	}
	s.TopBarManuallyHidden = true
	if s.TopBarVisible() {
		t.Fatal("manual toggle ignored")
	}
	s.Panel = "Start"
	if s.TopBarVisible() {
		t.Fatal("start should not undo explicit hide")
	}
	s.TopBarManuallyHidden = false
	if !s.TopBarVisible() {
		t.Fatal("manual reveal ignored")
	}
}
