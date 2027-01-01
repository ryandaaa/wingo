package model

import (
	"fmt"
)

type TileWindow struct {
	ID         uint64
	Name       string
	MinW, MinH int32
	Floating   bool
	Action     string
}
type TilePlacement struct {
	ID     uint64
	Bounds Bounds
}
type TileConfig struct {
	Mode       string
	Gap, Ratio int32
}
type tileNode struct {
	axis    bool // true: horizontal cut
	ratio   int32
	id      uint64
	minimum [2]int32
	a, b    *tileNode
}

func (b Bounds) Width() int32       { return b.Right - b.Left }
func (b Bounds) Height() int32      { return b.Bottom - b.Top }
func TileConfigDefault() TileConfig { return TileConfig{"Dwindle", 8, 50} }
func (t TileConfig) Clean() TileConfig {
	if t.Mode != "Master" {
		t.Mode = "Dwindle"
	}
	t.Gap = max(0, min(64, t.Gap))
	t.Ratio = max(20, min(80, t.Ratio))
	return t
}
func tileWide(r Bounds) bool { return r.Width() >= r.Height() }
func tileSplit(r Bounds, x bool, length, gap int32) (Bounds, Bounds) {
	a, b := r, r
	if x {
		a.Right = r.Left + length
		b.Left = a.Right + gap
	} else {
		a.Bottom = r.Top + length
		b.Top = a.Bottom + gap
	}
	return a, b
}
func tileLength(r Bounds, x bool) int32 {
	if x {
		return r.Width()
	}
	return r.Height()
}
func tileLeaf(w TileWindow) *tileNode {
	return &tileNode{id: w.ID, minimum: [2]int32{max(1, w.MinW), max(1, w.MinH)}}
}
func tileBranch(a, b *tileNode, x bool, ratio, gap int32) *tileNode {
	n := &tileNode{a: a, b: b, axis: x, ratio: ratio}
	if x {
		n.minimum = [2]int32{a.minimum[0] + b.minimum[0] + gap, max(a.minimum[1], b.minimum[1])}
	} else {
		n.minimum = [2]int32{max(a.minimum[0], b.minimum[0]), a.minimum[1] + b.minimum[1] + gap}
	}
	return n
}

// Balanced subdivision of the remaining area avoids ever thinner slivers;
// orientation follows the longer side of the planned rectangle.
func tileDwindle(plan Bounds, ws []TileWindow, gap int32) *tileNode {
	if len(ws) == 1 {
		return tileLeaf(ws[0])
	}
	x := tileWide(plan)
	length := max(1, (tileLength(plan, x)-gap)/2)
	a, b := tileSplit(plan, x, length, gap)
	i := len(ws) / 2
	return tileBranch(tileDwindle(a, ws[:i], gap), tileDwindle(b, ws[i:], gap), x, 50, gap)
}
func tileStack(ws []TileWindow, x bool, gap int32) *tileNode {
	if len(ws) == 1 {
		return tileLeaf(ws[0])
	}
	return tileBranch(tileLeaf(ws[0]), tileStack(ws[1:], x, gap), x, max(1, 100/int32(len(ws))), gap)
}
func tileTree(plan Bounds, ws []TileWindow, c TileConfig) *tileNode {
	if len(ws) == 1 {
		return tileLeaf(ws[0])
	}
	x := tileWide(plan)
	length := max(1, (tileLength(plan, x)-c.Gap)*c.Ratio/100)
	_, rest := tileSplit(plan, x, length, c.Gap)
	var child *tileNode
	if c.Mode == "Master" {
		child = tileStack(ws[1:], !x, c.Gap)
	} else {
		child = tileDwindle(rest, ws[1:], c.Gap)
	}
	return tileBranch(tileLeaf(ws[0]), child, x, c.Ratio, c.Gap)
}
func tileSolve(n *tileNode, r Bounds, gap int32, out *[]TilePlacement) bool {
	if r.Width() < n.minimum[0] || r.Height() < n.minimum[1] {
		return false
	}
	if n.a == nil {
		*out = append(*out, TilePlacement{ID: n.id, Bounds: r})
		return true
	}
	total := tileLength(r, n.axis) - gap
	axis := 1
	if n.axis {
		axis = 0
	}
	lower, upper := n.a.minimum[axis], total-n.b.minimum[axis]
	if lower > upper {
		return false
	}
	length := max(lower, min(upper, total*n.ratio/100))
	a, b := tileSplit(r, n.axis, length, gap)
	return tileSolve(n.a, a, gap, out) && tileSolve(n.b, b, gap, out)
}

// Compute a deterministic feasible layout for the longest prefix of eligible
// windows. Unfit windows remain unchanged, never overlapped or shrunk below
// verified minimums. Floating entries are ignored.
func TileLayout(area Bounds, ws []TileWindow, c TileConfig) (placements []TilePlacement, skipped []uint64) {
	c = c.Clean()
	r := Bounds{area.Left + c.Gap, area.Top + c.Gap, area.Right - c.Gap, area.Bottom - c.Gap}
	var list []TileWindow
	seen := map[uint64]bool{}
	for _, w := range ws {
		if w.Floating || w.ID == 0 || seen[w.ID] {
			continue
		}
		seen[w.ID] = true
		if w.MinW > 20000 || w.MinH > 20000 || len(list) >= 16 {
			skipped = append(skipped, w.ID)
			continue
		}
		list = append(list, w)
	}
	if r.Width() <= 0 || r.Height() <= 0 {
		for _, w := range list {
			skipped = append(skipped, w.ID)
		}
		return nil, skipped
	}
	for n := len(list); n > 0; n-- {
		tree := tileTree(r, list[:n], c)
		var out []TilePlacement
		if tileSolve(tree, r, c.Gap, &out) {
			for _, w := range list[n:] {
				skipped = append(skipped, w.ID)
			}
			return out, skipped
		}
	}
	for _, w := range list {
		skipped = append(skipped, w.ID)
	}
	return nil, skipped
}

// DWM extended frame bounds exclude invisible resize borders. Add the actual
// asymmetric offsets to a requested visible tile, not a guessed DPI padding.
func TileRawBounds(visible, raw, extended Bounds) Bounds {
	if raw.Width() <= 0 || raw.Height() <= 0 || extended.Width() <= 0 || extended.Height() <= 0 {
		return visible
	}
	return Bounds{visible.Left + (raw.Left - extended.Left), visible.Top + (raw.Top - extended.Top), visible.Right + (raw.Right - extended.Right), visible.Bottom + (raw.Bottom - extended.Bottom)}
}
func BoundsNear(a, b Bounds, t int32) bool {
	abs := func(x int32) int32 {
		if x < 0 {
			return -x
		}
		return x
	}
	return abs(a.Left-b.Left) <= t && abs(a.Top-b.Top) <= t && abs(a.Right-b.Right) <= t && abs(a.Bottom-b.Bottom) <= t
}
func TileStatus(placed, skipped int) string {
	if skipped == 0 {
		return fmt.Sprintf("%d windows arranged", placed)
	}
	return fmt.Sprintf("%d arranged, %d left unchanged", placed, skipped)
}
