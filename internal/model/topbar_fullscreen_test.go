package model

import "testing"

func TestTopBarFullscreenDistinguishesMaximizeAndMonitor(t *testing.T) {
	m := Bounds{-1920, 0, 0, 1080}
	for _, tc := range []struct {
		b                   Bounds
		caption, zoom, want bool
	}{
		{m, false, false, true},
		{m, true, false, false},
		{m, false, true, false},
		{Bounds{-1920, 32, 0, 1080}, false, false, false},
		{Bounds{-1920, 0, 1920, 1080}, false, false, false},
		{Bounds{0, 0, 1920, 1080}, false, false, false},
		{Bounds{-1921, 0, 1, 1081}, false, false, true},
	} {
		if got := FullscreenTopBar(tc.b, m, tc.caption, tc.zoom); got != tc.want {
			t.Fatal(tc, got)
		}
	}
	s := New(t.TempDir())
	s.Surface = SurfaceDock
	s.OverlayBrutal = true
	s.BrutalActive = true
	s.TopBarFullscreenHidden = true
	if s.TopBarVisible() {
		t.Fatal("fullscreen bar visible")
	}
	s.TopBarManuallyHidden = true
	s.TopBarFullscreenHidden = false
	if s.TopBarVisible() {
		t.Fatal("leaving fullscreen changed manual toggle")
	}
	s.TopBarManuallyHidden = false
	if !s.TopBarVisible() {
		t.Fatal("exit fullscreen did not restore")
	}
}
