package ui

import (
	"bytes"
	"github.com/ryandaaa/wingo/internal/assets"
	"github.com/ryandaaa/wingo/internal/model"
	"image/png"
	"testing"
)

func TestGalleryStartsAtContentTop(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	for _, scale := range []float64{1, 1.25, 1.5} {
		s := model.New(t.TempDir())
		s.Surface = model.SurfaceWindow
		s.Window = "Photo"
		s.Photo.Gallery = true
		s.Photo.Album = []string{"a.png", "b.png"}
		f := e.Render(s, int(940*scale), int(600*scale), scale)
		a := hitRect(t, f, "photo:view:a.png")
		if a.Y != 87 || a.X != 30 {
			t.Fatalf("unnecessary gallery header gap at %v: %v", scale, a)
		}
	}
}
func TestStudioAppearanceUsesRemainingWidth(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	for _, scale := range []float64{1, 1.25, 1.5} {
		for _, w := range []float64{690, 1184} {
			s := model.New(t.TempDir())
			s.Surface = model.SurfaceWindow
			s.Window = "Studio"
			f := e.Render(s, int(w*scale), int(640*scale), scale)
			a := hitRect(t, f, "theme")
			if w-a.Right() > 40 || w-a.Right() < 20 {
				t.Fatalf("toggle wastes body width: w=%v scale=%v rect=%v", w, scale, a)
			}
		}
	}
}

func TestHamburgerIconIsBundled(t *testing.T) {
	raw, err := assets.FS.ReadFile("icons/menu.png")
	if err != nil {
		t.Fatal(err)
	}
	im, err := png.Decode(bytes.NewReader(raw))
	if err != nil || im.Bounds().Dx() != 96 || im.Bounds().Dy() != 96 {
		t.Fatal(err)
	}
	for _, y := range []int{24, 48, 72} {
		_, _, _, a := im.At(48, y).RGBA()
		if a < 60000 {
			t.Fatalf("hamburger line missing at %d", y)
		}
	}
}
