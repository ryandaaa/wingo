package ui

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"strings"
	"testing"

	"github.com/ryandaaa/wingo/internal/model"
)

func TestLegacyTrayGrid(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	s := model.New(t.TempDir())
	s.Surface = model.SurfaceDock
	s.NativeMode, s.OverlayBrutal, s.BrutalActive, s.LegacyTrayEnabled = true, true, true, true
	s.Panel = "Tray"
	icon := image.NewRGBA(image.Rect(0, 0, 32, 32))
	draw.Draw(icon, icon.Bounds(), image.NewUniform(color.RGBA{R: 231, G: 34, B: 98, A: 255}), image.Point{}, draw.Src)
	s.LegacyTrayItems = []model.LegacyTrayItem{{Key: 100, Name: "Missing bitmap", Interactive: true}}
	for i := 1; i <= 24; i++ {
		s.LegacyTrayItems = append(s.LegacyTrayItems, model.LegacyTrayItem{Key: uint64(i), Name: fmt.Sprintf("Owner %d", i), Tooltip: fmt.Sprintf("Tooltip %d", i), Bitmap: icon, Interactive: i != 2})
	}
	for _, dark := range []bool{false, true} {
		s.Dark = dark
		for _, scale := range []float64{1, 1.25, 1.5} {
			s.LegacyTrayScroll = 0
			s.Hover = "legacy-tray:1"
			f := e.Render(s, 1366, 768, scale)
			var n int
			var grid ScrollRegion
			var recoveryY = hitRect(t, f, "run:panel").Y
			hitRect(t, f, "shell:return")
			for _, scroll := range f.Scrolls {
				if scroll.Path == "@legacy-tray" {
					grid = scroll
				}
			}
			if grid.Limit != 2 {
				t.Fatalf("scroll %+v", grid)
			}
			for _, h := range f.Hits {
				if !strings.HasPrefix(h.Action, "legacy-tray") {
					continue
				}
				n++
				if h.Rect.Bottom() > recoveryY || h.Rect.X < grid.Rect.X || h.Rect.Right() > grid.Rect.Right() || h.Rect.Y < grid.Rect.Y || h.Rect.Bottom() > grid.Rect.Bottom() {
					t.Fatalf("icon overlaps grid or recovery at %v: %+v", scale, h)
				}
				if h.Action == "legacy-tray:2" || h.Action == "legacy-tray:100" {
					t.Fatalf("unavailable icon can dispatch: %+v", h)
				}
				if h.Action == "legacy-tray:1" {
					if h.Label != "Owner 1: Tooltip 1" {
						t.Fatal(h)
					}
					x, y := int((h.Rect.X+h.Rect.W/2)*scale), int((h.Rect.Y+h.Rect.H/2)*scale)
					if got := f.Image.RGBAAt(x, y); got != (color.RGBA{R: 231, G: 34, B: 98, A: 255}) {
						t.Fatalf("actual icon not rendered at %.2f: %v", scale, got)
					}
				}
			}
			if n != 15 {
				t.Fatalf("%d visible icons", n)
			}
			s.LegacyTrayScroll = 99
			f = e.Render(s, 1366, 768, scale)
			hitRect(t, f, "legacy-tray:24")
			for _, h := range f.Hits {
				if h.Action == "legacy-tray:1" {
					t.Fatal("scrolled icon remained hit-testable")
				}
			}
		}
	}
	s.LegacyTrayEnabled = false
	f := e.Render(s, 1366, 768, 1)
	hitRect(t, f, "run:panel")
	hitRect(t, f, "shell:return")
	for _, h := range f.Hits {
		if strings.HasPrefix(h.Action, "legacy-tray") {
			t.Fatal("disabled feature has icons")
		}
	}
}

func TestLegacyTrayEmptyAndSmall(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	s := model.New(t.TempDir())
	s.Surface = model.SurfaceDock
	s.NativeMode, s.OverlayBrutal, s.BrutalActive, s.LegacyTrayEnabled = true, true, true, true
	s.Panel = "Tray"
	for _, dims := range [][2]int{{1366, 768}, {640, 400}, {320, 240}} {
		for _, scale := range []float64{1, 1.5} {
			f := e.Render(s, dims[0], dims[1], scale)
			r, q := hitRect(t, f, "shell:return"), hitRect(t, f, "run:panel")
			if r.Y <= q.Bottom() || q.Y < model.TopBarHeight || r.Bottom() > float64(dims[1])/scale {
				t.Fatalf("recovery buttons clipped at %v %.2f: %+v %+v", dims, scale, r, q)
			}
			for _, h := range f.Hits {
				if strings.HasPrefix(h.Action, "legacy-tray") {
					t.Fatal("empty grid has fake icons")
				}
			}
		}
	}
}
