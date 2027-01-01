//go:build windows

package native

import (
	"strings"
	"unsafe"

	"github.com/ryandaaa/wingo/internal/model"
)

type topBarMaximizeAttempt struct {
	Identity model.WindowIdentity
	Count    int
}

// Repair stale maximized geometry after the OS work area has been verified.
// No restore/maximize cycle, no change to the window's show state, no focus
// transfer, no cross-process hook, no intervention on fullscreen/popups.
func (h *host) reconcileTopBarMaximized() {
	if !h.state.UsesTopBar() || h.state.TopBarManuallyHidden || h.smoke != nil || !stockShellAbsent() {
		h.topBarMaximizeAttempts = nil
		return
	}
	m, err := monitorByDevice(h.dockMonitor.Device)
	if err != nil || m.Handle == 0 {
		return
	}
	px := monitorTopbarPixels(m.Handle)
	if px <= 0 || m.Info.Work.T < m.Info.Monitor.T+px {
		return
	}
	if h.topBarMaximizeAttempts == nil {
		h.topBarMaximizeAttempts = map[uintptr]topBarMaximizeAttempt{}
	}
	if h.layoutDialogOpen() {
		return
	}
	seen := make(map[uintptr]bool)
	for _, w := range h.windows {
		if h.state.TopBarFullscreenHidden && w.Handle == h.fullscreenForegroundHWND {
			continue
		}
		if !w.Maximized || w.Minimized || !w.CanResize || !w.CanMaximize || !sameCloseClass(w.Identity.Class) ||
			!strings.EqualFold(windowMonitorDevice(w.Handle), m.Device) {
			continue
		}
		seen[w.Handle] = true
		a := h.topBarMaximizeAttempts[w.Handle]
		if !a.Identity.Equal(w.Identity) {
			a = topBarMaximizeAttempt{Identity: w.Identity}
		}
		if a.Count >= 2 {
			continue
		}
		if zoom, _, _ := pIsZoomed.Call(w.Handle); zoom == 0 {
			continue
		}
		if iconic, _, _ := pIsIconic.Call(w.Handle); iconic != 0 {
			continue
		}
		style, _, _ := pGetWindowLong.Call(w.Handle, ^uintptr(15))
		ex, _, _ := pGetWindowLong.Call(w.Handle, ^uintptr(19))
		if style&0x00c00000 != 0x00c00000 || style&0x00040000 == 0 || ex&8 != 0 {
			continue
		}
		var raw, visible rect
		if ok, _, _ := pWindowRect.Call(w.Handle, uintptr(unsafe.Pointer(&raw))); ok == 0 {
			continue
		}
		if pDwmCloaked.Find() != nil {
			continue
		}
		if hr, _, _ := pDwmCloaked.Call(w.Handle, 9, uintptr(unsafe.Pointer(&visible)), unsafe.Sizeof(visible)); failed(hr) || visible.R <= visible.L || visible.B <= visible.T {
			continue
		}
		target, ok := model.MaximizedTopBarCorrection(asBounds(m.Info.Monitor), asBounds(m.Info.Work), asBounds(raw), asBounds(visible), px)
		if !ok {
			continue
		}
		if !sameSession(w.Identity.PID) || !ordinaryCloseProcess(w.Identity) || !w.Identity.Equal(readWindowIdentity(w.Handle, nil)) {
			continue
		}
		// Bounded even when an application refuses or overrides its frame.
		a.Count++
		h.topBarMaximizeAttempts[w.Handle] = a
		pSetWindowPos.Call(w.Handle, 0, uintptr(int64(target.Left)), uintptr(int64(target.Top)), uintptr(target.Width()), uintptr(target.Height()), 0x4014)
	}
	for hwnd := range h.topBarMaximizeAttempts {
		if !seen[hwnd] {
			delete(h.topBarMaximizeAttempts, hwnd)
		}
	}
}

// Do not expose an interactive bar before the independent watchdog has
// published a real top inset. The existing startup deadline recovers Windows
// if the reservation never appears.
func (h *host) brutalInitialWorkAreaReady() bool {
	m, err := monitorByDevice(h.dockMonitor.Device)
	if err != nil || m.Handle == 0 {
		return false
	}
	px := monitorTopbarPixels(m.Handle)
	return px > 0 && m.Info.Work.T >= m.Info.Monitor.T+px
}
