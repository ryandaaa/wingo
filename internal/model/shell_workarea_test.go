package model

import "testing"

func TestShellWorkAreaPreservesUnrelatedAndSecondaryReservations(t *testing.T) {
	a := BrutalMonitor{Device: "DISPLAY1", Primary: true, Bounds: Bounds{0, 0, 1920, 1080}, Work: Bounds{0, 0, 1800, 1040}, TopBarPixels: 40}
	b := BrutalMonitor{Device: "DISPLAY2", Bounds: Bounds{-1280, 0, 0, 720}, Work: Bounds{-1280, 40, 0, 720}, TopBarPixels: 32}
	// With two verified stock taskbar rectangles, each monitor's edge is
	// released independently; the unrelated right appbar is preserved.
	bars := []Bounds{{0, 1040, 1920, 1080}, {-1280, 0, 0, 40}}
	p, e := PlanShellWorkArea(a, bars)
	if e != nil || p.Original != a.Work || p.Released != "bottom" || p.Base != (Bounds{0, 0, 1800, 1080}) || p.Desired != (Bounds{0, 40, 1800, 1080}) {
		t.Fatalf("primary %+v %v", p, e)
	}
	p, e = PlanShellWorkArea(b, bars)
	if e != nil || p.Released != "top" || p.Base != b.Bounds || p.Desired != (Bounds{-1280, 32, 0, 720}) {
		t.Fatalf("secondary %+v %v", p, e)
	}
	// Whole virtual-desktop spanning geometry cannot justify either edge.
	p, e = PlanShellWorkArea(a, []Bounds{{-1280, 1040, 1920, 1080}})
	if e != nil || p.Released != "" || p.Base != a.Work {
		t.Fatal("spanning bar released", p, e)
	}
	// Existing reservation may be larger than the exact stock taskbar.
	a.Work.Bottom = 1000
	p, e = PlanShellWorkArea(a, bars)
	if e != nil || p.Released != "" || p.Base != a.Work {
		t.Fatal("unrelated bottom appbar discarded", p, e)
	}
	a.Work.Bottom = 1040
	if _, e = PlanShellWorkArea(a, append(bars, bars[0])); e == nil {
		t.Fatal("ambiguous stock reservation accepted")
	}
	a.Work = Bounds{0, 1030, 1800, 1080}
	if _, e = PlanShellWorkArea(a, nil); e == nil {
		t.Fatal("insufficient work area accepted")
	}
}
func TestShellWorkAreaAllEdgesAndAutoHide(t *testing.T) {
	m := BrutalMonitor{Device: "DISPLAY1", Primary: true, Bounds: Bounds{0, 0, 1280, 720}, TopBarPixels: 32}
	for _, tc := range []struct {
		work, bar Bounds
		edge      string
	}{
		{Bounds{0, 0, 1280, 680}, Bounds{0, 680, 1280, 720}, "bottom"},
		{Bounds{0, 40, 1280, 720}, Bounds{0, 0, 1280, 40}, "top"},
		{Bounds{40, 0, 1280, 720}, Bounds{0, 0, 40, 720}, "left"},
		{Bounds{0, 0, 1240, 720}, Bounds{1240, 0, 1280, 720}, "right"},
		{Bounds{0, 0, 1280, 720}, Bounds{0, 718, 1280, 720}, ""},
	} {
		m.Work = tc.work
		p, e := PlanShellWorkArea(m, []Bounds{tc.bar})
		if e != nil || p.Released != tc.edge || p.Base != m.Bounds || p.Desired != (Bounds{0, 32, 1280, 720}) {
			t.Fatalf("%s: %+v %v", tc.edge, p, e)
		}
	}
}

func TestShellWorkAreaSetRejectsPartialPlan(t *testing.T) {
	a := BrutalMonitor{Device: "DISPLAY1", Primary: true, Bounds: Bounds{0, 0, 1280, 720}, Work: Bounds{0, 0, 1280, 680}, TopBarPixels: 32}
	b := BrutalMonitor{Device: "DISPLAY2", Bounds: Bounds{-1280, 0, 0, 720}, Work: Bounds{-1280, 40, 0, 720}, TopBarPixels: 40}
	trays := []Bounds{{0, 680, 1280, 720}, {-1280, 0, 0, 40}}
	set, e := PlanShellWorkAreaSet([]BrutalMonitor{b, a}, 2, trays)
	if e != nil || len(set) != 2 || set[0].Monitor.Device != a.Device || set[1].Monitor.Device != b.Device {
		t.Fatalf("set %+v %v", set, e)
	}
	if set[0].Area.Desired != (Bounds{0, 32, 1280, 720}) || set[1].Area.Desired != (Bounds{-1280, 40, 0, 720}) {
		t.Fatal("incorrect independent targets")
	}
	b.Work = Bounds{-1280, 685, 0, 720}
	if set, e := PlanShellWorkAreaSet([]BrutalMonitor{a, b}, 2, trays); e == nil || set != nil {
		t.Fatal("partial plan accepted", set, e)
	}
}
