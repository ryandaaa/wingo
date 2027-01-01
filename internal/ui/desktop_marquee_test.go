package ui

import (
	"github.com/ryandaaa/wingo/internal/model"
	"testing"
)

func TestDesktopMarqueePaintAndSelectionAtDPI(t *testing.T) {
	s := model.New(t.TempDir())
	s.Surface = model.SurfaceDesktop
	s.OverlayBrutal = true
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	for _, scale := range []float64{1, 1.25, 1.5} {
		before := e.Render(s, int(1366*scale), int(768*scale), scale)
		s.BeginDesktopMarquee(320, 300, false)
		s.UpdateDesktopMarquee(5, 40, 1366, 768)
		if len(s.DesktopSelectedIDs()) < 2 {
			t.Fatal("icons not selected")
		}
		after := e.Render(s, int(1366*scale), int(768*scale), scale)
		x, y := int(210*scale), int(160*scale)
		if before.Image.RGBAAt(x, y) == after.Image.RGBAAt(x, y) {
			t.Fatal("marquee is not visible", scale)
		}
		if after.HitAt(float64(x), float64(y)) != "" {
			t.Fatal("marquee hijacked hit targets")
		}
		s.EndDesktopMarquee(false)
		s.SetDesktopSelection(nil)
	}
}
