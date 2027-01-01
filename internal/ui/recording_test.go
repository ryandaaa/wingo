package ui

import (
	"github.com/ryandaaa/wingo/internal/model"
	"image"
	"testing"
)

func TestRecordingControlsOpticalY(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	s := model.New(t.TempDir())
	s.Surface = model.SurfaceWindow
	s.Window = "Capture"
	s.Capture.Recording.Mode = false
	s.Capture.Overlay = true
	s.Capture.Mode = "Region"
	s.Capture.SetImage(image.NewRGBA(image.Rect(0, 0, 1366, 768)))
	s.Capture.Selection = image.Rect(400, 220, 1000, 500)
	for _, scale := range []float64{1, 1.25, 1.5} {
		f := e.Render(s, 1366, 768, scale)
		sameControlY(t, f, "capture:mode:Region", "capture:mode:Window", "capture:mode:Screen", "capture:timer", "capture:confirm", "capture:cancel")
		for _, h := range f.Hits {
			if h.Action == "capture:record-mode" || h.Action == "capture:record-system" || h.Action == "capture:record-mic" {
				t.Fatal("retired recording exposed")
			}
		}
		a, b := hitRect(t, f, "capture:confirm"), hitRect(t, f, "capture:cancel")
		if a.Right() > b.X+1 {
			t.Fatal("record and cancel overlap", scale, a, b)
		}
	}
	s.Capture.Overlay = false
	s.Capture.Recording.Active = true
	s.Capture.Image = nil
	for _, scale := range []float64{1, 1.25, 1.5} {
		f := e.Render(s, int(390*scale), int(100*scale), scale)
		sameControlY(t, f, "capture:record-pause", "capture:record-stop")
		a, b := hitRect(t, f, "capture:record-pause"), hitRect(t, f, "capture:record-stop")
		if a.Right() > b.X || b.Right()*scale > float64(f.Image.Bounds().Dx()) {
			t.Fatal(scale, a, b)
		}
	}
}
