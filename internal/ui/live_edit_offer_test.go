package ui

import (
	"github.com/ryandaaa/wingo/internal/model"
	"os"
	"testing"
)

func TestReadOnlyEditOfferAndToolbarNoOverlap(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	root, err := model.SampleRoot()
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(root)
	// SampleRoot owns temporary fixture data; no real operation is performed.
	s := model.New(root)
	s.Window = "Files"
	s.Surface = model.SurfaceWindow
	s.NativeMode = true
	s.Explorer.ReadOnly = true
	s.Explorer.Jump(root)
	for _, d := range []struct {
		w, h int
		sc   float64
	}{{1366, 768, 1}, {1280, 800, 1.25}, {1035, 660, 1.5}} {
		f := e.Render(s, d.w, d.h, d.sc)
		var offer model.Rect
		for _, h := range f.Hits {
			if h.Action == "live-edit:enable" {
				offer = h.Rect
			}
		}
		if offer.W <= 0 {
			t.Fatal("offer missing", d)
		}
		for _, h := range f.Hits {
			if h.Action == "sort" || h.Action == "panel:View" || h.Action == "detail" {
				if offer.X < h.Rect.Right() && offer.Right() > h.Rect.X && offer.Y < h.Rect.Bottom() && offer.Bottom() > h.Rect.Y {
					t.Fatal("overlapping controls", d, h)
				}
			}
		}
	}
	s.Explorer.LiveEdit = true
	for _, h := range e.Render(s, 1366, 768, 1).Hits {
		if h.Action == "live-edit:enable" {
			t.Fatal("redundant editing offer")
		}
	}
}
