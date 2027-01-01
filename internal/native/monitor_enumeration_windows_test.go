//go:build windows

package native

import (
	"sync"
	"testing"
)

func TestConcurrentNativeReadOnlyEnumeration(t *testing.T) {
	// Actual Windows runtime test, no changes to shell/windows or settings.
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 3; j++ {
				monitors := listMonitors()
				seen := map[string]bool{}
				for _, m := range monitors {
					if m.Device == "" || seen[m.Device] {
						t.Errorf("invalid monitor snapshot")
					}
					seen[m.Device] = true
				}
				windows := windowList(0)
				ids := map[uintptr]bool{}
				for _, w := range windows {
					if ids[w.Handle] || !w.Identity.Valid() {
						t.Errorf("enumeration mixed invalid snapshots")
					}
					ids[w.Handle] = true
				}
			}
		}()
	}
	wg.Wait()
}

func TestBrutalWorkAreaFingerprintDoesNotHideChangedLease(t *testing.T) {
	a := topBarWorkLease{Device: "DISPLAY1", Handle: 1, TopBarPixels: 40, Monitor: rect{0, 0, 1920, 1080}, Original: rect{0, 0, 1920, 1040}, Base: rect{0, 0, 1920, 1080}, Desired: rect{0, 40, 1920, 1080}, Valid: true}
	b := a
	b.Device = "display1"
	b.Handle = 2
	if a.fingerprint() == "" || a.fingerprint() != b.fingerprint() {
		t.Fatal("cross-process fingerprint changed")
	}
	b = a
	b.Original.B--
	if a.fingerprint() == b.fingerprint() {
		t.Fatal("changed original area ignored")
	}
	b = a
	b.TopBarPixels = 48
	if a.fingerprint() == b.fingerprint() {
		t.Fatal("changed scale ignored")
	}
	b = a
	b.Valid = false
	if b.fingerprint() != "" {
		t.Fatal("invalid lease encoded")
	}
}

func TestNativeBrutalTopologyReadOnly(t *testing.T) {
	monitors, plan, e := readBrutalDisplayTopology(true)
	if e != nil {
		t.Skipf("No verified physical work-area topology on runner: %v", e)
	}
	if len(monitors) != len(plan) || len(plan) == 0 || !plan[0].Primary {
		t.Fatalf("incomplete topology: %v", plan)
	}
	for _, m := range monitors {
		if m.TopBarPixels <= 0 {
			t.Fatal("missing observed scale")
		}
	}
	t.Logf("Verified %d display(s), primary top-bar pixels %d (read-only)", len(plan), plan[0].TopBarPixels)
}

func TestNativeStockTrayGeometryReadOnly(t *testing.T) {
	rects, e := verifiedStockTrayRects()
	if e != nil {
		t.Skipf("Stock Explorer tray geometry unavailable: %v", e)
	}
	for _, r := range rects {
		if r.Right <= r.Left || r.Bottom <= r.Top {
			t.Fatal("invalid stock tray geometry")
		}
	}
	t.Logf("Read %d verified stock tray rectangle(s), no setting changes", len(rects))
}

func TestWorkAreaSetFingerprintOrderAndCompleteness(t *testing.T) {
	a := topBarWorkLease{Device: "DISPLAY1", Handle: 1, TopBarPixels: 32, Monitor: rect{0, 0, 1280, 720}, Original: rect{0, 0, 1280, 680}, Base: rect{0, 0, 1280, 720}, Desired: rect{0, 32, 1280, 720}, Valid: true}
	b := a
	b.Device = "DISPLAY2"
	b.Handle = 2
	b.Monitor = rect{-1280, 0, 0, 720}
	b.Original = b.Monitor
	b.Base = b.Monitor
	b.Desired = rect{-1280, 32, 0, 720}
	x := topBarWorkLeaseSet{[]topBarWorkLease{a, b}}
	y := topBarWorkLeaseSet{[]topBarWorkLease{b, a}}
	if x.fingerprint() == "" || x.fingerprint() != y.fingerprint() {
		t.Fatal("order changed set identity")
	}
	if x.fingerprint() == (topBarWorkLeaseSet{[]topBarWorkLease{a}}).fingerprint() {
		t.Fatal("missing display not detected")
	}
	y.Leases[0].Original.B--
	if x.fingerprint() == y.fingerprint() {
		t.Fatal("changed secondary work area ignored")
	}
	if (topBarWorkLeaseSet{[]topBarWorkLease{a, a}}).valid() {
		t.Fatal("duplicate display accepted")
	}
}
