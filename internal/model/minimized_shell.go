package model

// The Windows MINIMIZEDMETRICS arrange flags include ARW_HIDE (0x8).
// Preserve all other session preferences, and restore only this bit.
const MinimizedHideFlag int32 = 0x8

func MinimizedArrange(arrange int32, hide bool) int32 {
	if hide {
		return arrange | MinimizedHideFlag
	}
	return arrange &^ MinimizedHideFlag
}

// Only existing on-screen caption-sized iconic windows are eligible for
// the fallback. Normal windows must never be repositioned.
func MinimizedCaptionStub(iconic bool, r, monitor Bounds) bool {
	w, h := r.Right-r.Left, r.Bottom-r.Top
	return iconic && w > 0 && h > 0 && w <= 640 && h <= 128 &&
		r.Left < monitor.Right && r.Right > monitor.Left && r.Top < monitor.Bottom && r.Bottom > monitor.Top
}
