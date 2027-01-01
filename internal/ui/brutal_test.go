package ui

import (
	"github.com/ryandaaa/wingo/internal/model"
	"testing"
)

func TestBrutalRecoveryTargets(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	s := model.New(t.TempDir())
	s.Surface = model.SurfaceDock
	s.NativeMode = true
	s.OverlayBrutal = true
	s.BrutalActive = true
	s.Panel = "Tray"
	for _, scale := range []float64{1, 1.25, 1.5} {
		f := e.Render(s, 1366, 768, scale)
		hitRect(t, f, "run:panel")
		n := 0
		for _, h := range f.Hits {
			if h.Action == "shell:return" {
				n++
			}
			if h.Action == "dock:hide" || h.Action == "panel:Weather" {
				t.Fatal("unsafe or deferred action visible", h)
			}
		}
		if n < 1 {
			t.Fatal("recovery inaccessible", scale)
		}
		s.Panel = "Run"
		s.RunInput = "explorer.exe"
		s.SetFocus("run")
		f = e.Render(s, 1366, 768, scale)
		hitRect(t, f, "run:execute")
		for _, h := range f.Hits {
			if h.Action == "run:admin" {
				t.Fatal("elevated Explorer restore exposed", h)
			}
		}
		s.Panel = "Tray"
	}
}
