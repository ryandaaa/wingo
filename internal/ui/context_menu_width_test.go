package ui

import (
	"github.com/ryandaaa/wingo/internal/model"
	"testing"
)

func TestContextMenuMeasuresLabelsAndKeepsEdgeHits(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	s := model.New(t.TempDir())
	s.Surface = model.SurfaceWindow
	s.Window = "Files"
	for _, d := range []struct {
		w, h  int
		scale float64
	}{{1366, 768, 1}, {1280, 800, 1.25}, {1035, 660, 1.5}} {
		s.Menu = model.ContextMenu{X: float64(d.w)/d.scale - 9, Y: float64(d.h)/d.scale - 9, Items: []model.MenuItem{{Label: "Open", Icon: "external-link", Action: "open"}, {Label: "Windows properties", Icon: "info", Action: "properties"}}}
		f := e.Render(s, d.w, d.h, d.scale)
		var menu model.Rect
		for _, h := range f.Hits {
			if h.Label == "Context menu" {
				menu = h.Rect
			}
		}
		if menu.W < 150 || menu.W >= 245 || menu.Right() > float64(d.w)/d.scale || menu.Bottom() > float64(d.h)/d.scale {
			t.Fatalf("menu width/placement %v: %+v", d, menu)
		}
		for _, h := range f.Hits {
			if h.Action == "menu:properties" && f.HitAt((h.Rect.X+h.Rect.W/2)*d.scale, (h.Rect.Y+h.Rect.H/2)*d.scale) != h.Action {
				t.Fatal("properties inaccessible")
			}
		}
	}
}
