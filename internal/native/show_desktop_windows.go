//go:build windows

package native

import (
	"fmt"
	"strings"
	"time"

	"github.com/ryandaaa/wingo/internal/model"
)

func (h *host) showDesktopAction() {
	if !h.state.IndependentDock() {
		return
	}
	if h.state.DesktopShown {
		if time.Since(h.showDesktopAt) < 300*time.Millisecond {
			h.state.Status = "Finishing Show desktop"
			return
		}
		h.restoreShowDesktop()
		h.scheduleWindowRefresh(120)
		return
	}
	if fg, _, _ := pForeground.Call(); fg != 0 {
		h.rememberSwitcherForeground(fg, false)
	}
	h.showDesktopAt = time.Now()
	windows := windowList(h.hwnd)
	h.showDesktopSaved = nil
	// Never touch an unselected hidden/minimized, shell, other-user or
	// non-minimizable window. WindowList includes only visible noncloaked HWNDs.
	for _, w := range windows {
		if len(h.showDesktopSaved) >= 256 {
			break
		}
		if h.state.OverlayMulti && !(h.state.OverlayBrutal && h.state.OverlayPrimary) && !strings.EqualFold(windowMonitorDevice(w.Handle), h.dockMonitor.Device) {
			continue
		}
		if !model.ShowDesktopEligible(w.Identity, w.Title, w.Minimized, w.CanMinimize) || !tileSameUser(w.Identity.PID) {
			continue
		}
		live := readWindowIdentity(w.Handle, nil)
		style, _, _ := pGetWindowLong.Call(w.Handle, ^uintptr(15))
		iconic, _, _ := pIsIconic.Call(w.Handle)
		if style&0x00C00000 == 0 || iconic != 0 || !live.Equal(w.Identity) || live.Token(uint64(w.Handle), windowTitle(w.Handle)) != w.Token {
			continue
		}
		if v, _, _ := pShowAsync.Call(w.Handle, 6); v != 0 {
			h.showDesktopSaved = append(h.showDesktopSaved, model.ShowDesktopRecord{HWND: uint64(w.Handle), Identity: w.Identity, Token: w.Token, WasMaximized: w.Maximized})
		}
	}
	h.state.DesktopShown = len(h.showDesktopSaved) > 0
	h.showDesktopAt = time.Now()
	h.state.Status = fmt.Sprintf("Show desktop: %d application windows requested", len(h.showDesktopSaved))
	if h.state.OverlayMulti && !(h.state.OverlayBrutal && h.state.OverlayPrimary) {
		h.state.Status = fmt.Sprintf("This display: %d windows minimized", len(h.showDesktopSaved))
	}
	h.state.Panel = ""
	h.state.Focus = ""
	h.scheduleWindowRefresh(120)
}
func (h *host) restoreShowDesktop() {
	if len(h.showDesktopSaved) == 0 {
		h.state.DesktopShown = false
		return
	}
	h.showDesktopAt = time.Now()
	n := 0
	// Reverse enumeration order restores frontmost window last.
	for i := len(h.showDesktopSaved) - 1; i >= 0; i-- {
		saved := h.showDesktopSaved[i]
		hwnd := uintptr(saved.HWND)
		current := readWindowIdentity(hwnd, nil)
		iconic, _, _ := pIsIconic.Call(hwnd)
		if !saved.Matches(uint64(hwnd), current, windowTitle(hwnd), iconic != 0) || !tileSameUser(current.PID) {
			continue
		}
		mode := uintptr(9)
		if saved.WasMaximized {
			mode = 3
		}
		if v, _, _ := pShowAsync.Call(hwnd, mode); v != 0 {
			n++
		}
	}
	h.showDesktopSaved = nil
	h.state.DesktopShown = false
	h.state.Status = fmt.Sprintf("Restore windows: %d requested", n)
}
