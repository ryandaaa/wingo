package ui

import (
	"github.com/ryandaaa/wingo/internal/model"
	"image"
	"image/color"
	"image/draw"
	"path/filepath"
	"testing"
)

func TestWallpaperPageAndDesktopCache(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	s := model.New(t.TempDir())
	s.Surface = model.SurfaceWindow
	s.Window = "Studio"
	s.Act("studio:wallpaper")
	path := filepath.Join(t.TempDir(), "Wallpaper.png")
	for _, dims := range []struct {
		w, h  int
		scale float64
	}{{1366, 768, 1}, {1280, 800, 1.25}, {1035, 660, 1.5}, {1280, 800, 1.5}} {
		s.WallpaperPath = path
		f := e.Render(s, dims.w, dims.h, dims.scale)
		var choose, restore model.Rect
		for _, h := range f.Hits {
			if h.Action == "wallpaper:choose" {
				choose = h.Rect
			}
			if h.Action == "wallpaper:reset" {
				restore = h.Rect
			}
		}
		if choose.W <= 0 || restore.W <= 0 || choose.Y != restore.Y || choose.Right() > restore.X || restore.Right() > float64(dims.w)/dims.scale || choose.Bottom() > float64(dims.h)/dims.scale {
			t.Fatalf("wallpaper actions clipped or misaligned at %v: %+v %+v", dims, choose, restore)
		}
	}
	s.Surface = model.SurfaceDesktop
	s.Window = ""
	s.Dark = false
	base := e.Render(s, 640, 480, 1).Image.RGBAAt(500, 200)
	for _, want := range []color.RGBA{{9, 13, 45, 255}, {58, 99, 200, 255}} {
		im := image.NewRGBA(image.Rect(0, 0, 64, 64))
		draw.Draw(im, im.Bounds(), image.NewUniform(want), image.Point{}, draw.Src)
		s.WallpaperImage = im
		s.WallpaperLoadedPath = path
		if got := e.Render(s, 640, 480, 1).Image.RGBAAt(500, 200); got != want {
			t.Fatalf("stale wallpaper cache: %v != %v", got, want)
		}
	}
	s.WallpaperPath = ""
	if got := e.Render(s, 640, 480, 1).Image.RGBAAt(500, 200); got != base {
		t.Fatalf("Bloom not restored %v != %v", got, base)
	}
}
