package ui

import (
	"github.com/ryandaaa/wingo/internal/model"
	"image/png"
	"os"
	"testing"
)

func TestBrutalTopBarNoBottomDockAtDPI(t *testing.T) {
	s := model.New(t.TempDir())
	s.Surface = model.SurfaceDock
	s.NativeMode = true
	s.BrutalActive = true
	s.OverlayBrutal = true
	s.Dark = true
	s.Foreground = "Chromium"
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	for _, scale := range []float64{1, 1.25, 1.5} {
		f := e.Render(s, int(1366*scale), int(768*scale), scale)
		for _, a := range []string{"panel:Start", "topbar:active", "topbar:calendar", "panel:Tray", "panel:Quick", "panel:Inbox"} {
			if hitCount(f, a) != 1 {
				t.Fatal(a, scale)
			}
		}
		for _, hit := range f.Hits {
			if hit.Rect.Bottom() > model.TopBarHeight {
				t.Fatal("ghost bottom", hit)
			}
		}
		if a := f.Image.RGBAAt(f.Image.Bounds().Dx()/2, f.Image.Bounds().Dy()-20).A; a != 0 {
			t.Fatal("bottom opaque", a)
		}
		if scale == 1 {
			if dir := os.Getenv("WINGO_CP81_SCREENSHOTS"); dir != "" {
				v, _ := os.Create(dir + "/topbar.png")
				png.Encode(v, f.Image)
				v.Close()
			}
		}
		s.Panel = "Start"
		f = e.Render(s, int(1366*scale), int(768*scale), scale)
		found := false
		for _, hit := range f.Hits {
			if hit.Action == "focus:search" && hit.Rect.Y >= model.TopBarHeight && hit.Rect.Y < 100 {
				found = true
			}
		}
		if !found {
			t.Fatal("Start not anchored")
		}
		if scale == 1 {
			if dir := os.Getenv("WINGO_CP81_SCREENSHOTS"); dir != "" {
				v, _ := os.Create(dir + "/start.png")
				png.Encode(v, f.Image)
				v.Close()
			}
		}
		s.Panel = ""
	}
}
