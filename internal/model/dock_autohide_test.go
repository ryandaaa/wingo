package model

import (
	"testing"
	"time"
)

func TestDockAutoHideEdgeRegions(t *testing.T) {
	monitor := Bounds{-1920, 0, 0, 1080}
	work := Bounds{-1920, 0, 0, 1040}
	for _, tc := range []struct {
		x, y       int32
		edge, near bool
	}{
		{-900, 1039, true, true}, {-900, 1079, true, true}, {-900, 990, false, true}, {-900, 900, false, false},
		{0, 1039, false, false}, {-900, 1080, false, false},
	} {
		e, n := DockEdgeRegion(work, monitor, tc.x, tc.y, 1.25)
		if e != tc.edge || n != tc.near {
			t.Fatal(tc, e, n)
		}
	}
}
func TestDockAutoHideDelayReversalAndPins(t *testing.T) {
	now := time.Unix(100, 0)
	var m DockHideMotion
	step := func(ms int, edge, near, hold, reduced bool) (float64, bool) {
		return m.Step(now.Add(time.Duration(ms)*time.Millisecond), true, edge, near, hold, reduced)
	}
	if x, _ := step(0, false, false, false, false); x != 0 {
		t.Fatal(x)
	}
	if x, _ := step(399, false, false, false, false); x != 0 {
		t.Fatal(x)
	}
	if x, moving := step(400, false, false, false, false); x != 0 || !moving {
		t.Fatal(x, moving)
	}
	x, _ := step(485, false, false, false, false)
	if x < .49 || x > .51 {
		t.Fatal(x)
	}
	y, moving := step(485, true, true, false, false)
	if y != x || !moving {
		t.Fatal("jump on reversal", x, y)
	}
	if y, _ = step(655, false, true, false, false); y != 0 {
		t.Fatal(y)
	}
	// Near band keeps visible; leaving it waits for the delay.
	if y, _ = step(1000, false, true, false, false); y != 0 {
		t.Fatal(y)
	}
	step(1400, false, false, false, false)
	if y, _ = step(1570, false, false, false, false); y != 1 {
		t.Fatal(y)
	}
	if y, _ = step(1600, false, true, false, false); y != 1 {
		t.Fatal("hidden dock revealed away from edge", y)
	}
	if y, _ = step(1601, false, false, true, true); y != 0 {
		t.Fatal("panel or drag should reveal under reduced motion", y)
	}
	if y, _ = m.Step(now.Add(10*time.Second), false, false, false, false, false); y != 0 {
		t.Fatal("disabled", y)
	}
}
func TestDockAutoHidePreferenceAndGeometry(t *testing.T) {
	s := New(t.TempDir())
	s.Surface = SurfaceDock
	s.NativeMode = true
	s.OverlayBrutal = true
	d, _, _ := s.DockPresentation(1366, 768)
	s.DockHideProgress = .5
	shifted, _, _ := s.DockPresentation(1366, 768)
	if shifted.Tray.Y-d.Tray.Y != 32 || shifted.Slots[0].Y-d.Slots[0].Y != 32 || shifted.Weather.Y-d.Weather.Y != 32 {
		t.Fatal("not shifted together")
	}
	s.DockHideProgress = 1
	hidden, _, _ := s.DockPresentation(1366, 768)
	if hidden.Tray.Y < 768 || hidden.Weather.Y < 768 {
		t.Fatal("dock wasn't entirely hidden", hidden)
	}
	s.Panel = "Quick"
	if s.DockHideTravel() != 0 {
		t.Fatal("panel should pin visible")
	}
	s.Panel = ""
	s.Act("dock-autohide")
	if !s.DockAlwaysVisible || s.DockHideTravel() != 0 {
		t.Fatal("toggle")
	}
	p := MergePreferences(Preferences{Dark: true}, s.Preferences(), "dock-autohide")
	if !p.DockAlwaysVisible || !p.Dark {
		t.Fatal("unrelated prefs overwritten")
	}
	n := New(t.TempDir())
	n.ApplyPreferences(p)
	if !n.DockAlwaysVisible {
		t.Fatal("preference didn't persist")
	}
}

func TestDockAutoHideResumesAfterSecureDesktop(t *testing.T) {
	now := time.Unix(1000, 0)
	var m DockHideMotion
	m.Step(now, true, false, false, false, false)
	m.Step(now.Add(400*time.Millisecond), true, false, false, false, false)
	if x, _ := m.Step(now.Add(600*time.Millisecond), true, false, false, false, false); x != 1 {
		t.Fatal("precondition: hidden", x)
	}
	// Simulate many failed cursor samples while UAC/lock screen is active.
	for i := 1; i <= 80; i++ {
		m.Pause(now.Add(time.Duration(600+i*45) * time.Millisecond))
	}
	resume := now.Add(600*time.Millisecond + 81*45*time.Millisecond)
	if x, moving := m.Step(resume, true, false, false, false, false); x != 0 || moving {
		t.Fatal("must recover visible", x, moving)
	}
	if _, moving := m.Step(resume.Add(360*time.Millisecond), true, false, false, false, false); !moving {
		t.Fatal("did not resume hide after delay")
	}
	if x, _ := m.Step(resume.Add(540*time.Millisecond), true, false, false, false, false); x != 1 {
		t.Fatal("hide timer stopped after secure desktop", x)
	}
	if _, moving := m.Step(resume.Add(550*time.Millisecond), true, true, true, false, false); !moving {
		t.Fatal("bottom edge failed to reveal after UAC")
	}
	if x, _ := m.Step(resume.Add(730*time.Millisecond), true, true, true, false, false); x != 0 {
		t.Fatal("not visible after edge", x)
	}
}
