package ui

import (
	"github.com/ryandaaa/wingo/internal/model"
	"testing"
)

func TestWorkspaceAndPreviewControlsDPI(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	s := model.New(t.TempDir())
	s.NativeMode = true
	s.Surface = model.SurfaceDock
	rows := []model.WorkspaceWindow{{Ref: model.WindowRef{ID: 1, Token: "000000000000000000000001", Title: "Window one"}, Current: true, Desktop: "a"}, {Ref: model.WindowRef{ID: 2, Token: "000000000000000000000002", Title: "Window two"}, Desktop: "b"}}
	s.SetWorkspaceSnapshot(model.WorkspaceSnapshot{Available: true, RegistryOrdered: true, Groups: model.GroupWorkspaces(rows)})
	s.WorkspaceSelected = rows[0].Ref.ActionID()
	s.WorkspaceTarget = "b"
	for _, scale := range []float64{1, 1.25, 1.5} {
		s.Panel = "Workspaces"
		f := e.Render(s, 1366, 768, scale)
		sameControlY(t, f, "workspace:new", "workspace:refresh")
		sameControlY(t, f, "workspace:close-ask", "workspace:move-mode")
		hitRect(t, f, "workspace:switch:b")
		s.BrutalActive = true
		s.WindowGroups = map[string][]model.WindowRef{"Files": {rows[0].Ref, rows[1].Ref}}
		f = e.Render(s, 1366, 768, scale)
		for _, h := range f.Hits {
			if h.Action == "workspace:new" || h.Action == "workspace:switch:b" {
				t.Fatal("unavailable workspace action exposed")
			}
		}
		hitRect(t, f, "shell:return")
		hitRect(t, f, "activate-window:"+rows[0].Ref.ActionID())
		hitRect(t, f, "desktop:show")
		s.BrutalActive = false
		s.Panel = "Windows"
		s.GroupPreview = true
		s.GroupName = "Files"
		s.WindowGroups = map[string][]model.WindowRef{"Files": {rows[0].Ref, rows[1].Ref}}
		f = e.Render(s, 1366, 768, scale)
		sameControlY(t, f, "live-window:"+rows[0].Ref.ActionID(), "live-window:"+rows[1].Ref.ActionID())
	}
}

func TestTaskSearchIsInToolbar(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	s := model.New(t.TempDir())
	s.Window = "Tasks"
	s.Surface = model.SurfaceWindow
	for _, tab := range []string{"Processes", "Startup apps"} {
		s.TaskTab = tab
		for _, scale := range []float64{1, 1.25, 1.5} {
			f := e.Render(s, 1366, 768, scale)
			sameControlY(t, f, "focus:task", "task:pause")
			sameControlY(t, f, "focus:task", "task:theme")
		}
		f := e.Render(s, 770, 730, 1.5)
		var search, toolbar model.Rect
		for _, v := range f.Hits {
			if v.Action == "focus:task" {
				search = v.Rect
			}
			if v.Action == "task:tab:Processes" {
				toolbar = v.Rect
			}
		}
		if search.W == 0 || search.Y < toolbar.Bottom() {
			t.Fatalf("compact search not on separate toolbar row: %v %v", search, toolbar)
		}
	}
}

func TestRegistryWorkspaceEmptyTargetDPI(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	s := model.New(t.TempDir())
	s.NativeMode = true
	s.Surface = model.SurfaceDock
	s.Panel = "Workspaces"
	a := "{01010101-0101-0101-0101-010101010101}"
	b := "{02020202-0202-0202-0202-020202020202}"
	row := model.WorkspaceWindow{Ref: model.WindowRef{ID: 1, Token: "000000000000000000000001", Title: "Window one"}, Desktop: b, Current: true}
	groups, ok := model.MergeWorkspaceRegistry([]model.WorkspaceWindow{row}, model.WorkspaceRegistry{IDs: []string{a, b}, Current: b}, map[string]string{a: "Code", b: "Writing"})
	if !ok {
		t.Fatal("fixture")
	}
	s.SetWorkspaceSnapshot(model.WorkspaceSnapshot{Available: true, RegistryOrdered: true, CurrentDesktop: b, Groups: groups})
	s.WorkspaceSelected = row.Ref.ActionID()
	s.WorkspaceTarget = a
	s.WorkspaceMoveMode = true
	for _, scale := range []float64{1, 1.25, 1.5} {
		f := e.Render(s, 1366, 768, scale)
		sameControlY(t, f, "workspace:cancel-move", "workspace:move")
		var found bool
		for _, hit := range f.Hits {
			if hit.Action == "workspace:target:"+a && hit.Rect.W > 0 && hit.Rect.H > 0 {
				found = true
			}
		}
		if !found {
			t.Fatalf("empty desktop missing at %.2f", scale)
		}
	}
}
