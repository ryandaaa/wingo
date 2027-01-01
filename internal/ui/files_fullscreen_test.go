package ui

import (
	"github.com/ryandaaa/wingo/internal/model"
	"testing"
)

func TestFilesFullscreenExitHit(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	for _, d := range []struct {
		w, h  int
		scale float64
	}{{1366, 768, 1}, {1035, 660, 1.5}} {
		s := model.New(t.TempDir())
		s.Surface = model.SurfaceWindow
		s.Window = "Files"
		s.NativeMode = true
		s.FilesFullscreen = true
		f := e.Render(s, d.w, d.h, d.scale)
		r := hitRect(t, f, "files:fullscreen")
		if f.HitAt((r.X+r.W/2)*d.scale, (r.Y+r.H/2)*d.scale) != "files:fullscreen" {
			t.Fatal("exit obscured")
		}
		s.FilesFullscreen = false
		f = e.Render(s, d.w, d.h, d.scale)
		for _, h := range f.Hits {
			if h.Action == "files:fullscreen" {
				t.Fatal("unexpected fullscreen button in normal view")
			}
		}
	}
}
