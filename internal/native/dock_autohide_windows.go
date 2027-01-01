//go:build windows

package native

const dockAutoHideTimer = 20

// No native bottom dock means there is nothing to reveal at the screen edge.
// Keep the former timer entry points so the heartbeat can synchronize the
// Brutal top bar's existing private visibility event with no new settings.
func (h *host) startDockAutoHide() { h.ensureDockAutoHide() }

func (h *host) ensureDockAutoHide() {
	if !h.state.IndependentDock() {
		return
	}
	if h.dockHideInterval != 0 {
		pKillTimer.Call(h.hwnd, dockAutoHideTimer)
		h.dockHideInterval = 0
	}
	h.state.DockHideProgress = 0
	if h.state.UsesTopBar() && h.syncTopBarHidden() {
		h.redraw(h.hwnd)
	}
}

func (h *host) tickDockAutoHide() { h.ensureDockAutoHide() }
