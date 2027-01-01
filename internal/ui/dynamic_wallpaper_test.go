package ui

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/ryandaaa/wingo/internal/model"
)

func TestDynamicWallpaperLightPaletteAndStudioChoices(t *testing.T) {
	s := model.New(t.TempDir())
	s.Surface = model.SurfaceWindow
	s.Window = "Studio"
	base := Theme(s)
	s.WallpaperAccent = "#235172"
	s.SetAccent("auto")
	p := Theme(s)
	if p.Primary != "#235172" || p.Chrome == base.Chrome || p.Paper == base.Paper || p.Ink == base.Ink || p.Active == base.Active {
		t.Fatal("wallpaper seed did not recolor whole light palette", p)
	}
	c := parseHex(p.Chrome)
	if c.B <= c.G || c.B <= c.R {
		t.Fatal("light surface still green", p.Chrome)
	}
	s.Dark = true
	dark := Theme(s)
	if dark.Chrome != "#292a2d" || dark.Paper != "#202124" || dark.Pop == base.Pop {
		t.Fatal("dark surface not neutral", dark)
	}
	s.Dark = false
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	for _, scale := range []float64{1, 1.25, 1.5} {
		for _, width := range []int{640, 950, 1185} {
			f := e.Render(s, int(float64(width)*scale), int(720*scale), scale)
			for _, action := range []string{"accent:auto", "accent:#185243", "accent:#245d85", "accent:#4233a0", "accent:#853468", "accent:#a23f1a", "accent:#24272d"} {
				r := hitRect(t, f, action)
				if actual := f.HitAt((r.X+r.W/2)*scale, (r.Y+r.H/2)*scale); actual != action {
					t.Fatal("accent controls overlap", actual, action, width, scale)
				}
			}
			if width == 1185 && scale == 1 {
				if dir := os.Getenv("WINGO_DYNAMIC_PREVIEW_DIR"); dir != "" {
					file, e := os.Create(filepath.Join(dir, "studio-wallpaper-auto.png"))
					if e != nil {
						t.Fatal(e)
					}
					if e = png.Encode(file, f.Image); e != nil {
						t.Fatal(e)
					}
					file.Close()
				}
			}
		}
	}
	s.SetAccent("#853468")
	if Theme(s).Primary != "#853468" || s.AccentMode != "" {
		t.Fatal("manual preset failed")
	}
	s.SetAccent("auto")
	if Theme(s).Primary != "#235172" {
		t.Fatal("automatic seed lost")
	}
}
