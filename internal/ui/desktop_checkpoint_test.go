package ui

import (
	"github.com/ryandaaa/wingo/internal/model"
	"testing"
)

func TestDesktopCheckpointActionsReachableAtHighDPI(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	s := model.New(t.TempDir())
	s.Surface = model.SurfacePreview
	s.NativeMode = true
	s.DesktopLayoutSaved = true
	s.DesktopLayoutPrevious = true
	for _, d := range []struct {
		w, h  int
		scale float64
	}{{1366, 768, 1}, {800, 600, 1.5}} {
		s.Context("desktop:background", float64(d.w)/d.scale-10, float64(d.h)/d.scale-10)
		found := map[string]bool{}
		limit := 0
		for start := 0; start <= limit; start++ {
			s.Menu.Scroll = start
			f := e.Render(s, d.w, d.h, d.scale)
			for _, r := range f.Scrolls {
				if r.Path == "@menu" {
					limit = r.Limit
				}
			}
			for _, h := range f.Hits {
				if h.Action == "menu:desktop:save-layout" || h.Action == "menu:desktop:restore-layout" || h.Action == "menu:desktop:restore-previous-layout" {
					if f.HitAt((h.Rect.X+h.Rect.W/2)*d.scale, (h.Rect.Y+h.Rect.H/2)*d.scale) != h.Action {
						t.Fatalf("menu action unreachable %s", h.Action)
					}
					found[h.Action] = true
				}
			}
		}
		if len(found) != 3 {
			t.Fatalf("missing menu actions at %v: %v", d, found)
		}
	}
}
