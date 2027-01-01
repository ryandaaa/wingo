package model

import "testing"

func TestBrutalTopologyExactIdentityAndGeometry(t *testing.T) {
	a := BrutalMonitor{Device: "DISPLAY1", Primary: true, Bounds: Bounds{0, 0, 1920, 1080}, Work: Bounds{0, 0, 1920, 1040}, TopBarPixels: 40}
	b := BrutalMonitor{Device: "DISPLAY2", Bounds: Bounds{-1280, 0, 0, 720}, Work: Bounds{-1280, 0, 0, 720}, TopBarPixels: 32}
	plan, e := PlanBrutalMonitorTopology([]BrutalMonitor{b, a}, 2, true)
	if e != nil || len(plan) != 2 || plan[0].Device != a.Device {
		t.Fatalf("plan %+v %v", plan, e)
	}
	// The lease may change work area and enumeration order, not ownership.
	b.Work = Bounds{-1280, 32, 0, 720}
	b.Device = "display2"
	if !SameBrutalMonitorTopology(plan, []BrutalMonitor{b, a}) {
		t.Fatal("work area mutation or enumeration order changed topology")
	}
	c := a
	c.TopBarPixels = 48
	if SameBrutalMonitorTopology(plan, []BrutalMonitor{b, c}) {
		t.Fatal("scale change ignored")
	}
	c = a
	c.Bounds.Right = 1919
	if SameBrutalMonitorTopology(plan, []BrutalMonitor{b, c}) {
		t.Fatal("geometry change ignored")
	}
	c = a
	c.Device = b.Device
	if _, e := PlanBrutalMonitorTopology([]BrutalMonitor{b, c}, 2, true); e == nil {
		t.Fatal("duplicate monitor accepted")
	}
	c = a
	c.Primary = false
	if _, e := PlanBrutalMonitorTopology([]BrutalMonitor{b, c}, 2, true); e == nil {
		t.Fatal("missing primary")
	}
	c = a
	c.Bounds.Left = -1
	if _, e := PlanBrutalMonitorTopology([]BrutalMonitor{b, c}, 2, true); e == nil {
		t.Fatal("overlap accepted")
	}
	c = a
	c.Work.Bottom = 2000
	if _, e := PlanBrutalMonitorTopology([]BrutalMonitor{c}, 1, true); e == nil {
		t.Fatal("invalid work area accepted")
	}
	if _, e := PlanBrutalMonitorTopology([]BrutalMonitor{a}, 2, true); e == nil {
		t.Fatal("missing display accepted")
	}
	if SameBrutalMonitorTopology(plan, []BrutalMonitor{a}) {
		t.Fatal("hot-unplug ignored")
	}
}
