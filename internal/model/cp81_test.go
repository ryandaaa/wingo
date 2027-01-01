package model

import "testing"

func TestTopBarLayoutGeometry(t *testing.T) {
	for _, w := range []float64{480, 800, 1366, 1920} {
		d := TopBar(w)
		for _, r := range []Rect{d.Start, d.Active, d.Clock, d.Tray, d.Quick, d.Inbox} {
			if r.X < 0 || r.Right() > w || r.Y < 0 || r.Bottom() > TopBarHeight {
				t.Fatal(w, r)
			}
		}
		if d.Active.Right() > d.Clock.X || d.Clock.Right() > d.Tray.X || d.Tray.Right() > d.Quick.X || d.Quick.Right() > d.Inbox.X {
			t.Fatal("collision", w, d)
		}
		if d.Clock.X+d.Clock.W/2 != w/2 {
			t.Fatal("clock not centered", w, d.Clock)
		}
	}
}
func TestTopBarWorkAreaAndDesktopInset(t *testing.T) {
	monitor := Bounds{-1920, 0, 0, 1080}
	old := Bounds{-1920, 0, 0, 1040}
	got := ReserveTopBar(monitor, old, 40)
	if got.Top != 40 || got.Bottom != 1040 || got.Left != -1920 {
		t.Fatal(got)
	}
	if ReserveTopBar(monitor, got, 40) != got {
		t.Fatal("double inset")
	}
	s := New(t.TempDir())
	s.Surface = SurfaceDesktop
	s.OverlayBrutal = true
	for _, r := range s.DesktopRects(1366, 768) {
		if r.Rect.Y < TopBarHeight {
			t.Fatal("icon behind topbar", r)
		}
	}
	if !s.MoveDesktopIcon("pc", 20, -10, 1366, 768) {
		t.Fatal("drag")
	}
	for _, r := range s.DesktopRects(1366, 768) {
		if r.Rect.Y < TopBarHeight {
			t.Fatal("drag overlapped", r)
		}
	}
}
func TestTopbarClockAndActiveApp(t *testing.T) {
	s := New(t.TempDir())
	s.Surface = SurfaceDock
	s.OverlayBrutal = true
	s.BrutalActive = true
	s.Foreground = "Chromium"
	s.WindowGroups = map[string][]WindowRef{"Chromium": {{ID: 12, Title: "Page", Name: "Chromium"}}}
	s.Act("topbar:active")
	if s.Panel != "Windows" || s.GroupName != "Chromium" {
		t.Fatal("active group")
	}
	s.Act("topbar:calendar")
	if s.Panel != "Inbox" || !s.InboxCalendar {
		t.Fatal("calendar")
	}
	s.Act("panel:Inbox")
	if s.Panel != "Inbox" || s.InboxCalendar {
		t.Fatal("notifications")
	}
	if _, _, ok := s.DockDropAppAt(1366, 768, 600, 745); ok {
		t.Fatal("ghost bottom drop")
	}
}
