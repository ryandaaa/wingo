package ui

import (
	"bytes"
	"testing"

	"github.com/ryandaaa/wingo/internal/model"
)

func TestPressedButtonShrinksOnlyItsPaint(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	s := model.New(t.TempDir())
	s.Window = "Calc"
	s.Surface = model.SurfaceWindow
	for _, scale := range []float64{1, 1.25, 1.5} {
		width, height := int(900*scale), int(580*scale)
		for _, action := range []string{"calc:7", "calc:mode:scientific", "calc:history", "calc:copy"} {
			s.Motion = model.MotionVisual{Ready: true}
			a := e.Render(s, width, height, scale)
			r := hitRect(t, a, action)
			s.Motion.Press = model.MotionPair{Current: action, CurrentValue: 1}
			b := e.Render(s, width, height, scale)
			if hitRect(t, b, action) != r || b.HitAt((r.X+r.W/2)*scale, (r.Y+r.H/2)*scale) != action {
				t.Fatalf("%s: press moved hit target", action)
			}
			if bytes.Equal(a.Image.Pix, b.Image.Pix) {
				t.Fatalf("%s: missing paint feedback at %.2f", action, scale)
			}
			// No paint outside the pressed tile, including adjacent controls.
			for y := 0; y < height; y++ {
				for x := 0; x < width; x++ {
					if float64(x) >= r.X*scale-1 && float64(x) < r.Right()*scale+1 && float64(y) >= r.Y*scale-1 && float64(y) < r.Bottom()*scale+1 {
						continue
					}
					if a.Image.RGBAAt(x, y) != b.Image.RGBAAt(x, y) {
						t.Fatalf("%s: modified pixels beyond its bounds at %d,%d", action, x, y)
					}
				}
			}
			s.ReducedMotion = true
			c := e.Render(s, width, height, scale)
			s.Motion.Press = model.MotionPair{}
			d := e.Render(s, width, height, scale)
			if !bytes.Equal(c.Image.Pix, d.Image.Pix) {
				t.Fatalf("%s: pressed motion active when disabled", action)
			}
			s.ReducedMotion = false
		}
	}
}
