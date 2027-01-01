//go:build windows

package native

import (
	"github.com/ryandaaa/wingo/internal/model"
	"time"
	"unsafe"
)

var pLastInputInfo = user32.NewProc("GetLastInputInfo")
var pSwitchToWindow = user32.NewProc("SwitchToThisWindow")
var pAllowSelectedForeground = user32.NewProc("AllowSetForegroundWindow")

type lastInputInfo struct{ Size, Tick uint32 }

func lastInputTick() (uint32, bool) {
	v := lastInputInfo{Size: 8}
	r, _, _ := pLastInputInfo.Call(uintptr(unsafe.Pointer(&v)))
	return v.Tick, r != 0
}

type focusTransfer struct {
	Target        windowApp
	Origin, Prior uintptr
	Tick          uint32
	InputKnown    bool
	Until         time.Time
	Attempts      int
}

func (h *host) stopSwitchFocus() {
	if h.switchFocus.Target.Handle != 0 {
		pKillTimer.Call(h.hwnd, 23)
	}
	h.switchFocus = focusTransfer{}
}
func (h *host) activateSwitcherTarget(token string) {
	h.stopSwitchFocus()
	w, ok := h.validatedWindow(token)
	if !ok {
		h.closeWindowSwitcher()
		h.staleWindowStatus()
		h.redraw(h.hwnd)
		return
	}
	fg, _, _ := pForeground.Call()
	prior, _, _ := model.ParseWindowActionTarget(h.switcherOrigin)
	// Hide thumbnail windows but retain dock foreground ownership until the
	// target receives the activation request. No z-order shuffle or input injection.
	h.closeLiveThumbs()
	h.state.Panel = ""
	h.state.Focus = ""
	h.state.SwitcherWindows = nil
	h.motion.SnapPanel("")
	// The shell's explicitly selected Alt+Tab target should use the
	// actual Windows switching operation (WinRust uses it too). Resolve
	// dynamically and retain the documented SetForegroundWindow path if
	// this specialized API is unavailable.
	if pAllowSelectedForeground.Find() == nil && w.Identity.PID != 0 {
		pAllowSelectedForeground.Call(uintptr(w.Identity.PID))
	}
	tick, known := lastInputTick()
	h.switchFocus = focusTransfer{Target: w, Origin: fg, Prior: uintptr(prior), Tick: tick, InputKnown: known, Until: time.Now().Add(240 * time.Millisecond)}
	if iconic, _, _ := pIsIconic.Call(w.Handle); iconic != 0 {
		pShowAsync.Call(w.Handle, 9)
	}
	// First ask Windows for foreground directly; only use shell switch
	// API if it refused. The responsive input-queue fallback is deferred
	// until readback so fast successful switches don't attach.
	target := selectedActivationHWND(w)
	accepted, _, _ := pSetForeground.Call(target)
	if accepted == 0 && pSwitchToWindow.Find() == nil {
		pSwitchToWindow.Call(target, 1)
	}
	h.switchFocus.Attempts = 1
	if actual, _, _ := pForeground.Call(); h.switcherFocusMatches(w, actual) {
		h.rememberSwitcherForeground(actual, true)
		h.stopSwitchFocus()
		h.scheduleWindowRefresh(20)
	} else if n, _, _ := pSetTimer.Call(h.hwnd, 23, 30, 0); n == 0 {
		h.stopSwitchFocus()
		h.state.Status = "Could not focus window. Select it again."
	}
	h.redraw(h.hwnd)
}
func (h *host) tickSwitchFocus() {
	t := h.switchFocus
	if t.Target.Handle == 0 {
		return
	}
	fg, _, _ := pForeground.Call()
	if h.switcherFocusMatches(t.Target, fg) {
		h.rememberSwitcherForeground(fg, true)
		h.stopSwitchFocus()
		h.scheduleWindowRefresh(20)
		return
	}
	tick, known := lastInputTick()
	if !t.InputKnown || !known || !model.FocusRetryAllowed(uint64(fg), uint64(t.Target.Handle), uint64(h.hwnd), uint64(t.Origin), uint64(t.Prior), tick != t.Tick) {
		h.stopSwitchFocus()
		h.scheduleWindowRefresh(20)
		return
	}
	if !t.Target.Identity.Equal(readWindowIdentity(t.Target.Handle, nil)) {
		h.stopSwitchFocus()
		h.state.Status = "Window closed or changed"
		h.redraw(h.hwnd)
		return
	}
	if !time.Now().Before(t.Until) || t.Attempts >= 4 {
		h.stopSwitchFocus()
		h.state.Status = "Could not focus window. Select it again."
		h.redraw(h.hwnd)
		h.scheduleWindowRefresh(20)
		return
	}
	// Keep the user's original selection only; never activate unrelated windows.
	if t.Attempts == 1 {
		trySelectedForeground(t.Target)
		if actual, _, _ := pForeground.Call(); h.switcherFocusMatches(t.Target, actual) {
			h.rememberSwitcherForeground(actual, true)
			h.stopSwitchFocus()
			h.scheduleWindowRefresh(20)
			return
		}
	} else {
		pSetForeground.Call(selectedActivationHWND(t.Target))
	}
	h.switchFocus.Attempts++
}
