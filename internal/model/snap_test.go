package model

import "testing"

func TestSnapBounds(t *testing.T) {
	for _, area := range []Bounds{{Left: 0, Top: 0, Right: 1921, Bottom: 1041}, {Left: -1366, Top: 122, Right: 0, Bottom: 850}} {
		for _, c := range SnapChoices {
			v, ok := SnapBounds(area, c.ID)
			if !ok || v.Left < area.Left || v.Top < area.Top || v.Right > area.Right || v.Bottom > area.Bottom || v.Right <= v.Left || v.Bottom <= v.Top {
				t.Fatal(c, v)
			}
		}
		l, _ := SnapBounds(area, "left")
		r, _ := SnapBounds(area, "right")
		if l.Right != r.Left || r.Right != area.Right {
			t.Fatal("gap", l, r)
		}
		l, _ = SnapBounds(area, "third-left")
		m, _ := SnapBounds(area, "third-center")
		r, _ = SnapBounds(area, "third-right")
		if l.Right != m.Left || m.Right != r.Left || r.Right != area.Right {
			t.Fatal(l, m, r)
		}
	}
	if _, ok := SnapBounds(Bounds{}, "left"); ok {
		t.Fatal("invalid area")
	}
	if _, ok := SnapBounds(Bounds{Right: 1000, Bottom: 900}, "fake"); ok {
		t.Fatal("invalid layout")
	}
}

func TestEdgeSnapOnSecondaryMonitor(t *testing.T) {
	area := Bounds{-1920, 0, 0, 1040}
	for _, q := range []struct {
		x, y int32
		want string
	}{{-1910, 10, "tl"}, {-1900, 520, "left"}, {-10, 1025, "br"}, {-960, 2, "full"}, {-960, 520, ""}, {100, 0, ""}} {
		if got := EdgeSnap(area, q.x, q.y, 25); got != q.want {
			t.Fatal(q, got)
		}
	}
}
