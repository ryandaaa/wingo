package ui

import (
	"github.com/ryandaaa/wingo/internal/model"
	"testing"
	"time"
)

func TestProcessTreeToggleAndExpanderHitGeometry(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	s := model.New(t.TempDir())
	s.Surface = model.SurfaceWindow
	s.Window = "Tasks"
	s.TaskTree = true
	s.TaskSort = "Name"
	s.Tasks = model.ProcessSnapshot{Time: time.Now(), Processes: []model.Process{{Name: "A browser", PID: 1, Created: 1, App: true}, {Name: "A worker", PID: 2, ParentPID: 1, Created: 2}}}
	for _, d := range []struct {
		w, h int
		sc   float64
	}{{1160, 720, 1}, {1200, 800, 1.25}, {1035, 660, 1.5}} {
		f := e.Render(s, d.w, d.h, d.sc)
		foundToggle, foundExpander := false, false
		for _, h := range f.Hits {
			if h.Action == "task:tree" {
				foundToggle = true
			}
			if h.Action == "task:tree-node:1:1" {
				foundExpander = true
				if f.HitAt((h.Rect.X+h.Rect.W/2)*d.sc, (h.Rect.Y+h.Rect.H/2)*d.sc) != h.Action {
					t.Fatal("expander obscured", d)
				}
			}
		}
		if !foundToggle || !foundExpander {
			t.Fatalf("tree action inaccessible: %v", d)
		}
	}
}
