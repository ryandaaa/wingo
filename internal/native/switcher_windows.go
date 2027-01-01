//go:build windows

package native

import "github.com/ryandaaa/wingo/internal/model"

func (h *host) stepWindowSwitcher(direction int) {
	s := h.state
	if s.Panel != "Window switcher" {
		fg, _, _ := pForeground.Call()
		// Actual foreground is the only one promoted in history. An
		// asynchronous pending target may anchor this next gesture, but
		// must not become the recorded most-recent app without readback.
		h.rememberSwitcherForeground(fg, false)
		if h.switchFocus.Target.Handle != 0 && (fg == 0 || fg == h.hwnd || fg == h.switchFocus.Origin || fg == h.switchFocus.Prior) {
			fg = h.switchFocus.Target.Handle
		} else if fg == h.hwnd {
			fg = h.focusBeforeDock
		}
		h.stopSwitchFocus()
		anchor := h.switcherKeyForForeground(fg)
		s.SwitcherWindows, s.SwitcherIndex = h.switcherHistory.Order(h.switcherCards(), anchor)
		h.switcherOrigin = ""
		if s.SwitcherIndex >= 0 {
			h.switcherOrigin = s.SwitcherWindows[s.SwitcherIndex].ActionID()
		}
		if len(s.SwitcherWindows) == 0 {
			return
		}
		s.Menu = model.ContextMenu{}
		s.Focus = ""
		s.Panel = "Window switcher"
		s.GroupPreviewUnavailable = map[string]bool{}
		h.motion.SnapPanel(s.Panel)
	}
	s.SwitcherIndex = model.SwitchWindowIndex(s.SwitcherIndex, direction, len(s.SwitcherWindows))
	h.redraw(h.hwnd)
	if fg, _, _ := pForeground.Call(); fg != h.hwnd {
		pSetForeground.Call(h.hwnd)
	}
}
func (h *host) closeWindowSwitcher() {
	if h.state.Panel != "Window switcher" {
		return
	}
	h.closeLiveThumbs()
	h.state.Panel = ""
	h.state.Focus = ""
	h.state.SwitcherWindows = nil
	h.motion.SnapPanel("")
	h.redraw(h.hwnd)
}
func (h *host) cancelWindowSwitcher() {
	if h.state.Panel != "Window switcher" {
		return
	}
	prior := h.switcherOrigin
	if prior != "" {
		h.activateSwitcherTarget(prior)
	} else {
		h.closeWindowSwitcher()
	}
}
func (h *host) commitWindowSwitcher() {
	s := h.state
	if s.Panel != "Window switcher" {
		return
	}
	if s.SwitcherIndex < 0 || s.SwitcherIndex >= len(s.SwitcherWindows) {
		h.closeWindowSwitcher()
		return
	}
	token := s.SwitcherWindows[s.SwitcherIndex].ActionID()
	h.activateSwitcherTarget(token)
}
