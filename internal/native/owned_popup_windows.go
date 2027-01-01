//go:build windows

package native

import (
	"strings"
	"unsafe"
)

var pLastActivePopup = user32.NewProc("GetLastActivePopup")
var pWindowEnabled = user32.NewProc("IsWindowEnabled")

func interactiveOwnedSurface(hwnd uintptr) bool {
	if hwnd == 0 || !sameCloseClass(windowClass(hwnd)) || windowCloaked(hwnd) {
		return false
	}
	visible, _, _ := pVisible.Call(hwnd)
	enabled, _, _ := pWindowEnabled.Call(hwnd)
	iconic, _, _ := pIsIconic.Call(hwnd)
	ex, _, _ := pGetWindowLong.Call(hwnd, ^uintptr(19))
	return visible != 0 && enabled != 0 && iconic == 0 && ex&0x08000000 == 0
}

// Actual Win32 ownership, bounded and never inferred from title/app name.
func ownedBy(hwnd, root uintptr) bool {
	if hwnd == 0 || root == 0 || hwnd == root {
		return false
	}
	for i := 0; i < 16; i++ {
		owner, _, _ := pGetWindow.Call(hwnd, 4)
		if owner == root {
			return true
		}
		if owner == 0 || owner == hwnd {
			return false
		}
		hwnd = owner
	}
	return false
}

// Only the selected root's own process may receive explicit popup activation.
// Cross-process shell/permission windows remain entirely under Windows control.
func selectedOwnedPopup(w windowApp, popup uintptr) bool {
	if !w.Identity.Valid() || !ownedBy(popup, w.Handle) || !interactiveOwnedSurface(popup) ||
		!w.Identity.Equal(readWindowIdentity(w.Handle, nil)) {
		return false
	}
	ex, _, _ := pGetWindowLong.Call(popup, ^uintptr(19))
	if enabled, _, _ := pWindowEnabled.Call(w.Handle); ex&0x80 != 0 && enabled != 0 {
		return false // floating tool window, not modal dialog
	}
	var pid uint32
	tid, _, _ := pWindowPID.Call(popup, uintptr(unsafe.Pointer(&pid)))
	if tid == 0 || pid != w.Identity.PID {
		return false
	}
	proc := processWindowIdentity(pid)
	return proc.Started == w.Identity.ProcessStarted && strings.EqualFold(proc.Path, w.Identity.Path)
}

func selectedActivationHWND(w windowApp) uintptr {
	popup, _, _ := pLastActivePopup.Call(w.Handle)
	if popup != w.Handle && selectedOwnedPopup(w, popup) && sameSession(w.Identity.PID) && ordinaryCloseProcess(w.Identity) {
		return popup
	}
	return w.Handle
}

func selectedFocusMatches(w windowApp, actual uintptr) bool {
	if actual == 0 {
		return false
	}
	if actual == w.Handle {
		return w.Identity.Equal(readWindowIdentity(w.Handle, nil))
	}
	return selectedOwnedPopup(w, actual)
}

// Read-only layout guard: even a system-owned dialog must not have its
// underlying application moved by tiling or maximize reconciliation.
func applicationDialogOpen(w windowApp, foreground uintptr) bool {
	if w.Handle == 0 || w.Minimized || !w.Identity.Valid() {
		return false
	}
	enabled, _, _ := pWindowEnabled.Call(w.Handle)
	if enabled == 0 {
		popup, _, _ := pLastActivePopup.Call(w.Handle)
		return ownedBy(popup, w.Handle) && interactiveOwnedSurface(popup)
	}
	return foreground != w.Handle && ownedBy(foreground, w.Handle) && interactiveOwnedSurface(foreground)
}

func (h *host) layoutDialogOpen() bool {
	fg, _, _ := pForeground.Call()
	for _, w := range h.windows {
		if applicationDialogOpen(w, fg) {
			return true
		}
	}
	return false
}
