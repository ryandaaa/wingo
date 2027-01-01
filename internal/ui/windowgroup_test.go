package ui

import (
	"github.com/ryandaaa/wingo/internal/model"
	"testing"
)

func TestNativeGroupAndReturnActions(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	s := model.New(t.TempDir())
	s.NativeMode = true
	s.Surface = model.SurfaceDock
	s.DockApps = []string{"Example", "Files", "Studio"}
	s.GroupName = "Example"
	s.WindowGroups = map[string][]model.WindowRef{"Example": {{ID: 7, Token: "000000000000000000000007", Title: "Example window", CanResize: true}, {ID: 8, Token: "000000000000000000000008", Title: "Example document", Minimized: true}}}
	s.GroupSelection = s.WindowGroups["Example"][0].ActionID()
	for _, d := range [][3]float64{{1366, 768, 1}, {1280, 720, 1.5}, {800, 600, 1}} {
		s.Panel = "Windows"
		f := e.Render(s, int(d[0]), int(d[1]), d[2])
		has := map[string]bool{}
		for _, v := range f.Hits {
			has[v.Action] = true
		}
		for _, a := range []string{"activate-window:7/000000000000000000000007", "snap:choose:7/000000000000000000000007", "window-menu:8/000000000000000000000008"} {
			if !has[a] {
				t.Fatalf("%s unavailable %v", a, d)
			}
		}
		s.Panel = "Tray"
		f = e.Render(s, int(d[0]), int(d[1]), d[2])
		found := false
		for _, v := range f.Hits {
			if v.Action == "shell:return" {
				found = true
			}
		}
		if !found {
			t.Fatal("Return to Windows inaccessible", d)
		}
	}
}
