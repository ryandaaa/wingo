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
