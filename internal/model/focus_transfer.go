package model

// Decide only whether a bounded, explicitly requested focus retry can occur.
// A different foreground window or later user input cancels the old gesture.
func FocusRetryAllowed(foreground, target, owner, origin, prior uint64, inputChanged bool) bool {
	if target == 0 || inputChanged || foreground == target {
		return false
	}
	return foreground == 0 || foreground == owner || foreground == origin || foreground == prior
}
