package ui

import (
	"github.com/ryandaaa/wingo/internal/model"
	"testing"
	"time"
)

func TestDiskModeGeometry(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	s := model.New(t.TempDir())
	s.Surface = model.SurfaceWindow
	s.Window = "Disk"
	s.Disk = model.DiskReport{Root: "C:/Example/Nested", Allocated: true, Finished: time.Now()}
	s.DiskOrigin = "C:/Example"
	for _, size := range [][3]float64{{1366, 768, 1}, {1366, 850, 1.25}, {1280, 800, 1.5}, {900, 650, 1.5}} {
		f := e.Render(s, int(size[0]), int(size[1]), size[2])
		sameControlY(t, f, "disk:logical", "disk:allocated")
		l, r := hitRect(t, f, "disk:logical"), hitRect(t, f, "disk:allocated")
		if l.Right() > r.X+.01 || r.Right()*size[2] > size[0] {
			t.Fatal(size, l, r)
		}
		for _, a := range []string{"disk:choose", "disk:root", "disk:up"} {
			h := hitRect(t, f, a)
			for _, m := range []model.Rect{l, r} {
				if min(h.Right(), m.Right()) > max(h.X, m.X) && min(h.Bottom(), m.Bottom()) > max(h.Y, m.Y) {
					t.Fatal(size, a, h, m)
				}
			}
		}
	}
	s.DiskLoading = true
	f := e.Render(s, 1280, 800, 1)
	for _, h := range f.Hits {
		if h.Action == "disk:logical" || h.Action == "disk:allocated" {
			t.Fatal("mode action exposed while loading", h)
		}
	}
}

// Inspect rendered ink, not just the hit rectangle. A previous double
// baseline calculation made the glyphs visibly low despite equal hit Y.
func TestDiskToolbarInkVerticallyCentered(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	s := model.New(t.TempDir())
	s.Surface = model.SurfaceWindow
	s.Window = "Disk"
	s.Dark = true
	s.Accent = utilityLavenderAccent
	p := utilityPalette(diskPalette(s.Dark), s)
	for _, scale := range []float64{1, 1.25, 1.5} {
		frame := e.Render(s, 1366, 800, scale)
		for _, item := range []struct{ action, ink string }{{"disk:logical", p.Paper}, {"disk:allocated", p.Sub}} {
			r := hitRect(t, frame, item.action)
			want := parseHex(item.ink)
			lo, hi := 100000, -1
			for y := int((r.Y + 5) * scale); y < int((r.Bottom()-5)*scale); y++ {
				for x := int((r.X + 7) * scale); x < int((r.Right()-7)*scale); x++ {
					c := frame.Image.RGBAAt(x, y)
					if c == want {
						lo = min(lo, y)
						hi = max(hi, y)
					}
				}
			}
			if hi < lo {
				t.Fatal("label ink not found", item.action, scale)
			}
			center := (float64(lo+hi) + 1) / 2
			target := (r.Y + r.H/2) * scale
			if center < target-3*scale || center > target+2*scale {
				t.Fatal("optically low or high", item.action, scale, center, target)
			}
		}
	}
}
