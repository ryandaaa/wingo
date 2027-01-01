package model

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestPhotoDecodeAndFit(t *testing.T) {
	r := t.TempDir()
	for _, n := range []string{"a.png", "b.png"} {
		f, _ := os.Create(filepath.Join(r, n))
		png.Encode(f, image.NewRGBA(image.Rect(0, 0, 640, 480)))
		f.Close()
	}
	p := Photo{}
	p.Apply(LoadPhoto(filepath.Join(r, "a.png")))
	if p.Error != "" || p.Image == nil || len(p.Album) != 2 || p.Neighbor(1) != filepath.Join(r, "b.png") {
		t.Fatal(p)
	}
	if z := p.EffectiveZoom(320, 240, 1); z != .5 {
		t.Fatal(z)
	}
	p.ZoomAt(320, 240, 1, 0, 0, 2)
	if p.Zoom != 1 {
		t.Fatal(p.Zoom)
	}
	p.Rotate(1)
	w, h := p.Dimensions()
	if w != 480 || h != 640 || p.Zoom != 0 {
		t.Fatal(w, h, p.Zoom)
	}
}

func TestPhotoFavoritesAndPalette(t *testing.T) {
	im := image.NewRGBA(image.Rect(0, 0, 8, 8))
	p := Photo{Path: "sample.png", Image: im}
	p.ToggleFavorite()
	if !p.IsFavorite("SAMPLE.PNG") {
		t.Fatal("favorite missing")
	}
	p.ToggleFavorite()
	if p.IsFavorite("sample.png") {
		t.Fatal("favorite retained")
	}
	if c := PhotoColors(im); len(c) != 5 {
		t.Fatal(c)
	}
}

func TestWindowsCodecPhotoTypesAndWallpaperBoundary(t *testing.T) {
	for _, ext := range []string{".tif", ".tiff", ".ico", ".heic", ".heif", ".avif"} {
		path := filepath.Join(t.TempDir(), "photo"+ext)
		if !IsPhoto(path) || !IsWindowsCodecPhoto(path) {
			t.Fatalf("unsupported photo type %s", ext)
		}
		if CleanWallpaperPath(path) != "" {
			t.Fatalf("optional codec incorrectly enabled for wallpaper: %s", ext)
		}
	}
	if IsWindowsCodecPhoto("photo.jpg") || IsWindowsCodecPhoto("photo.svg") {
		t.Fatal("unexpected fallback type")
	}
}
