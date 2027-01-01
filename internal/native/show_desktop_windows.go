//go:build windows

package native

import (
	"fmt"
	"strings"
	"time"

	"github.com/ryandaaa/wingo/internal/model"
)

func (h *host) showDesktopAction() {
	h.showDesktop(true)
}

func (h *host) showDesktopOnly() {
	h.showDesktop(false)
}

func (h *host) showDesktop(toggle bool) {
	if !h.state.IndependentDock() {
		return
	}
	if len(h.showDesktopSaved) > 0 && time.Since(h.showDesktopAt) < 300*time.Millisecond {
		// An asynchronous minimize is still settling. A fast second gesture
		// must not undo it or replace the saved exact window identities.
		return
	}
	windows := windowList(h.hwnd)
	byHandle := map[uint64]windowApp{}
	for _, w := range windows {
		byHandle[uint64(w.Handle)] = w
	}
	// Keep only windows still minimized by our earlier show operation;
	// reopened/new windows get a fresh placement record if minimized again.
	kept := h.showDesktopSaved[:0]
	for _, r := range h.showDesktopSaved {
		if w, ok := byHandle[r.HWND]; ok && r.Matches(r.HWND, w.Identity, w.Title, w.Minimized) {
			kept = append(kept, r)
		}
	}
	h.showDesktopSaved = kept
	fg, _, _ := pForeground.Call()
	var eligible []windowApp
	for _, w := range windows {
		if h.state.OverlayMulti && !(h.state.OverlayBrutal && h.state.OverlayPrimary) && !strings.EqualFold(windowMonitorDevice(w.Handle), h.dockMonitor.Device) {
			continue
		}
		if !model.ShowDesktopEligible(w.Identity, w.Title, w.Minimized, w.CanMinimize) || !sameSession(w.Identity.PID) || !ordinaryCloseProcess(w.Identity) || applicationDialogOpen(w, fg) {
			continue
		}
		eligible = append(eligible, w)
	}
	if model.DesktopShouldRestore(toggle, len(kept), len(eligible)) {
		h.restoreShowDesktop()
		h.state.Panel = ""
		h.state.Focus = ""
		h.scheduleWindowRefresh(120)
		return
	}
	if len(eligible) == 0 {
		h.state.DesktopShown = len(kept) > 0
		h.state.Panel = ""
		h.state.Focus = ""
		return
	}
	if fg != 0 {
		h.rememberSwitcherForeground(fg, false)
	}
	h.showDesktopAt = time.Now()
	n := 0
	for _, w := range eligible {
		if len(h.showDesktopSaved) >= 256 {
			break
		}
		live := readWindowIdentity(w.Handle, nil)
		style, _, _ := pGetWindowLong.Call(w.Handle, ^uintptr(15))
		iconic, _, _ := pIsIconic.Call(w.Handle)
		if style&0x00C00000 == 0 || iconic != 0 || !live.Equal(w.Identity) || live.Token(uint64(w.Handle), windowTitle(w.Handle)) != w.Token || applicationDialogOpen(w, fg) {
			continue
		}
		if v, _, _ := pShowAsync.Call(w.Handle, 6); v != 0 {
			h.showDesktopSaved = append(h.showDesktopSaved, model.ShowDesktopRecord{HWND: uint64(w.Handle), Identity: w.Identity, Token: w.Token, WasMaximized: w.Maximized})
			n++
		}
	}
	h.state.DesktopShown = len(h.showDesktopSaved) > 0
	h.showDesktopAt = time.Now()
	h.state.Status = fmt.Sprintf("Show desktop: %d application windows requested", n)
	if h.state.OverlayMulti && !(h.state.OverlayBrutal && h.state.OverlayPrimary) {
		h.state.Status = fmt.Sprintf("This display: %d windows minimized", n)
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
		if !saved.Matches(uint64(hwnd), current, windowTitle(hwnd), iconic != 0) || !sameSession(current.PID) || !ordinaryCloseProcess(current) {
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
