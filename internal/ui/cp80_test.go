package ui

import (
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
	"image/png"
	"os"
	"testing"
)

func TestStartTallAlphabetScrollbarGeometry(t *testing.T) {
	s := model.New(t.TempDir())
	s.Surface = model.SurfaceDock
	s.Dark = true
	s.Act("panel:All apps")
	s.Apps = nil
	for i := 0; i < 100; i++ {
		s.Apps = append(s.Apps, model.App{Name: fmt.Sprintf("%c App %02d", 'A'+rune(i/4), i), Icon: "shapes", Color: "#d7c6ff"})
	}
	s.PanelScroll = 40
	s.PanelScrollIndicator = true
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	f := e.Render(s, 1366, 768, 1)
	if hitCount(f, "panel-scroll:track") != 1 || hitCount(f, "panel-scroll:thumb") != 1 {
		t.Fatal("missing scrollbar")
	}
	var track, thumb model.Rect
	for _, hit := range f.Hits {
		if hit.Action == "panel-scroll:track" {
			track = hit.Rect
		}
		if hit.Action == "panel-scroll:thumb" {
			thumb = hit.Rect
		}
	}
	if track.H < 390 || thumb.H >= track.H || thumb.Y <= track.Y || thumb.Bottom() > track.Bottom() {
		t.Fatal(track, thumb)
	}
	if f.HitAt(thumb.X+4, thumb.Y+2) != "panel-scroll:thumb" {
		t.Fatal("thumb not interactive")
	}
	if dir := os.Getenv("WINGO_CP80_SCREENSHOTS"); dir != "" {
		v, _ := os.Create(dir + "/all-apps.png")
		png.Encode(v, f.Image)
		v.Close()
	}
	s.Act("panel:Start")
	f = e.Render(s, 1366, 768, 1)
	if dir := os.Getenv("WINGO_CP80_SCREENSHOTS"); dir != "" {
		v, _ := os.Create(dir + "/start.png")
		png.Encode(v, f.Image)
		v.Close()
	}
}
func TestStatusToastTopRightAndDismissTarget(t *testing.T) {
	s := model.New(t.TempDir())
	s.Surface = model.SurfaceDock
	s.Status = "Screenshot copied"
	s.ToastTimed = true
	s.ToastFraction = .6
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	f := e.Render(s, 1366, 768, 1)
	for _, hit := range f.Hits {
		if hit.Action == "toast:dismiss" {
			if hit.Rect.Y != 18 || hit.Rect.Right() != 1348 {
				t.Fatal(hit.Rect)
			}
			if dir := os.Getenv("WINGO_CP80_SCREENSHOTS"); dir != "" {
				v, _ := os.Create(dir + "/toast.png")
				png.Encode(v, f.Image)
				v.Close()
			}
			return
		}
	}
	t.Fatal("toast not drawn")
}
