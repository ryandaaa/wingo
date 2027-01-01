//go:build windows

package native

import "github.com/ryandaaa/wingo/internal/model"

func (h *host) stepWindowSwitcher(direction int) {
	s := h.state
	if s.Panel != "Window switcher" {
		fg, _, _ := pForeground.Call()
		if h.switchFocus.Target.Handle != 0 && (fg == 0 || fg == h.hwnd || fg == h.switchFocus.Origin || fg == h.switchFocus.Prior) {
			fg = h.switchFocus.Target.Handle
		}
		h.stopSwitchFocus()
		s.SwitcherWindows = nil
		h.switcherOrigin = ""
		s.SwitcherIndex = -1
		for _, w := range h.windowRefs {
			if w.Token == "" || w.ID == uint64(h.hwnd) {
				continue
			}
			if len(s.SwitcherWindows) >= 128 {
				break
			}
			if w.ID == uint64(fg) {
				s.SwitcherIndex = len(s.SwitcherWindows)
				h.switcherOrigin = w.ActionID()
			}
			s.SwitcherWindows = append(s.SwitcherWindows, w)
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
