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
