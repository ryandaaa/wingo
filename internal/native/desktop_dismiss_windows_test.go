//go:build windows

package native

import (
	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
	"testing"
	"unsafe"
)

func TestDesktopDismissRegistrationScopedToSession(t *testing.T) {
	name, ev, e := newOverlayEvent()
	if e != nil {
		t.Fatal(e)
	}
	defer windows.CloseHandle(ev)
	other, ev2, e := newOverlayEvent()
	if e != nil {
		t.Fatal(e)
	}
	defer windows.CloseHandle(ev2)
	a := model.New(t.TempDir())
	a.Surface = model.SurfaceDesktop
	a.OverlayParent = windows.GetCurrentProcessId()
	a.OverlayStop = name
	b := model.New(t.TempDir())
	b.Surface = model.SurfaceDock
	b.OverlayParent = a.OverlayParent
	b.OverlayStop = name
	c := model.New(t.TempDir())
	c.Surface = model.SurfaceDock
	c.OverlayParent = a.OverlayParent
	c.OverlayStop = other
	h1, h2, h3 := host{state: a}, host{state: b}, host{state: c}
	h1.registerDesktopDismiss()
	h2.registerDesktopDismiss()
	h3.registerDesktopDismiss()
	if h1.desktopDismissMessage == 0 || h1.desktopDismissMessage != h2.desktopDismissMessage || h1.desktopDismissMessage == h3.desktopDismissMessage {
		t.Fatal("scope mismatch")
	}
	if verifiedSiblingSurface(0, "WinGo Bloom desktop") {
		t.Fatal("invalid accepted")
	}
	if unsafe.Sizeof(noteTextMetric{}) != 60 {
		t.Fatal("TEXTMETRICW layout")
	}
}
