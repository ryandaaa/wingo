//go:build windows

package native

import (
	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
	"unsafe"
)

// WinGo desktop deliberately does not take activation. Ignore the manual
// hide chord on a desktop/shell HWND, an iconic/hidden foreground, or
// WinGo's own pane. A real visible app remains eligible (including dialogs).
func (h *host) desktopForeground() bool {
	fg, _, _ := pForeground.Call()
	if fg == 0 {
		return true
	}
	if fg == h.hwnd {
		return h.state.DesktopShown && h.state.Panel == ""
	}
	visible, _, _ := pVisible.Call(fg)
	iconic, _, _ := pIsIconic.Call(fg)
	if visible == 0 || iconic != 0 {
		return true
	}
	class := windowClass(fg)
	if class == "Progman" || class == "WorkerW" || class == "Shell_TrayWnd" {
		return true
	}
	return class == "WinGoStandalonePreview" && windowTitle(fg) == "WinGo Bloom desktop"
}
func (h *host) canManuallyHideTopBar() bool {
	fg, _, _ := pForeground.Call()
	return fg != 0 && fg != h.hwnd && !h.desktopForeground() && !windowCloaked(fg)
}

// The manual-reset event carries only a session-local boolean to the
// already-armed recovery watchdog. No saved preference or registry change.
func (h *host) syncTopBarHidden() bool {
	if !h.state.UsesTopBar() || h.state.OverlayTopBarHidden == "" {
		return false
	}
	desktop := h.desktopForeground() && (!h.state.OverlayMulti || h.state.OverlayPrimary)
	access := uint32(windows.SYNCHRONIZE)
	if desktop {
		access |= windows.EVENT_MODIFY_STATE
	}
	ev, e := openBrutalEvent(h.state.OverlayTopBarHidden, access)
	if e != nil {
		return false
	}
	hidden := eventIsSet(ev)
	if hidden && desktop && windows.ResetEvent(ev) == nil {
		hidden = false
		h.topBarMaximizeAttempts = nil
		if h.brutalBeat != 0 {
			_ = windows.SetEvent(h.brutalBeat)
		}
	}
	windows.CloseHandle(ev)
	changed := hidden != h.state.TopBarManuallyHidden
	h.state.TopBarManuallyHidden = hidden
	return changed
}
func (h *host) toggleTopBar() {
	if !h.state.UsesTopBar() {
		return
	}
	if !h.canManuallyHideTopBar() {
		// The chord is not a desktop visibility toggle. If returning from
		// a hidden app, normal synchronization reveals the desktop bar.
		if h.syncTopBarHidden() {
			h.redraw(h.hwnd)
		}
		return
	}
	ev, e := openBrutalEvent(h.state.OverlayTopBarHidden, windows.SYNCHRONIZE|windows.EVENT_MODIFY_STATE)
	if e != nil {
		h.state.Status = "Top bar toggle unavailable"
		h.redraw(h.hwnd)
		return
	}
	defer windows.CloseHandle(ev)
	if eventIsSet(ev) {
		e = windows.ResetEvent(ev)
	} else {
		e = windows.SetEvent(ev)
	}
	if e != nil {
		h.state.Status = "Could not toggle top bar"
		h.redraw(h.hwnd)
		return
	}
	h.state.TopBarManuallyHidden = eventIsSet(ev)
	h.topBarMaximizeAttempts = nil
	h.scheduleWindowRefresh(120)
	// Wake the guardian immediately to change the reserved work area.
	if h.brutalBeat != 0 {
		_ = windows.SetEvent(h.brutalBeat)
	}
	h.state.Hover = ""
	h.redraw(h.hwnd)
}

// Fullscreen auto-hide is local to this surface and never changes the
// watchdog's manual visibility event or its reserved work area.
func (h *host) syncTopBarFullscreen(info monitorInfo) bool {
	if !h.state.UsesTopBar() || h.smoke != nil {
		changed := h.state.TopBarFullscreenHidden
		h.state.TopBarFullscreenHidden = false
		return changed
	}
	fg, _, _ := pForeground.Call()
	// The user may open Start with Super over fullscreen. The dock's own
	// temporary focus must not reveal the bar underneath that flyout.
	if fg == h.hwnd && !h.desktopForeground() {
		return false
	}
	hidden := !h.desktopForeground() && fullscreenTopBarWindow(fg, info)
	changed := h.state.TopBarFullscreenHidden != hidden
	h.state.TopBarFullscreenHidden = hidden
	return changed
}

var pTopBarClientToScreen = user32.NewProc("ClientToScreen")

func fullscreenTopBarWindow(hwnd uintptr, info monitorInfo) bool {
	if hwnd == 0 {
		return false
	}
	visible, _, _ := pVisible.Call(hwnd)
	iconic, _, _ := pIsIconic.Call(hwnd)
	if visible == 0 || iconic != 0 || windowCloaked(hwnd) {
		return false
	}
	class := windowClass(hwnd)
	if !sameCloseClass(class) {
		return false
	}
	if class == "WinGoStandalonePreview" {
		title := windowTitle(hwnd)
		if title == "WinGo Bloom desktop" || title == "WinGo Bloom dock" {
			return false
		}
	}
	var r rect
	if ok, _, _ := pWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&r))); ok == 0 {
		return false
	}
	// Use visible DWM frame when available, never invisible resize borders.
	var frame rect
	if pDwmCloaked.Find() == nil {
		if hr, _, _ := pDwmCloaked.Call(hwnd, 9, uintptr(unsafe.Pointer(&frame)), unsafe.Sizeof(frame)); !failed(hr) && frame.R > frame.L && frame.B > frame.T {
			r = frame
		}
	}
	style, _, _ := pGetWindowLong.Call(hwnd, ^uintptr(15))
	zoom, _, _ := pIsZoomed.Call(hwnd)
	captioned := style&0x00c00000 == 0x00c00000
	if model.FullscreenTopBar(asBounds(r), asBounds(info.Monitor), captioned, zoom != 0) {
		return true
	}
	var cr rect
	if n, _, _ := pClient.Call(hwnd, uintptr(unsafe.Pointer(&cr))); n == 0 {
		return false
	}
	a, b := point{cr.L, cr.T}, point{cr.R, cr.B}
	if n, _, _ := pTopBarClientToScreen.Call(hwnd, uintptr(unsafe.Pointer(&a))); n == 0 {
		return false
	}
	if n, _, _ := pTopBarClientToScreen.Call(hwnd, uintptr(unsafe.Pointer(&b))); n == 0 {
		return false
	}
	actual, e := monitorArea(hwnd)
	if e != nil || actual.Monitor != info.Monitor {
		return false
	}
	return model.FullscreenTopBarClient(asBounds(r), model.Bounds{Left: a.X, Top: a.Y, Right: b.X, Bottom: b.Y}, asBounds(info.Monitor), asBounds(actual.Work), captioned, zoom != 0)
}
