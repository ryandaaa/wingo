package ui

import (
	"github.com/ryandaaa/wingo/internal/model"
	"testing"
)

func TestProgrammerLayoutAndDisabledKeys(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	s := model.New(t.TempDir())
	s.Window = "Calc"
	s.Surface = model.SurfaceWindow
	s.CalcKey("mode:programmer")
	s.CalcProg.Base = 2
	s.CalcProg.Input = "~0"
	for _, d := range []struct {
		w, h  int
		scale float64
	}{{954, 688, 1}, {720, 520, 1.25}, {720, 520, 1.5}} {
		f := e.Render(s, d.w, d.h, d.scale)
		req := map[string]bool{"calc:mode:programmer": false, "calc:prog:base:2": false, "calc:prog:base:16": false, "calc:prog:bits:64": false, "calc:prog:key:0": false, "calc:prog:key:1": false, "calc:prog:key:&": false, "calc:prog:key:eq": false, "calc:copy": false}
		for _, hit := range f.Hits {
			if hit.Action == "calc:prog:key:A" || hit.Action == "calc:prog:key:2" {
				t.Fatal("invalid binary digit clickable")
			}
			if _, ok := req[hit.Action]; !ok {
				continue
			}
			if hit.Rect.X < 0 || hit.Rect.Y < 0 || hit.Rect.Right() > float64(d.w)/d.scale+.02 || hit.Rect.Bottom() > float64(d.h)/d.scale+.02 {
				t.Fatalf("outside %v %v", d, hit)
			}
			req[hit.Action] = true
		}
		for a, ok := range req {
			if !ok {
				t.Fatalf("missing %q at %v", a, d)
			}
		}
	}
}
