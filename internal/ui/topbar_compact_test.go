package ui

import (
	"image"
	"math"
	"testing"
	"time"

	"github.com/ryandaaa/wingo/internal/model"
)

func TestTopBarContentSizedTargets(t *testing.T) {
	s := model.New(t.TempDir())
	s.Surface = model.SurfaceDock
	s.OverlayBrutal = true
	s.BrutalActive = true
	s.Foreground = "Chromium"
	s.ReducedMotion = true
	s.Hover = "topbar:calendar"
	s.Now = time.Date(2027, 1, 1, 17, 37, 0, 0, time.Local)
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	for _, scale := range []float64{1, 1.25, 1.5, 2} {
		f := e.Render(s, int(1366*scale), int(768*scale), scale)
		var active, clock model.Rect
		for _, h := range f.Hits {
			switch h.Action {
			case "topbar:active":
				active = h.Rect
			case "topbar:calendar":
				clock = h.Rect
			}
		}
		if active.W < 90 || active.W > 140 || clock.W < 90 || clock.W > 155 {
			t.Fatalf("oversized or missing targets at %.2f: active=%+v clock=%+v", scale, active, clock)
		}
		if off := clock.X + clock.W/2 - 683; off < -1 || off > 1 {
			t.Fatalf("clock center %.2f", off)
		}
		if active.Y != 0 || clock.Y != 0 || active.H != 32 || clock.H != 32 {
			t.Fatal("lost full-height hit target", active, clock)
		}
		// Inspect the real raster: the clock and app label's ink should be
		// centered to within a physical pixel, rather than just their rects.
		for _, r := range []model.Rect{{X: active.X + 34, Y: 4, W: active.W - 38, H: 24}, {X: clock.X + 5, Y: 4, W: clock.W - 10, H: 24}} {
			area := image.Rect(int(r.X*scale), int(r.Y*scale), int(r.Right()*scale), int(r.Bottom()*scale))
			lo, hi := area.Max.Y, area.Min.Y
			ink := parseHex(Theme(s).Ink)
			for y := area.Min.Y; y < area.Max.Y; y++ {
				for x := area.Min.X; x < area.Max.X; x++ {
					p := f.Image.RGBAAt(x, y)
					if math.Abs(float64(p.R)-float64(ink.R)) < 45 && math.Abs(float64(p.G)-float64(ink.G)) < 45 && math.Abs(float64(p.B)-float64(ink.B)) < 45 {
						lo = min(lo, y)
						hi = max(hi, y)
					}
				}
			}
			if hi <= lo || math.Abs((float64(lo+hi)+1)/2-16*scale) > 1.5 {
				t.Fatalf("visible ink not centered: scale %.2f y=%d..%d", scale, lo, hi)
			}
		}
	}
}

func TestTopBarAttentionAppearsOnlyForLiveHint(t *testing.T) {
	s := model.New(t.TempDir())
	s.Surface = model.SurfaceDock
	s.OverlayBrutal = true
	s.BrutalActive = true
	s.Foreground = "Chromium"
	s.ReducedMotion = true
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	row := model.WindowRef{ID: 21, Token: "aaaaaaaaaaaaaaaaaaaaaaaa", Title: "Terminal"}
	s.WindowGroups = map[string][]model.WindowRef{"Terminal": {row}}
	for _, scale := range []float64{1, 1.5, 2} {
		s.WindowAttention = nil
		f := e.Render(s, int(1366*scale), int(768*scale), scale)
		for _, h := range f.Hits {
			if h.Action == "workspace:panel" {
				t.Fatal("invented attention")
			}
		}
		s.MarkWindowAttention(row)
		f = e.Render(s, int(1366*scale), int(768*scale), scale)
		active := hitRect(t, f, "topbar:active")
		attention := hitRect(t, f, "workspace:panel")
		clock := hitRect(t, f, "topbar:calendar")
		if active.Right() > attention.X || attention.Right() > clock.X {
			t.Fatal("attention hit overlaps bar")
		}
	}
}
