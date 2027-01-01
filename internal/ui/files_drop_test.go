package ui

import (
	"github.com/ryandaaa/wingo/internal/model"
	"os"
	"path/filepath"
	"testing"
)

func TestFileDropHighlightPreservesTargets(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	root, err := model.SampleRoot()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(root) })
	s := model.New(root)
	s.Surface = model.SurfaceWindow
	s.Window = "Files"
	s.Explorer.Jump(filepath.Join(root, "Documents"))
	target := filepath.Join(root, "Documents", "Design")
	for _, view := range []model.View{model.Details, model.Grid, model.Columns} {
		s.Explorer.Tab().View = view
		s.FilesDropTarget = ""
		for _, scale := range []float64{1, 1.25, 1.5} {
			before := e.Render(s, 1366, 800, scale)
			r := hitRect(t, before, "go:"+target)
			s.FilesDropTarget = target
			after := e.Render(s, 1366, 800, scale)
			now := hitRect(t, after, "go:"+target)
			if r != now || len(before.Hits) != len(after.Hits) || after.HitAt((r.X+r.W/2)*scale, (r.Y+r.H/2)*scale) != "go:"+target {
				t.Fatal(view, scale, r, now)
			}
			s.FilesDropTarget = ""
		}
	}
}
