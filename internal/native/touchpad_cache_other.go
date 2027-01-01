//go:build !windows || !amd64

package native

import "errors"

func RunTouchpadCacheHelper(bool) error { return errors.New("touchpad recovery requires Windows x64") }
func CheckTouchpadGestureSettings() error {
	return errors.New("touchpad recovery requires Windows x64")
}
func RestoreTouchpadGestureSettings() error {
	return errors.New("touchpad recovery requires Windows x64")
}
func RunTouchpadPreflight(int) error { return errors.New("touchpad preflight requires Windows x64") }
