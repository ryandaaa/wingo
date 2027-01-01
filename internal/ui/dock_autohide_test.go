package ui

import (
	"github.com/ryandaaa/wingo/internal/model"
	"testing"
)

func TestNativeOverlayNeverRevealsBottomDockAtDPI(t *testing.T) {
	for _, scale := range []float64{1, 1.25, 1.5} {
		s := model.New(t.TempDir())
		s.Surface = model.SurfaceDock
		s.NativeMode = true
		e, err := New()
		if err != nil {
			t.Fatal(err)
		}
		w, h := 1366, 768
		var f Frame
		for _, brutal := range []bool{false, true} {
			s.OverlayBrutal = brutal // before preflight succeeds, no fake dock
			for _, progress := range []float64{0, .5, 1} {
				s.DockHideProgress = progress
				s.DockAlwaysVisible = progress == 0
				f = e.RenderReusable(s, w, h, scale, f.Image)
				if len(f.Hits) != 0 {
					t.Fatal("legacy dock targets", scale, brutal, progress, f.Hits)
				}
				for i := 3; i < len(f.Image.Pix); i += 4 {
					if f.Image.Pix[i] != 0 {
						t.Fatal("legacy dock pixels", scale, brutal, progress, i)
					}
				}
			}
		}
		s.OverlayBrutal = false
		s.Act("panel:Start")
		f = e.RenderReusable(s, w, h, scale, f.Image)
		if hitCount(f, "focus:search") != 1 || hitCount(f, "panel:Start") != 0 {
			t.Fatal("tray-triggered Start inaccessible or fake dock reappeared", scale, f.Hits)
		}
		s.Act("panel:Start")
		f = e.RenderReusable(s, w, h, scale, f.Image)
		if len(f.Hits) != 0 {
			t.Fatal("closed panel retains targets", scale)
		}
		for i := 3; i < len(f.Image.Pix); i += 4 {
			if f.Image.Pix[i] != 0 {
				t.Fatal("closed overlay retains pixels", scale, i)
			}
		}
		e.Close()
	}
}
