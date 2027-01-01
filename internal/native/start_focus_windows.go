//go:build windows

package native

import (
	"golang.org/x/sys/windows"
	"unsafe"
)

var startAttachInput = user32.NewProc("AttachThreadInput")
var startBringOwn = user32.NewProc("BringWindowToTop")
var startHungWindow = user32.NewProc("IsHungAppWindow")
var startProbeWindow = user32.NewProc("SendMessageTimeoutW")

// A user-triggered Start pane is our own window, not a task-switch target.
// Use only ordinary activation, then briefly share the foreground input
// queue when needed. Do not invoke SwitchToThisWindow on the shell surface.
func (h *host) focusStartPopup() {
	if !h.state.IndependentDock() || !h.state.IsSearchPanel() || h.hwnd == 0 {
		return
	}
	h.state.SetFocus("search")
	h.startFocusAcquiring = true
	defer func() { h.startFocusAcquiring = false }()
	if fg, _, _ := pForeground.Call(); fg != 0 && fg != h.hwnd {
		h.focusBeforeDock = fg
	}
	pSetForeground.Call(h.hwnd)
	if fg, _, _ := pForeground.Call(); fg == h.hwnd {
		pNoteFocus.Call(h.hwnd)
		return
	}
	if startAttachInput.Find() != nil || startHungWindow.Find() != nil || startProbeWindow.Find() != nil {
		return
	}
	fg, _, _ := pForeground.Call()
	if fg == 0 || fg == h.hwnd {
		return
	}
	var pid uint32
	tid, _, _ := pWindowPID.Call(fg, uintptr(unsafe.Pointer(&pid)))
	me := windows.GetCurrentThreadId()
	if tid == 0 || uint32(tid) == me || !sameSession(pid) || !tileSameUser(pid) {
		return
	}
	if hung, _, _ := startHungWindow.Call(fg); hung != 0 {
		return
	}
	var result uintptr
	if ok, _, _ := startProbeWindow.Call(fg, 0, 0, 0, 0x0002|0x0001, 45, uintptr(unsafe.Pointer(&result))); ok == 0 {
		return
	}
	if current, _, _ := pForeground.Call(); current != fg {
		return
	}
	if ok, _, _ := startAttachInput.Call(uintptr(me), tid, 1); ok == 0 {
		return
	}
	// No attach is retained past this single explicit activation.
	func() {
		defer startAttachInput.Call(uintptr(me), tid, 0)
		startBringOwn.Call(h.hwnd)
		pSetForeground.Call(h.hwnd)
	}()
	if current, _, _ := pForeground.Call(); current == h.hwnd {
		pNoteFocus.Call(h.hwnd)
	}
}
func (h *host) restoreStartPriorFocus() {
	fg, _, _ := pForeground.Call()
	prior := h.focusBeforeDock
	if fg != h.hwnd || prior == 0 || prior == h.hwnd {
		return
	}
	for _, w := range h.actionWindows() {
		if selectedFocusMatches(w, prior) && tileSameUser(w.Identity.PID) {
			if iconic, _, _ := pIsIconic.Call(prior); iconic == 0 {
				pSetForeground.Call(prior)
			}
			return
		}
	}
}

// Fallback for an explicitly selected real application window. Both
// foreground and selected window must be responsive, same-session/user.
// This mirrors the input-queue activation pattern used by WinRust, while
// keeping the attachment inside one call and avoiding synthetic keys.
func trySelectedForeground(w windowApp) bool {
	if w.Handle == 0 || !w.Identity.Valid() || !sameSession(w.Identity.PID) || !tileSameUser(w.Identity.PID) || !w.Identity.Equal(readWindowIdentity(w.Handle, nil)) {
		return false
	}
	target := selectedActivationHWND(w)
	pSetForeground.Call(target)
	if fg, _, _ := pForeground.Call(); selectedFocusMatches(w, fg) {
		return true
	}
	if startAttachInput.Find() != nil || startHungWindow.Find() != nil || startProbeWindow.Find() != nil || startBringOwn.Find() != nil {
		return false
	}
	fg, _, _ := pForeground.Call()
	if fg == 0 || fg == target {
		return selectedFocusMatches(w, fg)
	}
	var pid uint32
	tid, _, _ := pWindowPID.Call(fg, uintptr(unsafe.Pointer(&pid)))
	me := windows.GetCurrentThreadId()
	if tid == 0 || !sameSession(pid) || !tileSameUser(pid) {
		return false
	}
	for _, hwnd := range []uintptr{fg, target} {
		if hung, _, _ := startHungWindow.Call(hwnd); hung != 0 {
			return false
		}
		var result uintptr
		if n, _, _ := startProbeWindow.Call(hwnd, 0, 0, 0, 0x0002|0x0001, 45, uintptr(unsafe.Pointer(&result))); n == 0 {
			return false
		}
	}
	if current, _, _ := pForeground.Call(); current != fg {
		return selectedFocusMatches(w, current)
	}
	if !w.Identity.Equal(readWindowIdentity(w.Handle, nil)) || selectedActivationHWND(w) != target {
		return false
	}
	attached := false
	if uint32(tid) != me {
		if n, _, _ := startAttachInput.Call(uintptr(me), tid, 1); n == 0 {
			return false
		}
		attached = true
	}
	func() {
		if attached {
			defer startAttachInput.Call(uintptr(me), tid, 0)
		}
		startBringOwn.Call(target)
		pSetForeground.Call(target)
	}()
	current, _, _ := pForeground.Call()
	return selectedFocusMatches(w, current)
}
