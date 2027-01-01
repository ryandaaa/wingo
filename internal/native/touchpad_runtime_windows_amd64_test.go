//go:build windows && amd64

package native

import (
	"testing"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
)

// Only disposable process-owned events: no HID registration or Windows settings.
func TestTouchpadDispatchGateRequiresLiveLeaseAndBrutalSession(t *testing.T) {
	_, ready, err := newOverlayEvent()
	if err != nil {
		t.Fatal(err)
	}
	defer windows.CloseHandle(ready)
	_, stop, err := newOverlayEvent()
	if err != nil {
		t.Fatal(err)
	}
	defer windows.CloseHandle(stop)
	h := &host{state: &model.State{}, touchpadRuntime: &dockTouchpadRuntime{ready: ready, stop: stop}}
	if h.touchpadLeaseActive() {
		t.Fatal("inactive shell dispatched")
	}
	h.state.BrutalActive = true
	if h.touchpadLeaseActive() {
		t.Fatal("unready lease dispatched")
	}
	if err := windows.SetEvent(ready); err != nil {
		t.Fatal(err)
	}
	if !h.touchpadLeaseActive() {
		t.Fatal("verified active lease refused")
	}
	if err := windows.SetEvent(stop); err != nil {
		t.Fatal(err)
	}
	if h.touchpadLeaseActive() {
		t.Fatal("stopping lease dispatched")
	}
	if err := windows.ResetEvent(stop); err != nil {
		t.Fatal(err)
	}
	if err := windows.ResetEvent(ready); err != nil {
		t.Fatal(err)
	}
	if h.touchpadLeaseActive() {
		t.Fatal("revoked lease dispatched")
	}
}
