package model

import "testing"

func TestShowDesktopRestoresOnlyOwnedLiveWindows(t *testing.T) {
	id := WindowIdentity{PID: 1, TID: 2, ProcessStarted: 3, Class: "Window", Path: "C:/App.exe"}
	if !ShowDesktopEligible(id, "Editor", false, true) || ShowDesktopEligible(id, "", false, true) || ShowDesktopEligible(id, "Editor", true, true) || ShowDesktopEligible(id, "Editor", false, false) {
		t.Fatal("incorrect eligibility")
	}
	shell := id
	shell.Class = "Shell_TrayWnd"
	if ShowDesktopEligible(shell, "Taskbar", false, true) {
		t.Fatal("shell surface included")
	}
	record := ShowDesktopRecord{HWND: 99, Identity: id, Token: id.Token(99, "Editor"), WasMaximized: true}
	if !record.Matches(99, id, "Editor", true) || record.Matches(99, id, "Editor", false) || record.Matches(99, id, "Another title", true) || record.Matches(98, id, "Editor", true) {
		t.Fatal("restore target mismatch")
	}
	changed := id
	changed.ProcessStarted++
	if record.Matches(99, changed, "Editor", true) {
		t.Fatal("PID reuse accepted")
	}
}
func TestShowDesktopMenuTogglesLabel(t *testing.T) {
	s := New(t.TempDir())
	s.Surface = SurfaceDock
	for _, shown := range []bool{false, true} {
		s.DesktopShown = shown
		s.Context("panel:Tray", 100, 100)
		want := "Show desktop"
		if shown {
			want = "Restore windows"
		}
		found := false
		for _, v := range s.Menu.Items {
			if v.Action == "desktop:show" && v.Label == want {
				found = true
			}
		}
		if !found {
			t.Fatal("missing command", shown, s.Menu.Items)
		}
	}
}

func TestShowDesktopGestureNeverRestores(t *testing.T) {
	for _, c := range []struct {
		toggle      bool
		saved, open int
		want        bool
	}{
		{false, 3, 0, false}, {false, 3, 1, false}, {true, 3, 0, true}, {true, 3, 1, false}, {true, 0, 0, false},
	} {
		if got := DesktopShouldRestore(c.toggle, c.saved, c.open); got != c.want {
			t.Fatal(c, got)
		}
	}
}
