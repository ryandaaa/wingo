package ui

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/ryandaaa/wingo/internal/model"
)

func TestBatchRenamePreviewLayout(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"IMG-0291.jpg", "IMG-0292.jpg", "IMG-0293.png", "IMG-0294.png"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte("fixture"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	s := model.New(root)
	s.Surface = model.SurfaceWindow
	s.Window = "Files"
	s.NativeMode = true
	s.Explorer.ReadOnly = true
	s.Explorer.LiveEdit = true
	s.Explorer.Jump(root)
	s.Explorer.SelectPaths([]string{filepath.Join(root, "IMG-0291.jpg"), filepath.Join(root, "IMG-0292.jpg"), filepath.Join(root, "IMG-0293.png"), filepath.Join(root, "IMG-0294.png")})
	if !s.BeginBatchRename() {
		t.Fatal("preview unavailable")
	}
	s.BatchRename.Prefix = "Holiday"
	s.SetFocus("batch-rename")
	s.ReducedMotion = true
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	for _, dims := range []struct {
		w, h  int
		scale float64
		apply bool
	}{{1180, 760, 1, true}, {950, 600, 1.25, true}, {480, 320, 1.5, false}} {
		f := e.Render(s, dims.w, dims.h, dims.scale)
		found := false
		for _, h := range f.Hits {
			if h.Action == "batch-rename:apply" {
				found = true
				if f.HitAt((h.Rect.X+h.Rect.W/2)*dims.scale, (h.Rect.Y+h.Rect.H/2)*dims.scale) != h.Action {
					t.Fatal("apply obstructed")
				}
			}
		}
		if found != dims.apply {
			t.Fatal("apply availability", dims, found)
		}
		if path := os.Getenv("WINGO_BATCH_PREVIEW"); path != "" && dims.w == 1180 {
			out, err := os.Create(path)
			if err != nil {
				t.Fatal(err)
			}
			if err = png.Encode(out, f.Image); err != nil {
				t.Fatal(err)
			}
			out.Close()
		}
	}
}
