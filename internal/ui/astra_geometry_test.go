package ui

import (
	"github.com/ryandaaa/wingo/internal/model"
	"image"
	"math"
	"testing"
	"time"
)

func hitRect(t *testing.T, f Frame, action string) model.Rect {
	t.Helper()
	for _, h := range f.Hits {
		if h.Action == action {
			return h.Rect
		}
	}
	t.Fatalf("missing control %s", action)
	return model.Rect{}
}
func sameControlY(t *testing.T, f Frame, actions ...string) {
	t.Helper()
	var y float64
	for i, a := range actions {
		r := hitRect(t, f, a)
		cy := (r.Y + r.H*.5) * f.Scale
		if i == 0 {
			y = cy
		} else if math.Abs(cy-y) > 1.01 {
			t.Fatalf("%s center %.2f, want %.2f", a, cy, y)
		}
	}
}
func TestAstraUtilityControlYAndSelectionAtDPI(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	for _, scale := range []float64{1, 1.25, 1.5} {
		s := model.New(t.TempDir())
		s.Dark = true
		s.Surface = model.SurfaceWindow
		s.Window = "Capture"
		s.Capture.SetImage(image.NewRGBA(image.Rect(0, 0, 1366, 768)))
		s.Capture.Overlay = true
		s.Capture.Mode = "Region"
		s.Capture.Selection = image.Rect(353, 147, 1170, 561)
		f := e.Render(s, int(1366*scale), int(768*scale), scale)
		sameControlY(t, f, "capture:mode:Region", "capture:mode:Window", "capture:mode:Screen", "capture:timer", "capture:confirm", "capture:cancel")
		r := hitRect(t, f, "capture:handle:nw")
		if got := f.HitAt((r.X+r.W/2)*scale, (r.Y+r.H/2)*scale); got != "capture:handle:nw" {
			t.Fatalf("resize handle occluded: %s", got)
		}
		s.Window = "Clipboard"
		s.ClipHistory.Start()
		s.ClipHistory.Add("Example copied text", time.Now())
		s.ClipHistory.PasteTarget = true
		f = e.Render(s, int(412*scale), int(570*scale), scale)
		sameControlY(t, f, "clip:up", "clip:down", "clip:paste")
		sameControlY(t, f, "clip:pin:1", "clip:remove:1")
		s.Surface = model.SurfaceDock
		s.Window = ""
		s.Panel = "Tiling"
		s.TilingConfig = model.TileConfigDefault()
		f = e.Render(s, int(1366*scale), int(768*scale), scale)
		sameControlY(t, f, "tile:gap-minus", "tile:gap-plus", "tile:ratio-minus", "tile:ratio-plus")
		s.Panel = "Run"
		s.RunInput = "notepad.exe"
		f = e.Render(s, int(1366*scale), int(768*scale), scale)
		sameControlY(t, f, "run:admin", "run:execute")
	}
}
