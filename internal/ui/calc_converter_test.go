package ui

import (
	"github.com/ryandaaa/wingo/internal/model"
	"testing"
)

func TestConverterControlsFitAndRemainReachable(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	s := model.New(t.TempDir())
	s.Surface = model.SurfaceWindow
	s.Window = "Calc"
	s.CalcKey("mode:converter")
	s.CalcUnits.Input = "100"
	for _, d := range []struct {
		w, h  int
		scale float64
	}{{954, 688, 1}, {640, 500, 1}, {900, 620, 1.25}, {720, 520, 1.5}} {
		f := e.Render(s, d.w, d.h, d.scale)
		required := map[string]bool{"calc:mode:standard": false, "calc:mode:scientific": false, "calc:mode:converter": false, "calc:unit:menu:category": false, "calc:unit:menu:from": false, "calc:unit:menu:to": false, "calc:unit:swap": false, "focus:calc-unit": false, "calc:copy": false, "calc:unit:key:0": false}
		for _, hit := range f.Hits {
			if _, ok := required[hit.Action]; !ok {
				continue
			}
			if hit.Rect.X < 0 || hit.Rect.Y < 0 || hit.Rect.Right() > float64(d.w)/d.scale+.02 || hit.Rect.Bottom() > float64(d.h)/d.scale+.02 || hit.Rect.W <= 0 || hit.Rect.H <= 0 {
				t.Fatalf("outside %v: %v", d, hit)
			}
			required[hit.Action] = true
		}
		for name, ok := range required {
			if !ok {
				t.Fatalf("missing %q at %v", name, d)
			}
		}
	}
}
