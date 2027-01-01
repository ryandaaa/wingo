package model

// Release activates only the control that received a genuine preceding press.
// A blank click may dismiss a popup, but dragging off one control and onto an
// unrelated control (including device/power actions) must not activate it.
func ClickReleaseMatches(armed bool, pressed, released string) bool {
	return armed && pressed == released
}
