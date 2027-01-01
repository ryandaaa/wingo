package model

// MaximizedTopBarCorrection returns a new raw rectangle only for a window
// whose visible frame still occupies the top strip of the actual monitor.
// The caller must independently verify the maximized state and owned work
// area. Do not interpret invisible resize borders as an overlap.
func MaximizedTopBarCorrection(monitor, work, raw, visible Bounds, barPixels int32) (Bounds, bool) {
	if barPixels <= 0 || work.Top < monitor.Top+barPixels || work.Height() < 128 ||
		visible.Top >= monitor.Top+barPixels || visible.Top < monitor.Top-16 ||
		visible.Left < monitor.Left-16 || visible.Left > work.Left+16 ||
		visible.Right < work.Right-16 || visible.Right > monitor.Right+16 ||
		visible.Bottom < work.Bottom-max(64, barPixels*2) || visible.Bottom > monitor.Bottom+16 ||
		raw.Width() <= 0 || raw.Height() <= 0 {
		return Bounds{}, false
	}
	// Keep horizontal geometry and fit the actual work-area bottom, including native resize borders.
	target := visible
	target.Top = work.Top
	target.Bottom = work.Bottom
	if target.Height() < 128 {
		return Bounds{}, false
	}
	return TileRawBounds(target, raw, visible), true
}
