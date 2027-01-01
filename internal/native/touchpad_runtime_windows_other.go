//go:build windows && !amd64

package native

import (
	"errors"
	"github.com/ryandaaa/wingo/internal/model"
)

const touchpadRuntimeTimer = 0x74a1

type dockTouchpadRuntime struct{}
type temporaryTouchpadLease struct{}

func runTouchpadPhysicalPreflight() (bool, error) {
	return false, errors.New("Gesture takeover requires Windows x64")
}
func beginTemporaryTouchpadLease(bool) (*temporaryTouchpadLease, error) {
	return nil, errors.New("Gesture takeover requires Windows x64")
}
func (l *temporaryTouchpadLease) restoreRegistry() error { return nil }
func (l *temporaryTouchpadLease) restore() (model.TouchpadRestoreOutcome, error) {
	return model.TouchpadRestoreOutcome{}, nil
}
func (l *temporaryTouchpadLease) healthy() bool { return false }
func recoverPendingTouchpad(bool) error         { return errors.New("Gesture recovery requires Windows x64") }
func (h *host) startDockTouchpad() error {
	if h.state.OverlayTouchpadReady != "" {
		return errors.New("Gesture takeover requires Windows x64")
	}
	return nil
}
func (h *host) interruptDockTouchpad()            {}
func (h *host) stopDockTouchpad()                 {}
func (h *host) handleDockTouchpadRaw(uintptr)     {}
func (h *host) handleDockTouchpadRemoval(uintptr) {}
func (h *host) tickDockTouchpad()                 {}
