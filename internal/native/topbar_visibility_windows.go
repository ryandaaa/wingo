//go:build windows

package native

import "golang.org/x/sys/windows"

// The manual-reset event carries only a session-local boolean to the
// already-armed recovery watchdog. No saved preference or registry change.
func (h *host) syncTopBarHidden() bool {
	if !h.state.UsesTopBar() || h.state.OverlayTopBarHidden == "" {
		return false
	}
	ev, e := openBrutalEvent(h.state.OverlayTopBarHidden, windows.SYNCHRONIZE)
	if e != nil {
		return false
	}
	hidden := eventIsSet(ev)
	windows.CloseHandle(ev)
	changed := hidden != h.state.TopBarManuallyHidden
	h.state.TopBarManuallyHidden = hidden
	return changed
}
func (h *host) toggleTopBar() {
	if !h.state.UsesTopBar() {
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
