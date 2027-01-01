//go:build windows

package native

import (
	"syscall"
)

var pSetWinEvent = user32.NewProc("SetWinEventHook")
var pUnhookWinEvent = user32.NewProc("UnhookWinEvent")
var pForeground = user32.NewProc("GetForegroundWindow")
var eventCallback = syscall.NewCallback(func(hook uintptr, event uint32, hwnd uintptr, objectID, childID int32, eventThread, eventTime uint32) uintptr {
	h := current
	if h == nil || h.hwnd == 0 || hwnd == 0 || hwnd == h.hwnd || objectID != 0 || childID != 0 {
		return 0
	}
	if event == 0x800b {
		if !h.state.UsesTopBar() {
			return 0
		}
		fg, _, _ := pForeground.Call()
		if hwnd != fg {
			if !h.state.TopBarVisible() {
				return 0
			}
			if z, _, _ := pIsZoomed.Call(hwnd); z == 0 {
				return 0
			}
		}
		// Foreground bounds can change on F11 without a focus event.
		// Keep this trigger even while the automatic bar hide is active.
	}
	if event == 0x16 || event == 0x17 {
		// A minimization burst needs its own bounded retry, independent
		// of the slower app catalog/COM discovery worker.
		pPostMessage.Call(h.hwnd, 0x8076, hwnd, 0)
	}
	if event == 3 {
		pPostMessage.Call(h.hwnd, 0x8070, hwnd, 0)
		return 0
	}
	if event == 0x0a || event == 0x0b {
		pPostMessage.Call(h.hwnd, 0x8047, hwnd, uintptr(event))
		return 0
	}
	pPostMessage.Call(h.hwnd, 0x8013, 0, 0)
	return 0
})

func (h *host) hookEvents() {
	// Out-of-context hooks receive WinEvents only; no injection, global key interception or shell replacement.
	ranges := [][2]uintptr{{3, 3}, {0x0a, 0x0b}, {0x8000, 0x8003}}
	if h.state.OverlayBrutal && h.state.IndependentDock() {
		ranges = append(ranges, [2]uintptr{0x800b, 0x800b}, [2]uintptr{0x16, 0x17})
	}
	for _, r := range ranges {
		if x, _, _ := pSetWinEvent.Call(r[0], r[1], 0, eventCallback, 0, 0, 2); x != 0 {
			h.eventHooks = append(h.eventHooks, x)
		}
	}
}
func (h *host) unhookEvents() {
	for _, x := range h.eventHooks {
		pUnhookWinEvent.Call(x)
	}
	h.eventHooks = nil
}
