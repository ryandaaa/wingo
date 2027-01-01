//go:build windows

package native

import (
	"github.com/ryandaaa/wingo/internal/model"
	"github.com/ryandaaa/wingo/internal/ui"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Use only generated local paths; no real shell drop or external file access.
func TestFilesDropTargetScopeAndCopy(t *testing.T) {
	root := t.TempDir()
	dest := filepath.Join(root, "Design")
	if e := os.Mkdir(dest, 0700); e != nil {
		t.Fatal(e)
	}
	source := filepath.Join(t.TempDir(), "example.txt")
	if e := os.WriteFile(source, []byte("drop fixture"), 0600); e != nil {
		t.Fatal(e)
	}
	s := model.New(root)
	s.Surface = model.SurfaceWindow
	s.Window = "Files"
	s.Explorer.Jump(root)
	s.Explorer.Tab().View = model.Details
	renderer, e := ui.New()
	if e != nil {
		t.Fatal(e)
	}
	defer renderer.Close()
	frame := renderer.Render(s, 1000, 640, 1)
	h := &host{state: s, frame: frame}
	var found bool
	for _, hit := range frame.Hits {
		if hit.Action == "go:"+dest {
			found = true
			got := h.filesDropAt(hit.Rect.X+hit.Rect.W/2, hit.Rect.Y+hit.Rect.H/2)
			if got != dest {
				t.Fatal("wrong destination", got, dest)
			}
		}
		if hit.Action == "newfolder" && h.filesDropAt(hit.Rect.X+hit.Rect.W/2, hit.Rect.Y+hit.Rect.H/2) != "" {
			t.Fatal("toolbar accepted drop")
		}
	}
	if !found {
		t.Fatal("folder not rendered")
	}
	s.Explorer.ReadOnly = true
	if h.filesDropAt(700, 450) != "" {
		t.Fatal("read-only accepted a drop")
	}
	s.Explorer.ReadOnly = false
	if !h.beginImportAt([]string{source}, dest, true) {
		t.Fatal(s.Status)
	}
	select {
	case r := <-h.importResult:
		if r.err != nil {
			t.Fatal(r.err)
		}
		if r.folder != dest {
			t.Fatal(r)
		}
		b, e := os.ReadFile(filepath.Join(dest, filepath.Base(source)))
		if e != nil || string(b) != "drop fixture" {
			t.Fatal("actual copy failed", string(b), e)
		}
		b, e = os.ReadFile(source)
		if e != nil || string(b) != "drop fixture" {
			t.Fatal("source modified", e)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("copy worker timed out")
	}
}
