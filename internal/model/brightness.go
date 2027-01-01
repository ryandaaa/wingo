package model

import "time"

// DisplayConfig output-technology values defined by Windows.
func IsInternalDisplayTechnology(t uint32) bool {
	return t == 0x80000000 || t == 6 || t == 11 || t == 13
}
func DDCPercent(low, now, high uint32) (int, bool) {
	if high <= low {
		return 0, false
	}
	now = max(low, min(high, now))
	return int(uint64(now-low) * 100 / uint64(high-low)), true
}
func DDCRaw(low, high uint32, percent int) (uint32, bool) {
	if high <= low {
		return 0, false
	}
	return low + uint32(uint64(high-low)*uint64(max(0, min(100, percent)))/100), true
}

// Confirm a successful hardware write using bounded delayed readback.
// Drivers can return the old brightness immediately after accepting a write.
// If we cannot observe any changed/near-target value, keep it unconfirmed.
func BrightnessReadback(before int, beforeOK bool, target int, read func() (int, bool), pause func(time.Duration)) (int, bool) {
	target = max(0, min(100, target))
	var last int
	valid := false
	for _, delay := range []time.Duration{0, 60 * time.Millisecond, 100 * time.Millisecond, 150 * time.Millisecond, 220 * time.Millisecond, 300 * time.Millisecond} {
		if delay > 0 {
			pause(delay)
		}
		v, ok := read()
		if !ok || v < 0 || v > 100 {
			continue
		}
		last, valid = v, true
		if v >= target-1 && v <= target+1 {
			return v, true
		}
	}
	if valid && (!beforeOK || last != before) {
		return last, true
	}
	return target, false
}
