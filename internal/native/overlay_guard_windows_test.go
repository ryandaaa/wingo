//go:build windows

package native

import (
	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
	"testing"
)

// Verifies identity/handle validation without changing the shell or creating
// windows; neither watchdog nor overlay host is started by this test.
func TestOverlayGuardIdentityAndEvents(t *testing.T) {
	ready, hr, err := newOverlayEvent()
	if err != nil {
		t.Fatal(err)
	}
	defer windows.CloseHandle(hr)
	stop, hs, err := newOverlayEvent()
	if err != nil {
		t.Fatal(err)
	}
	defer windows.CloseHandle(hs)
	pid := windows.GetCurrentProcessId()
	identity := processWindowIdentity(pid)
	s := &model.State{OverlayParent: pid, OverlayStarted: identity.Started, OverlayReady: ready, OverlayStop: stop}
	g, err := openOverlayChildGuard(s)
	if err != nil {
		t.Fatal(err)
	}
	windows.CloseHandle(g.parent)
	windows.CloseHandle(g.ready)
	windows.CloseHandle(g.stop)
	s.OverlayStarted++
	if g, err := openOverlayChildGuard(s); err == nil {
		windows.CloseHandle(g.parent)
		windows.CloseHandle(g.ready)
		windows.CloseHandle(g.stop)
		t.Fatal("accepted changed identity")
	}
	s.OverlayStarted = identity.Started
	s.OverlayStop = ready
	if _, err := openOverlayChildGuard(s); err == nil {
		t.Fatal("accepted same ready/stop event")
	}
}
