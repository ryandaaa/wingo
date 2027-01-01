package model

import (
	"fmt"
	"testing"
	"time"
)

func TestDiscoveryGateCoalescesBurst(t *testing.T) {
	var g DiscoveryGate
	t0 := time.Unix(100, 0)
	if start, _ := g.Request(t0, 180*time.Millisecond); !start {
		t.Fatal("initial scan blocked")
	}
	for i := 0; i < 100; i++ {
		if start, _ := g.Request(t0.Add(time.Duration(i)*time.Millisecond), 180*time.Millisecond); start {
			t.Fatal("overlapping scan")
		}
	}
	if !g.Done() {
		t.Fatal("lost pending refresh")
	}
	if start, wait := g.Request(t0.Add(100*time.Millisecond), 180*time.Millisecond); start || wait != 80*time.Millisecond {
		t.Fatal(start, wait)
	}
	if start, _ := g.Request(t0.Add(181*time.Millisecond), 180*time.Millisecond); !start {
		t.Fatal("pending refresh did not start")
	}
	if g.Done() {
		t.Fatal("unexpected extra scan")
	}
}
func TestAppIconsBoundedAndStalePath(t *testing.T) {
	apps := []App{{Name: "A", Path: "a.exe"}, {Name: "B", Path: "new.exe"}, {Name: "C"}}
	order := []string{"A", "A", "C", "B"}
	cached := map[string]string{"A": "A.EXE", "B": "old.exe"}
	desired, req := PlanAppIcons(order, apps, cached, 128)
	if len(desired) != 2 || len(req) != 1 || req[0].Name != "B" || req[0].Path != "new.exe" {
		t.Fatal(desired, req)
	}
	for i := 0; i < 200; i++ {
		name := fmt.Sprint(i)
		apps = append(apps, App{Name: name, Path: name + ".exe"})
		order = append(order, name)
	}
	desired, req = PlanAppIcons(order, apps, nil, 500)
	if len(desired) != 128 || len(req) != 128 {
		t.Fatal("cache unbounded", len(desired), len(req))
	}
}
func TestAsyncInitialPinsPreserveUser(t *testing.T) {
	defaults := []string{"Files", "Studio"}
	if !CanExpandInitialPins(defaults, defaults, false, false) {
		t.Fatal("defaults should expand")
	}
	if CanExpandInitialPins(defaults, defaults, true, false) || CanExpandInitialPins(defaults, defaults, false, true) || CanExpandInitialPins(defaults, []string{"Different"}, false, false) {
		t.Fatal("user pins overridden")
	}
}

func TestPackagedAppIconSourceIdentity(t *testing.T) {
	id := "Microsoft.WindowsCalculator_8wekyb3d8bbwe!App"
	apps := []App{{Name: "Calculator (Windows)", AUMID: id}, {Name: "Bad", AUMID: "shell:AppsFolder"}, {Name: "Mixed", Path: "x.exe", AUMID: id}}
	desired, req := PlanAppIcons([]string{"Calculator (Windows)", "Bad", "Mixed"}, apps, nil, 128)
	if len(req) != 1 || req[0].AUMID != id || req[0].Path != "" || desired[req[0].Name] != req[0].CacheKey() {
		t.Fatal(desired, req)
	}
	_, req = PlanAppIcons([]string{"Calculator (Windows)"}, apps, desired, 128)
	if len(req) != 0 {
		t.Fatal("cached package icon requested again", req)
	}
	apps[0].AUMID = "Microsoft.WindowsCalculator_8wekyb3d8bbwe!AnotherApp"
	_, req = PlanAppIcons([]string{"Calculator (Windows)"}, apps, desired, 128)
	if len(req) != 1 || req[0].AUMID == id {
		t.Fatal("stale AUMID icon retained", req)
	}
}
