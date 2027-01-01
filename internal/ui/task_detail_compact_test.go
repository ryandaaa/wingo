package ui

import (
	"github.com/ryandaaa/wingo/internal/model"
	"testing"
	"time"
)

func TestTaskDetailCompactScrollAndFixedActions(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	s := model.New(t.TempDir())
	s.Surface = model.SurfaceWindow
	s.Window = "Tasks"
	s.TaskSelected = 1
	s.TaskSelectedCreated = 10
	s.Tasks = model.ProcessSnapshot{Time: time.Now(), Processes: []model.Process{{PID: 1, Created: 10, Name: "Example browser", App: true, CPU: 5, CPUKnown: true, Memory: 24 << 20, MemoryKnown: true}}}
	for _, d := range []struct {
		w, h int
		sc   float64
	}{{1160, 720, 1}, {1280, 800, 1.25}, {1035, 660, 1.5}, {720, 520, 1.5}} {
		s.TaskDetailScroll = 0
		f := e.Render(s, d.w, d.h, d.sc)
		limit := 0
		compact := false
		for _, r := range f.Scrolls {
			if r.Path == "@task-detail" {
				limit = r.Limit
				compact = true
			}
		}
		seen := map[string]bool{}
		for pos := 0; pos <= limit; pos++ {
			s.TaskDetailScroll = pos
			f = e.Render(s, d.w, d.h, d.sc)
			var bounds model.Rect
			for _, h := range f.Hits {
				if h.Label == "Process details" {
					bounds = h.Rect
				}
			}
			for _, h := range f.Hits {
				if h.Action == "task:close-detail" || h.Action == "task:end" || h.Action == "task:metric:CPU" || h.Action == "task:metric:Memory" || h.Action == "task:metric:I/O" || h.Action == "task:metric:Network" || h.Action == "task:metric:GPU" {
					if h.Rect.X >= bounds.X && h.Rect.Right() <= bounds.Right()+.01 && h.Rect.Y >= bounds.Y && h.Rect.Bottom() <= bounds.Bottom()+.01 {
						seen[h.Action] = true
					}
					if h.Action == "task:close-detail" || h.Action == "task:end" {
						if h.Rect.X < bounds.X || h.Rect.Right() > bounds.Right() || h.Rect.Y < bounds.Y || h.Rect.Bottom() > bounds.Bottom() {
							t.Fatalf("fixed action outside detail %v %v", d, h)
						}
					}
				}
			}
		}
		if !seen["task:close-detail"] || !seen["task:end"] {
			t.Fatalf("required actions missing %v", d)
		}
		if compact {
			for _, metric := range taskNames {
				if !seen["task:metric:"+metric] {
					t.Fatalf("metric %s unreachable %v", metric, d)
				}
			}
		}
	}
}
