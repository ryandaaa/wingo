package model

import "testing"

func TestDockGeometry(t *testing.T) {
	for _, w := range []float64{640, 720, 800, 1024, 1366, 1920} {
		for n := 0; n < 50; n++ {
			d := Dock(w, 768, n)
			for i, r := range d.Slots {
				if r.W < 48 || r.H != 50 || r.Y != 707 {
					t.Fatalf("%v %d %+v", w, n, r)
				}
				if d.Weather.W > 0 && r.X < d.Weather.Right()+12-0.001 {
					t.Fatal("weather overlap")
				}
				if r.Right() > d.Tray.X-12+0.001 {
					t.Fatal("tray overlap")
				}
				if i > 0 && r.X-d.Slots[i-1].Right() < 3.999 {
					t.Fatal("gap")
				}
			}
			if !d.Overflow && d.VisibleApps != n {
				t.Fatal("lost app")
			}
		}
	}
}
func TestOverflowKeepsActiveApp(t *testing.T) {
	s := New(t.TempDir())
	s.DockApps = []string{"A", "B", "C", "D", "E", "F", "G", "H", "I", "J", "K", "L", "M", "N", "O", "P"}
	s.Window = "Tasks"
	d, v, h := s.DockPresentation(800, 768)
	if !d.Overflow || len(v) == 0 {
		t.Fatal(d)
	}
	found := false
	for _, n := range v {
		if n == "Task Manager" {
			found = true
		}
	}
	if !found {
		t.Fatal("active app hidden")
	}
	if len(v)+len(h) != len(s.DockNames()) {
		t.Fatal("overflow duplicated/lost")
	}
}

func TestTraySymmetricNoOverlaps(t *testing.T) {
	for _, width := range []float64{320, 480, 640, 720, 800, 1024, 1366, 1920} {
		d := Dock(width, 768, 6)
		c := ArrangeTray(d.Tray)
		rows := []Rect{c.Hidden, c.Quick, c.Inbox}
		for i, r := range rows {
			if r.W < 24 || r.X < d.Tray.X || r.Right() > d.Tray.Right() || r.Y < d.Tray.Y || r.Bottom() > d.Tray.Bottom() {
				t.Fatal(width, r, d.Tray)
			}
			if i > 0 && r.X < rows[i-1].Right() {
				t.Fatal("tray collision", width, r)
			}
		}
		if delta := (c.Hidden.X - d.Tray.X) - (d.Tray.Right() - c.Inbox.Right()); delta > 0.01 || delta < -0.01 {
			t.Fatal("outer padding asymmetric", width, delta)
		}
	}
}

func TestCompactDockKeepsClockAndRealNativeHasNoPhantomWeather(t *testing.T) {
	s := New(t.TempDir())
	s.NativeMode = true
	s.DockApps = []string{"Files", "Notes", "Calculator", "Photos", "Studio", "A", "B", "C"}
	for _, w := range []float64{520, 600, 640, 690, 910, 1366} {
		d, v, hidden := s.DockPresentation(w, 768)
		if d.Weather.W != 0 || !ArrangeTray(d.Tray).Clock || len(v)+len(hidden) != len(s.DockNames()) {
			t.Fatalf("native dock lost clock/app or phantom weather at %.0f %+v", w, d)
		}
		for _, r := range d.Slots {
			if r.Right() > d.Tray.X-12+.01 || r.W < 48 {
				t.Fatalf("overlap %.0f %+v", w, r)
			}
		}
	}
}
