package ui

import (
	"github.com/ryandaaa/wingo/internal/model"
	"os"
	"testing"
)

func TestIndependentDockAlphaAndTargets(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	for _, scale := range []float64{1, 1.25, 1.5} {
		s := model.New(t.TempDir())
		s.Surface = model.SurfaceDock
		w, h := int(1366*scale), int(728*scale)
		f := e.Render(s, w, h, scale)
		if f.Image.RGBAAt(w/2, 20).A != 0 {
			t.Fatal("dock covers desktop")
		}
		if len(f.Hits) != 0 {
			t.Fatal("normal Overlay retains hidden dock targets", f.Hits)
		}
		for i := 3; i < len(f.Image.Pix); i += 4 {
			if f.Image.Pix[i] != 0 {
				t.Fatal("normal Overlay painted idle pixels", i, scale)
			}
		}
		s.Panel = "Start"
		f = e.Render(s, w, h, scale)
		if f.Image.RGBAAt(w/2, int((float64(h)/scale-250)*scale)).A == 0 {
			t.Fatal("start panel not rendered")
		}
		if f.Image.RGBAAt(20, 20).A != 0 {
			t.Fatal("panel covers rest of desktop")
		}
	}
}
func TestIndependentFilesNoDock(t *testing.T) {
	root, err := model.SampleRoot()
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(root)
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	s := model.New(root)
	s.Surface = model.SurfaceWindow
	s.Window = "Files"
	s.Explorer.Jump(root)
	f := e.Render(s, 1000, 650, 1)
	if f.Image.RGBAAt(0, 0).A != 255 {
		t.Fatal("native window background transparent")
	}
	for _, h := range f.Hits {
		if h.Action == "panel:Start" || h.Action == "close" {
			t.Fatal("simulated dock or duplicate close")
		}
	}
}
