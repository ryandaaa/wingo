package ui

import (
	"bytes"
	"github.com/ryandaaa/wingo/internal/model"
	"testing"
)

func TestDesktopSizeDefaultPixelStableAndScaledHits(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	s := model.New(t.TempDir())
	s.Surface = model.SurfaceDesktop
	s.NativeMode = true
	a := e.Render(s, 1400, 900, 1)
	s.DesktopIconSize = "medium"
	b := e.Render(s, 1400, 900, 1)
	if !bytes.Equal(a.Image.Pix, b.Image.Pix) {
		t.Fatal("explicit medium changed default appearance")
	}
	for _, size := range []string{"small", "large"} {
		s.DesktopIconSize = size
		f := e.Render(s, 1400, 900, 1.5)
		for _, r := range s.DesktopRects(1400/1.5, 900/1.5) {
			if got := f.HitAt((r.Rect.X+r.Rect.W/2)*f.Scale, (r.Rect.Y+r.Rect.H/2)*f.Scale); got != "desktop-icon:"+r.ID {
				t.Fatal("scaled icon hit", size, r.ID, got)
			}
		}
		s.Context("desktop:icon-size-menu", 50, 50)
		f = e.Render(s, 1400, 900, 1.5)
		for _, v := range []string{"small", "medium", "large"} {
			hitRect(t, f, "menu:desktop:icon-size:"+v)
		}
		s.Menu = model.ContextMenu{}
	}
}
