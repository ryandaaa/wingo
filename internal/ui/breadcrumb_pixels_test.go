package ui

import (
	"github.com/ryandaaa/wingo/internal/model"
	"math"
	"path/filepath"
	"testing"
)

func TestBreadcrumbCapitalBaselinesAtDPI(t *testing.T) {
	root := t.TempDir()
	s := model.New(root)
	s.Window = "Files"
	s.Explorer.Jump(filepath.Join(root, "Documents", "WinGo", "Empty project"))
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	for _, scale := range []float64{1, 1.25, 1.5} {
		f := e.Render(s, int(1366*scale), int(768*scale), scale)
		var addr model.Rect
		for _, h := range f.Hits {
			if h.Action == "focus:address" {
				addr = h.Rect
				break
			}
		}
		if addr.W < 100 {
			t.Fatal("breadcrumb missing", scale)
		}
		c := &canvas{e: e, scale: scale}
		x := addr.X + 60
		var bottoms []int
		for _, title := range []string{"Documents", "WinGo", "Empty project"} {
			// Compare identical font-size capital baselines in the real screenshot,
			// avoiding lower descenders by restricting each box to its first letter.
			xmax := x + c.measure(string([]rune(title)[0]), 13, 400) - .5
			lo, hi := int(math.Ceil(x*scale)), int(math.Floor(xmax*scale))
			bottom := -1
			for y := int((addr.Y + 8) * scale); y < int((addr.Y+30)*scale); y++ {
				for px := lo; px <= hi; px++ {
					p := f.Image.RGBAAt(px, y)
					if p.R < 125 && p.G < 155 && p.B < 155 {
						bottom = max(bottom, y)
					}
				}
			}
			if bottom < 0 {
				t.Fatal("missing breadcrumb glyph", title, scale)
			}
			bottoms = append(bottoms, bottom)
			x += c.measure(title, 13, 400) + 20
		}
		if max(bottoms[0], bottoms[1], bottoms[2])-min(bottoms[0], bottoms[1], bottoms[2]) > 1 {
			t.Fatalf("capital baselines differ at %.2f: %v", scale, bottoms)
		}
	}
}
