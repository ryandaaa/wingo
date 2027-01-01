package ui

import (
	"github.com/ryandaaa/wingo/internal/model"
	"image/png"
	"os"
	"testing"
)

func TestSwitcherCardsAndPassiveOSD(t *testing.T) {
	s := model.New(t.TempDir())
	s.Surface = model.SurfaceDock
	s.Dark = true
	s.Panel = "Window switcher"
	s.SwitcherWindows = []model.WindowRef{{ID: 1, Title: "Chromium", Name: "Chromium"}, {ID: 2, Title: "WordCraft", Name: "WordCraft"}, {ID: 3, Title: "Notes", Name: "Notes"}, {ID: 4, Title: "Studio", Name: "Studio"}}
	s.SwitcherIndex = 1
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	f := e.Render(s, 1366, 768, 1)
	for _, w := range s.SwitcherWindows[:3] {
		if hitCount(f, "live-window:"+w.ActionID()) != 1 {
			t.Fatal("preview missing", w)
		}
	}
	if dir := os.Getenv("WINGO_CP77_SCREENSHOTS"); dir != "" {
		v, _ := os.Create(dir + "/switcher.png")
		png.Encode(v, f.Image)
		v.Close()
	}
	s.SwitcherIndex = 3
	f = e.Render(s, 1366, 768, 1)
	if hitCount(f, "live-window:"+s.SwitcherWindows[3].ActionID()) != 1 || hitCount(f, "live-window:"+s.SwitcherWindows[0].ActionID()) != 0 {
		t.Fatal("wrong page")
	}
	s.Panel = ""
	s.MediaIndicator = "Volume"
	s.MediaIndicatorValue = 56
	f = e.Render(s, 1366, 768, 1)
	if dir := os.Getenv("WINGO_CP77_SCREENSHOTS"); dir != "" {
		v, _ := os.Create(dir + "/osd.png")
		png.Encode(v, f.Image)
		v.Close()
	}
	if hitCount(f, "live-window:"+s.SwitcherWindows[3].ActionID()) != 0 {
		t.Fatal("ghost hit")
	}
}
