package model

import "testing"

func TestTileLayouts(t *testing.T) {
	area := Bounds{-1920, 0, 0, 1080}
	for _, mode := range []string{"Dwindle", "Master"} {
		for n := 1; n <= 9; n++ {
			var ws []TileWindow
			for i := 1; i <= n; i++ {
				ws = append(ws, TileWindow{ID: uint64(i), MinW: 120, MinH: 80})
			}
			a, skip := TileLayout(area, ws, TileConfig{mode, 8, 50})
			if len(a) != n || len(skip) != 0 {
				t.Fatalf("%s n=%d %v %v", mode, n, a, skip)
			}
			for i, p := range a {
				b := p.Bounds
				if !area.Covers(b, 0) || b.Width() < 120 || b.Height() < 80 {
					t.Fatal(b)
				}
				for _, other := range a[:i] {
					o := other.Bounds
					if b.Left < o.Right && b.Right > o.Left && b.Top < o.Bottom && b.Bottom > o.Top {
						t.Fatal("overlap", b, o)
					}
				}
			}
		}
	}
}
func TestTileMinimumAndRawFrame(t *testing.T) {
	a, skip := TileLayout(Bounds{0, 0, 1000, 600}, []TileWindow{{ID: 1, MinW: 600, MinH: 400}, {ID: 2, MinW: 600, MinH: 400}}, TileConfigDefault())
	if len(a) != 1 || len(skip) != 1 || skip[0] != 2 {
		t.Fatal(a, skip)
	}
	got := TileRawBounds(Bounds{100, 100, 500, 500}, Bounds{0, 0, 800, 600}, Bounds{8, 0, 792, 592})
	if got != (Bounds{92, 100, 508, 508}) {
		t.Fatal(got)
	}
}
