package ui

import (
	"github.com/ryandaaa/wingo/internal/model"
	"testing"
)

func TestTopBarHiddenRemovesAlphaAndHitTargets(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	s := model.New(t.TempDir())
	s.Surface = model.SurfaceDock
	s.OverlayBrutal = true
	s.BrutalActive = true
	s.TopBarManuallyHidden = true
	s.DockAlwaysVisible = false
	for _, scale := range []float64{1, 1.25, 1.5} {
		f := e.Render(s, int(1366*scale), int(768*scale), scale)
		if len(f.Hits) != 0 || f.Image.RGBAAt(15, 15).A != 0 {
			t.Fatal("ghost topbar", scale)
		}
		s.Act("panel:Start")
		f = e.Render(s, int(1366*scale), int(768*scale), scale)
		if hitCount(f, "panel:Start") != 0 || hitCount(f, "focus:search") != 1 || s.Focus != "search" {
			t.Fatal("start not accessible")
		}
		s.Act("panel:Start")
		s.TopBarManuallyHidden = false
		f = e.Render(s, int(1366*scale), int(768*scale), scale)
		if hitCount(f, "panel:Start") != 1 {
			t.Fatal("desktop bar gone")
		}
		s.TopBarManuallyHidden = true
	}
}

func TestFullscreenTopBarHasNoPixelsOrHitsButLauncherWorks(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	s := model.New(t.TempDir())
	s.Surface = model.SurfaceDock
	s.OverlayBrutal = true
	s.BrutalActive = true
	s.TopBarFullscreenHidden = true
	for _, scale := range []float64{1, 1.25, 1.5} {
		f := e.Render(s, int(1366*scale), int(768*scale), scale)
		if len(f.Hits) != 0 || f.Image.RGBAAt(15, 15).A != 0 {
			t.Fatal("hidden bar ghost", scale)
		}
		s.Act("panel:Start")
		f = e.Render(s, int(1366*scale), int(768*scale), scale)
		if hitCount(f, "panel:Start") != 0 || hitCount(f, "focus:search") != 1 {
			t.Fatal("fullscreen launcher", scale)
		}
		s.Act("panel:Start")
		s.TopBarFullscreenHidden = false
		f = e.Render(s, int(1366*scale), int(768*scale), scale)
		if hitCount(f, "panel:Start") != 1 {
			t.Fatal("bar didn't return", scale)
		}
		s.TopBarFullscreenHidden = true
	}
}
