package model

type SnapChoice struct {
	ID, Label  string
	X, Y, W, H float64
}

var SnapChoices = []SnapChoice{
	{"left", "Left half", 0, 0, .5, 1}, {"right", "Right half", .5, 0, .5, 1},
	{"tl", "Upper left", 0, 0, .5, .5}, {"tr", "Upper right", .5, 0, .5, .5},
	{"bl", "Lower left", 0, .5, .5, .5}, {"br", "Lower right", .5, .5, .5, .5},
	{"third-left", "Left third", 0, 0, 1.0 / 3, 1}, {"third-center", "Middle third", 1.0 / 3, 0, 1.0 / 3, 1}, {"third-right", "Right third", 2.0 / 3, 0, 1.0 / 3, 1},
	{"wide-left", "Wide left", 0, 0, 2.0 / 3, 1}, {"wide-right", "Wide right", 1.0 / 3, 0, 2.0 / 3, 1}, {"full", "Full window", 0, 0, 1, 1},
}

func SnapBounds(area Bounds, id string) (Bounds, bool) {
	w, h := area.Right-area.Left, area.Bottom-area.Top
	if w < 300 || h < 200 {
		return Bounds{}, false
	}
	for _, c := range SnapChoices {
		if c.ID == id {
			l := area.Left + int32(float64(w)*c.X)
			r := area.Left + int32(float64(w)*(c.X+c.W))
			t := area.Top + int32(float64(h)*c.Y)
			b := area.Top + int32(float64(h)*(c.Y+c.H))
			return Bounds{Left: l, Top: t, Right: r, Bottom: b}, true
		}
	}
	return Bounds{}, false
}

// EdgeSnap resolves the mouse drop on the selected work area. It does not
// consult or mutate any other monitor's placement.
func EdgeSnap(area Bounds, x, y, threshold int32) string {
	if area.Width() < 300 || area.Height() < 200 || x < area.Left-threshold || x > area.Right+threshold || y < area.Top-threshold || y > area.Bottom+threshold {
		return ""
	}
	t := max(8, min(threshold, min(area.Width(), area.Height())/4))
	left, right := x <= area.Left+t, x >= area.Right-t
	top, bottom := y <= area.Top+t, y >= area.Bottom-t
	if left {
		if top {
			return "tl"
		}
		if bottom {
			return "bl"
		}
		return "left"
	}
	if right {
		if top {
			return "tr"
		}
		if bottom {
			return "br"
		}
		return "right"
	}
	if top {
		return "full"
	}
	return ""
}
