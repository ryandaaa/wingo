package model

import "testing"

func TestOverlayDisplayPlanUsesStableUniqueDeviceAndPrimary(t *testing.T) {
	v := []OverlayDisplay{{"DISPLAY2", false}, {"DISPLAY1", true}, {"DISPLAY3", false}}
	p, e := PlanOverlayDisplays(v, 0, true)
	if e != nil || len(p) != 3 || !p[0].Primary || p[0].Index != 1 || p[0].Device != "DISPLAY1" {
		t.Fatalf("primary plan %+v %v", p, e)
	}
	p, e = PlanOverlayDisplays(v, 0, false)
	if e != nil || len(p) != 1 || p[0].Device != "DISPLAY2" || !p[0].Primary {
		t.Fatalf("single display must own recovery %+v", p)
	}
	for _, bad := range [][]OverlayDisplay{{}, {{"a", false}}, {{"a", true}, {"A", false}}, {{"a", true}, {"b", true}}, {{"", true}}, {{"a", true}, {"b", false}, {"c", false}, {"d", false}, {"e", false}}} {
		if _, e := PlanOverlayDisplays(bad, 0, true); e == nil {
			t.Fatalf("accepted invalid plan %+v", bad)
		}
	}
}

func TestOverlaySecondaryKeepsRecoveryWithoutDuplicateShortcutOwner(t *testing.T) {
	s := New(t.TempDir())
	s.Surface = SurfaceDock
	s.OverlayMulti = true
	for _, primary := range []bool{true, false} {
		s.OverlayPrimary = primary
		s.Context("panel:Tray", 10, 10)
		shortcut, restore := false, false
		for _, v := range s.Menu.Items {
			if v.Action == "shortcut:panel" {
				shortcut = true
			}
			if v.Action == "shell:return" {
				restore = true
			}
		}
		if shortcut != primary || !restore {
			t.Fatalf("wrong recovery/shortcut ownership %v", s.Menu.Items)
		}
	}
}

func TestSingleBrutalDisplayRejectsUncoveredOrChangedTopology(t *testing.T) {
	good := []OverlayDisplay{{"DISPLAY1", true}}
	if !SingleBrutalDisplay(good, 1, "display1") || !SingleBrutalDisplay(good, 1, "") {
		t.Fatal("single primary refused")
	}
	for _, c := range []struct {
		displays []OverlayDisplay
		count    int
		expected string
	}{
		{good, 2, "DISPLAY1"},
		{good, 0, "DISPLAY1"},
		{good, 1, "DISPLAY2"},
		{[]OverlayDisplay{{"DISPLAY1", true}, {"DISPLAY2", false}}, 2, "DISPLAY1"},
		{[]OverlayDisplay{{"DISPLAY1", false}}, 1, "DISPLAY1"},
		{[]OverlayDisplay{{"", true}}, 1, ""},
		{nil, 1, "DISPLAY1"},
	} {
		if SingleBrutalDisplay(c.displays, c.count, c.expected) {
			t.Fatalf("unsafe topology accepted: %+v", c)
		}
	}
}
