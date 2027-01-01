package model

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestWallpaperBoundedLocalReadAndPreferenceMerge(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "Photo.png")
	src := image.NewNRGBA(image.Rect(0, 0, 3000, 100))
	src.SetNRGBA(0, 0, color.NRGBA{200, 10, 20, 0})
	f, e := os.Create(path)
	if e != nil {
		t.Fatal(e)
	}
	if e = png.Encode(f, src); e != nil {
		t.Fatal(e)
	}
	if e = f.Close(); e != nil {
		t.Fatal(e)
	}
	im, e := LoadWallpaper(path)
	if e != nil {
		t.Fatal(e)
	}
	if im.Bounds().Dx() != 2560 || im.Bounds().Dy() != 85 {
		t.Fatalf("wrong dimensions %v", im.Bounds())
	}
	if _, _, _, a := im.At(0, 0).RGBA(); a != 65535 {
		t.Fatal("transparent wallpaper pixels")
	}
	before, _ := os.ReadFile(path)
	s := New(dir)
	s.WallpaperPath = path
	p := MergePreferences(Preferences{Accent: "#4233a0", Dark: true}, s.Preferences(), "wallpaper:set")
	if p.WallpaperPath != path || p.Accent != "#4233a0" || !p.Dark {
		t.Fatal("unrelated preferences changed")
	}
	s.WallpaperPath = ""
	p = MergePreferences(p, s.Preferences(), "wallpaper:set")
	if p.WallpaperPath != "" || !p.Dark {
		t.Fatal("reset corrupted unrelated preferences")
	}
	after, _ := os.ReadFile(path)
	if string(before) != string(after) {
		t.Fatal("source image mutated")
	}
	for _, bad := range []string{"relative.png", filepath.Join(dir, "no.txt"), filepath.Join(dir, "missing.png")} {
		if _, e := LoadWallpaper(bad); e == nil {
			t.Fatalf("accepted %q", bad)
		}
	}
	link := filepath.Join(dir, "link.png")
	if os.Symlink(path, link) == nil {
		if _, e := LoadWallpaper(link); e == nil {
			t.Fatal("accepted symlink")
		}
	}
}
