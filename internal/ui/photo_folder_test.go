package ui

import (
	"github.com/ryandaaa/wingo/internal/model"
	"testing"
)

func TestPhotosOpenFolderReachableWithoutToolbarOverlap(t *testing.T) {
	s := model.New(t.TempDir())
	s.Surface = model.SurfaceWindow
	s.Window = "Photo"
	s.Photo.Gallery = true
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	for _, width := range []int{550, 620, 800, 1080} {
		f := e.Render(s, width, 600, 1)
		var folder, open, library, favorites model.Rect
		for _, h := range f.Hits {
			switch h.Action {
			case "photo:open-folder":
				folder = h.Rect
			case "photo:open":
				if h.Rect.Y < 80 {
					open = h.Rect
				}
			case "photo:all":
				library = h.Rect
			case "photo:favorites":
				favorites = h.Rect
			}
		}
		if folder.W <= 0 || open.W <= 0 || folder.Right() > open.X || favorites.Right() > folder.X || library.Right() > favorites.X {
			t.Fatalf("width %d: %+v %+v %+v %+v", width, folder, open, library, favorites)
		}
	}
}
