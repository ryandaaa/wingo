package model

// Bounds are physical desktop pixels. Negative coordinates are valid for
// secondary monitors. A borderless foreground covering a monitor suppresses
// only our optional dock, not the stock shell.
type Bounds struct{ Left, Top, Right, Bottom int32 }

func (r Bounds) Covers(o Bounds, tolerance int32) bool {
	return r.Right > r.Left && r.Bottom > r.Top && r.Left <= o.Left+tolerance && r.Top <= o.Top+tolerance && r.Right >= o.Right-tolerance && r.Bottom >= o.Bottom-tolerance
}
func FullscreenForeground(window, monitor Bounds, hasFrame bool) bool {
	return !hasFrame && window.Covers(monitor, 2)
}
