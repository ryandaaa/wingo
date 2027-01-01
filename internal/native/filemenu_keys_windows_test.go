//go:build windows

package native

import (
	"github.com/ryandaaa/wingo/internal/model"
	"github.com/ryandaaa/wingo/internal/ui"
	"os"
	"path/filepath"
	"testing"
)

func TestFilesContextAnchorOnlySelectedVisibleRow(t *testing.T) {
	s := model.New(t.TempDir())
	s.Window = "Files"
	s.Surface = model.SurfaceWindow
	s.Explorer.Jump(s.Explorer.Root)
	p := filepath.Join(s.Explorer.Root, "one.txt")
	q := filepath.Join(s.Explorer.Root, "two.txt")
	for _, path := range []string{p, q} {
		if e := os.WriteFile(path, []byte("fixture"), 0600); e != nil {
			t.Fatal(e)
		}
	}
	s.Explorer.SelectPaths([]string{p, q})
	if s.Explorer.Tab().Current.Selected != q {
		t.Fatal("fixture selection missing")
	}
	f := ui.Frame{Scale: 1.5, Hits: []ui.Hit{{Action: "select:" + p, Rect: model.Rect{X: 5, Y: 10, W: 100, H: 30}}, {Action: "select:" + q, Rect: model.Rect{X: 5, Y: 40, W: 100, H: 30}}}}
	hit, ok := filesContextAnchor(s, f)
	if !ok || hit.Action != "select:"+q {
		t.Fatal(hit, ok)
	}
	s.Context(hit.Action, 50, 50)
	if len(s.Menu.Items) == 0 || len(s.Explorer.SelectedPaths()) != 2 {
		t.Fatal("menu lost multi selection")
	}
	f.Hits = f.Hits[:1]
	if _, ok = filesContextAnchor(s, f); ok {
		t.Fatal("hidden selection was targeted")
	}
	f.Hits = append(f.Hits, hit, ui.Hit{Action: "noop", Rect: hit.Rect})
	if _, ok = filesContextAnchor(s, f); ok {
		t.Fatal("occluded selection was targeted")
	}
	s.Focus = "file"
	if _, ok = filesContextAnchor(s, f); ok {
		t.Fatal("search editor intercepted")
	}
}
