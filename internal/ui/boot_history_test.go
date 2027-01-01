package ui

import (
	"github.com/ryandaaa/wingo/internal/model"
	"testing"
	"time"
)

func TestBootHistoryToolbarAndScroll(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	s := model.New(t.TempDir())
	s.Window = "Tasks"
	s.Surface = model.SurfaceWindow
	s.TaskTab = "Startup apps"
	s.TaskBootView = true
	for i := 0; i < 50; i++ {
		s.TaskBoot.Samples = append(s.TaskBoot.Samples, model.BootSample{Time: time.Now(), Record: uint64(i + 1), Total: model.BootDuration{MS: 23000, Known: true}})
		s.TaskBoot.Impacts = append(s.TaskBoot.Impacts, model.BootImpact{Name: "Example", Record: uint64(i + 1), Delay: model.BootDuration{MS: 342, Known: true}})
	}
	for _, scale := range []float64{1, 1.25, 1.5} {
		f := e.Render(s, 1366, 900, scale)
		sameControlY(t, f, "task:boot-back", "task:boot-refresh")
		sameControlY(t, f, "focus:task", "task:theme")
		for _, h := range f.Hits {
			if h.Action == "task:pause" || h.Action == "task:compare" {
				t.Fatal("irrelevant boot control", h.Action)
			}
		}
		seen := map[string]bool{}
		for _, reg := range f.Scrolls {
			if reg.Limit > 0 {
				seen[reg.Path] = true
			}
		}
		if !seen["@task-boot-impact"] || !seen["@task-boot-samples"] {
			t.Fatal("scroll missing")
		}
	}
}
