//go:build windows && amd64

package native

import (
	"runtime"
	"testing"
	"unsafe"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
)

// Exercise actual owned HWNDs without moving foreground, sending input,
// minimizing the runner's windows or depending on another installed app.
func TestSwitcherVerifiedModalOwner(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	class, _ := windows.UTF16PtrFromString("STATIC")
	title, _ := windows.UTF16PtrFromString("WinGo disposable switcher card")
	makeWindow := func(owner, style uintptr) uintptr {
		t.Helper()
		h, _, e := pCreate.Call(0, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(title)), style, 80, 80, 380, 220, owner, 0, 0, 0)
		if h == 0 {
			t.Fatalf("create test HWND: %v", e)
		}
		pShow.Call(h, 4) // SW_SHOWNOACTIVATE
		return h
	}
	card := makeWindow(0, 0x00CF0000)
	defer pDestroyWindow.Call(card)
	dialog := makeWindow(card, 0x80C00000)
	defer pDestroyWindow.Call(dialog)
	other := makeWindow(0, 0x00CF0000)
	defer pDestroyWindow.Call(other)
	identity := readWindowIdentity(card, nil)
	if !identity.Valid() {
		t.Fatal("disposable listed owner identity unavailable")
	}
	h := &host{windowIDs: map[uintptr]identityCacheEntry{card: {Identity: identity}}}
	expected := identity.Token(uint64(card), "")
	if actual := h.switcherKeyForForeground(dialog); actual != expected {
		t.Fatalf("owned modal card: got %q want %q", actual, expected)
	}
	target := windowApp{Handle: card, Identity: identity}
	if !h.switcherFocusMatches(target, dialog) || h.switcherFocusMatches(target, other) {
		t.Fatal("incorrect modal focus confirmation")
	}
	h.windowIDs[card] = identityCacheEntry{Identity: model.WindowIdentity{PID: identity.PID, TID: identity.TID, ProcessStarted: identity.ProcessStarted + 1, Class: identity.Class, Path: identity.Path}}
	if key := h.switcherKeyForForeground(dialog); key != "" {
		t.Fatal("stale owner accepted")
	}
}
