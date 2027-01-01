package model

import "time"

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

// MinimizedSweep coalesces rapid window events into a short settling burst.
// It deliberately retries a skipped cooldown event instead of waiting for
// the next foreground change or the ten-second discovery poll.
type MinimizedSweep struct {
	Last, Until time.Time
}

func (s *MinimizedSweep) Trigger(now time.Time) {
	s.Until = now.Add(1450 * time.Millisecond)
}
func (s MinimizedSweep) Pending(now time.Time) bool {
	return now.Before(s.Until)
}
func (s *MinimizedSweep) Due(now time.Time, busy bool) bool {
	if busy || !s.Pending(now) || (!s.Last.IsZero() && now.Sub(s.Last) < 350*time.Millisecond) {
		return false
	}
	s.Last = now
	return true
}
func (s *MinimizedSweep) Stop() { s.Until = time.Time{} }
