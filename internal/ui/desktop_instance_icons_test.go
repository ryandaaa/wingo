package ui

import (
	"github.com/ryandaaa/wingo/internal/model"
	"image"
	"image/color"
	"path/filepath"
	"testing"
)

func TestDesktopShortcutUsesOwnNativeIcon(t *testing.T) {
	root := t.TempDir()
	s := model.New(root)
	s.Surface = model.SurfaceDesktop
	s.NativeMode = true
	path := filepath.Join(root, "Viewer.lnk")
	s.SetDesktopFiles([]string{root}, []model.Entry{{Name: "Viewer.lnk", Path: path, InfoKnown: true}}, false)
	id := model.DesktopFileID(path)
	im := image.NewRGBA(image.Rect(0, 0, 32, 32))
	c := color.RGBA{240, 3, 200, 255}
	for y := 0; y < 32; y++ {
		for x := 0; x < 32; x++ {
			im.SetRGBA(x, y, c)
		}
	}
	s.NativeIcons = map[string]image.Image{id: im}
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	f := e.Render(s, 1366, 768, 1.25)
	for _, v := range s.DesktopRects(1366/1.25, 768/1.25) {
		if v.ID == id {
			x, y := int((v.Rect.X+v.Rect.W/2)*1.25), int((v.Rect.Y+22)*1.25)
			if got := f.Image.RGBAAt(x, y); got != c {
				t.Fatal("native shortcut image not used", got)
			}
			return
		}
	}
	t.Fatal("shortcut missing")
}
