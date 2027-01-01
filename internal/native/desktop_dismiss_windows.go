//go:build windows

package native

import (
	"golang.org/x/sys/windows"
	"os"
	"path/filepath"
	"strings"
	"unsafe"
)

// Per-supervisor message scoped to the existing random recovery nonce.
// Only the actual desktop window sees clicks through untouched layered
// dock pixels; no global mouse hook or polling of unrelated applications.
func (h *host) registerDesktopDismiss() {
	if (!h.state.IndependentDock() && !h.state.IndependentDesktop()) || h.state.OverlayParent == 0 || !validOverlayEvent(h.state.OverlayStop) {
		return
	}
	name, e := windows.UTF16PtrFromString("WinGo.DesktopDismiss." + h.state.OverlayStop)
	if e != nil {
		return
	}
	id, _, _ := pRegisterWindowMessage.Call(uintptr(unsafe.Pointer(name)))
	h.desktopDismissMessage = uint32(id)
}
func verifiedSiblingSurface(hwnd uintptr, title string) bool {
	if hwnd == 0 || windowClass(hwnd) != "WinGoStandalonePreview" || windowTitle(hwnd) != title {
		return false
	}
	var pid uint32
	pWindowPID.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	if pid == 0 || !sameSession(pid) || !tileSameUser(pid) {
		return false
	}
	own, e := os.Executable()
	if e != nil {
		return false
	}
	id := processWindowIdentity(pid)
	return id.Started != 0 && strings.EqualFold(filepath.Clean(own), filepath.Clean(id.Path))
}
func (h *host) notifyDesktopOutsideClick() {
	if h.desktopDismissMessage == 0 || !h.state.IndependentDesktop() {
		return
	}
	class, _ := windows.UTF16PtrFromString("WinGoStandalonePreview")
	title, _ := windows.UTF16PtrFromString("WinGo Bloom dock")
	var previous uintptr
	for i := 0; i < 16; i++ {
		hwnd, _, _ := overlayFindChild.Call(0, previous, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(title)))
		if hwnd == 0 {
			break
		}
		previous = hwnd
		if verifiedSiblingSurface(hwnd, "WinGo Bloom dock") {
			pPostMessage.Call(hwnd, uintptr(h.desktopDismissMessage), h.hwnd, 0)
		}
	}
}
func (h *host) dismissDesktopClick(sender uintptr) {
	if !h.state.IndependentDock() || !verifiedSiblingSurface(sender, "WinGo Bloom desktop") {
		return
	}
	if h.state.Panel == "" && len(h.state.Menu.Items) == 0 {
		return
	}
	if h.state.Panel == "Window switcher" {
		h.stopSwitchFocus()
		h.closeLiveThumbs()
		h.motion.SnapPanel("")
	}
	if h.state.DismissDesktopPane() {
		h.redraw(h.hwnd)
	}
}
