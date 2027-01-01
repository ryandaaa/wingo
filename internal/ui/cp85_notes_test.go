package ui

import (
	"github.com/ryandaaa/wingo/internal/model"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"testing"
)

func TestNoteImageStripDoesNotOverlapEditor(t *testing.T) {
	for _, w := range []float64{480, 760, 900, 1150} {
		l := NoteWorkspaceLayout(w, 520)
		b, s := NoteImageStrip(l.Body)
		if s.H <= 0 || b.Bottom() >= s.Y || s.Bottom() > l.Footer.Y || b.W != s.W || b.X != s.X {
			t.Fatal(w, b, s)
		}
	}
}

func TestNoteImageRender(t *testing.T) {
	s := model.New(t.TempDir())
	s.Surface = model.SurfaceWindow
	s.Window = "Notes"
	s.Dark = true
	s.NoteSpace = NotesFixture(s.Now)
	im := image.NewRGBA(image.Rect(0, 0, 640, 360))
	draw.Draw(im, im.Bounds(), image.NewUniform(color.RGBA{120, 163, 167, 255}), image.Point{}, draw.Src)
	draw.Draw(im, image.Rect(90, 60, 560, 300), image.NewUniform(color.RGBA{48, 73, 79, 255}), image.Point{}, draw.Src)
	if err := s.NoteSpace.AddImage(im); err != nil {
		t.Fatal(err)
	}
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	f := e.Render(s, 1184, 713, 1)
	var clicked bool
	for _, hit := range f.Hits {
		if hit.Action == "notes:image-open" {
			clicked = true
		}
	}
	if !clicked {
		t.Fatal("attachment missing")
	}
	if path := os.Getenv("NOTES_RENDER_PATH"); path != "" {
		out, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		if err = png.Encode(out, f.Image); err != nil {
			t.Fatal(err)
		}
		out.Close()
	}
	s.NoteSpace.ImageExpanded = true
	f = e.Render(s, 1184, 713, 1)
	for _, hit := range f.Hits {
		if hit.Action == "notes:image-close" {
			return
		}
	}
	t.Fatal("missing close image action")
}
