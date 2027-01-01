package model

// Thumbnail placement is integer physical pixels and never crops the source.
// Large or malformed source dimensions are rejected before Win32 conversion.
func FitLiveThumbnail(area Bounds, sourceW, sourceH int32) (Bounds, bool) {
	w, h := int64(area.Right)-int64(area.Left), int64(area.Bottom)-int64(area.Top)
	if w < 1 || h < 1 || w > 16384 || h > 16384 || sourceW < 1 || sourceH < 1 || sourceW > 65536 || sourceH > 65536 {
		return Bounds{}, false
	}
	sw, sh := int64(sourceW), int64(sourceH)
	dw, dh := w, h
	if w*sh > h*sw {
		dw = max(1, h*sw/sh)
	} else {
		dh = max(1, w*sh/sw)
	}
	l, t := int64(area.Left)+(w-dw)/2, int64(area.Top)+(h-dh)/2
	return Bounds{int32(l), int32(t), int32(l + dw), int32(t + dh)}, true
}
