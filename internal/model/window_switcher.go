package model

// Snapshot selection remains stable across refreshes during the held gesture.
func SwitchWindowIndex(current, direction, total int) int {
	if total <= 0 {
		return -1
	}
	if current < 0 {
		if direction < 0 {
			return total - 1
		}
		return 0
	}
	return ((current+direction)%total + total) % total
}
