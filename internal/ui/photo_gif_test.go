package ui

import (
	"bytes"
	"github.com/ryandaaa/wingo/internal/model"
	"image"
	"image/color"
	"image/gif"
	"testing"
)

func TestPhotoGIFControlOnlyForAnimatedAndNoRedundantSingleImageActions(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	pal := color.Palette{color.Black, color.White}
	f0, f1 := image.NewPaletted(image.Rect(0, 0, 16, 16), pal), image.NewPaletted(image.Rect(0, 0, 16, 16), pal)
	var b bytes.Buffer
	if err = gif.EncodeAll(&b, &gif.GIF{Image: []*image.Paletted{f0, f1}, Delay: []int{10, 10}, Config: image.Config{Width: 16, Height: 16, ColorModel: pal}}); err != nil {
		t.Fatal(err)
	}
	anim, err := model.DecodeBoundedGIF(b.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	s := model.New(t.TempDir())
	s.Surface = model.SurfaceWindow
	s.Window = "Photo"
	s.Photo.Path = "image.gif"
	s.Photo.Album = []string{"image.gif"}
	s.Photo.GIF = anim
	s.Photo.Image = anim.Image()
	s.Photo.GIFPlaying = true
	for _, d := range []struct {
		w, h int
		sc   float64
	}{{1160, 720, 1}, {1280, 800, 1.25}, {1280, 800, 1.5}} {
		f := e.Render(s, d.w, d.h, d.sc)
		found := false
		for _, h := range f.Hits {
			if h.Action == "photo:gif" {
				found = true
				if f.HitAt((h.Rect.X+h.Rect.W/2)*d.sc, (h.Rect.Y+h.Rect.H/2)*d.sc) != "photo:gif" {
					t.Fatal("animation control obscured")
				}
			}
			if h.Action == "photo:prev" || h.Action == "photo:next" || h.Action == "photo:slideshow" {
				t.Fatal("single image shows unusable navigation")
			}
		}
		if !found {
			t.Fatal("GIF animation control missing")
		}
	}
	s.Photo.GIF = nil
	for _, h := range e.Render(s, 1160, 720, 1).Hits {
		if h.Action == "photo:gif" {
			t.Fatal("static photo exposes animation")
		}
	}
}
