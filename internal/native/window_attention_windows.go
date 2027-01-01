//go:build windows

package native

import (
	"golang.org/x/sys/windows"
	"unsafe"
)

var registerAttentionWindow = user32.NewProc("RegisterShellHookWindow")
var deregisterAttentionWindow = user32.NewProc("DeregisterShellHookWindow")

// RegisterShellHookWindow receives documented shell event hints without
// injecting hooks into apps. A message is not an authenticated sender.
// Only HSHELL_FLASH for a currently enumerated ordinary app is used;
// never execute callbacks, ENDTask, APPCOMMAND, or activate on a message.
func (h *host) startWindowAttention() {
	if h.hwnd == 0 || !h.state.UsesTopBar() || h.attentionMessage != 0 {
		return
	}
	if registerAttentionWindow.Find() != nil || deregisterAttentionWindow.Find() != nil {
		return
	}
	name, _ := windows.UTF16PtrFromString("SHELLHOOK")
	msg, _, _ := pRegisterWindowMessage.Call(uintptr(unsafe.Pointer(name)))
	if msg < 0xc000 || msg > 0xffff {
		return
	}
	if ok, _, _ := registerAttentionWindow.Call(h.hwnd); ok != 0 {
		h.attentionMessage = uint32(msg)
	}
}
func (h *host) stopWindowAttention() {
	if h.attentionMessage != 0 {
		deregisterAttentionWindow.Call(h.hwnd)
		h.attentionMessage = 0
	}
	h.state.WindowAttention = nil
}
func (h *host) receiveWindowAttention(code, hwnd uintptr) {
	if !h.state.UsesTopBar() || code != 0x8006 || hwnd == 0 || hwnd == h.hwnd {
		return
	}
	fg, _, _ := pForeground.Call()
	if fg == hwnd {
		return
	}
	for _, group := range h.state.WindowGroups {
		for _, w := range group {
			if uintptr(w.ID) != hwnd || h.state.WindowNeedsAttention(w) {
				continue
			}
			live, ok := h.validatedWindow(w.ActionID())
			if !ok || !sameSession(live.Identity.PID) || !ordinaryCloseProcess(live.Identity) {
				return
			}
			if h.state.MarkWindowAttention(w) {
				h.redraw(h.hwnd)
			}
			return
		}
	}
}
