package ui

import (
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
	"testing"
)

func TestContextMenuKeyboardScrollAndHighlightAtDPI(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	s := model.New(t.TempDir())
	s.Surface = model.SurfaceWindow
	s.Window = "Files"
	s.ReducedMotion = true
	for _, dpi := range []float64{1, 1.5, 2} {
		s.Menu = model.ContextMenu{X: 150, Y: 100}
		for i := 0; i < 25; i++ {
			s.Menu.Items = append(s.Menu.Items, model.MenuItem{Label: fmt.Sprintf("Action %d", i), Action: fmt.Sprint(i)})
		}
		visible := model.ContextMenuVisibleRows(len(s.Menu.Items), 480/dpi)
		s.Menu.MoveKey("end", visible)
		f := e.Render(s, 800, 480, dpi)
		a, ok := s.Menu.KeyAction(visible)
		if !ok || a != "24" {
			t.Fatal(s.Menu)
		}
		found := false
		for _, hit := range f.Hits {
			if hit.Action == "menu:24" {
				x, y := (hit.Rect.X+hit.Rect.W/2)*dpi, (hit.Rect.Y+hit.Rect.H/2)*dpi
				if f.HitAt(x, y) != "menu:24" {
					t.Fatal("last item not hittable")
				}
				found = true
			}
			if hit.Action == "menu:0" {
				t.Fatal("hidden first row rendered")
			}
		}
		if !found {
			t.Fatal("keyboard selection not rendered")
		}
		s.Menu.MoveKey("home", visible)
		f = e.Render(s, 800, 480, dpi)
		for _, hit := range f.Hits {
			if hit.Action == "menu:24" {
				t.Fatal("hidden last row rendered")
			}
		}
	}
}
