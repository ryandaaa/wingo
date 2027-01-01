//go:build windows

package native

import (
	"github.com/ryandaaa/wingo/internal/model"
	"strings"
)

var pRegisterHotkey = user32.NewProc("RegisterHotKey")
var pUnregisterHotkey = user32.NewProc("UnregisterHotKey")

type hotkeyChoice struct {
	label     string
	mods, key uintptr
}
type hotkeyDefinition struct {
	name, action string
	choices      []hotkeyChoice
}

const hkAlt = 1
const hkCtrl = 2
const hkShift = 4
const hkWin = 8

var winGoHotkeys = []hotkeyDefinition{
	{"Search", "search", []hotkeyChoice{{"Alt + Space", hkAlt, 0x20}, {"Ctrl + Alt + Space", hkCtrl | hkAlt, 0x20}}},
	{"Run", "run", []hotkeyChoice{{"Win + R", hkWin, 'R'}, {"Ctrl + Alt + R", hkCtrl | hkAlt, 'R'}}},
	{"Files", "files", []hotkeyChoice{{"Win + E", hkWin, 'E'}, {"Ctrl + Alt + E", hkCtrl | hkAlt, 'E'}}},
	{"Studio", "studio", []hotkeyChoice{{"Win + I", hkWin, 'I'}, {"Ctrl + Alt + I", hkCtrl | hkAlt, 'I'}}},
	{"Screenshot", "capture", []hotkeyChoice{{"Win + Shift + S", hkWin | hkShift, 'S'}, {"Ctrl + Alt + S", hkCtrl | hkAlt, 'S'}}},
	{"Clipboard", "clipboard", []hotkeyChoice{{"Win + V", hkWin, 'V'}, {"Ctrl + Alt + V", hkCtrl | hkAlt, 'V'}}},
	{"Task Manager", "tasks", []hotkeyChoice{{"Ctrl + Shift + Esc", hkCtrl | hkShift, 0x1b}, {"Ctrl + Alt + T", hkCtrl | hkAlt, 'T'}}},
	{"Emoji", "emoji", []hotkeyChoice{{"Win + .", hkWin, 0xbe}, {"Ctrl + Alt + .", hkCtrl | hkAlt, 0xbe}}},
	{"Show desktop", "show-desktop", []hotkeyChoice{{"Win + D", hkWin, 'D'}, {"Ctrl + Alt + D", hkCtrl | hkAlt, 'D'}}},
	{"Close window", "close-window", []hotkeyChoice{{"Win + Q", hkWin, 'Q'}, {"Ctrl + Alt + Q", hkCtrl | hkAlt, 'Q'}}},
}

func defaultHotkeyChoices(v hotkeyDefinition, brutal bool) []hotkeyChoice {
	if brutal && v.action == "tasks" {
		return v.choices[1:]
	}
	if !brutal && (v.action == "show-desktop" || v.action == "close-window") {
		return v.choices[1:]
	}
	return v.choices
}

func (h *host) shortcutRows() {
	if h.state.ShortcutsEnabled {
		return
	}
	h.state.ShortcutBindings = nil
	for _, v := range winGoHotkeys {
		requested := defaultHotkeyChoices(v, h.state.OverlayBrutal)[0].label
		if chord, ok := h.state.ShortcutOverrides[v.name]; ok && !(h.state.OverlayBrutal && (v.action == "run" || v.action == "tasks")) {
			requested = chord.Label()
		}
		row := model.ShortcutBinding{Name: v.name, Requested: requested}
		if h.state.OverlayBrutal && v.action == "run" {
			row.Requested = "Win + R"
			row.Actual = "Ctrl + Alt + R"
			if h.brutalWinR {
				row.Actual = "Win + R"
			}
			row.Registered = true
		}
		h.state.ShortcutBindings = append(h.state.ShortcutBindings, row)
	}
}
func (h *host) enableShortcuts() {
	if !h.state.IndependentDock() || (h.state.OverlayMulti && !h.state.OverlayPrimary) || h.state.ShortcutsEnabled {
		return
	}
	h.state.ShortcutBindings = nil
	h.state.ShortcutsEnabled = true
	h.shortcutRegs = map[int]hotkeyChoice{}
	for i, v := range winGoHotkeys {
		choices := defaultHotkeyChoices(v, h.state.OverlayBrutal)
		if chord, ok := h.state.ShortcutOverrides[v.name]; ok {
			choices = []hotkeyChoice{{chord.Label(), uintptr(chord.Mods), uintptr(chord.Key)}}
		}
		row := model.ShortcutBinding{Name: v.name, Requested: choices[0].label}
		if h.state.OverlayBrutal && v.action == "run" {
			row.Requested = "Win + R"
			row.Actual = "Ctrl + Alt + R"
			if h.brutalWinR {
				row.Actual = "Win + R"
			}
			row.Registered = true
			h.state.ShortcutBindings = append(h.state.ShortcutBindings, row)
			continue
		}
		// Keep the OS Task Manager recovery chord untouched in temporary mode.
		if h.state.OverlayBrutal && v.action == "tasks" {
			choices = []hotkeyChoice{{"Ctrl + Alt + T", hkCtrl | hkAlt, 'T'}}
			row.Requested = choices[0].label
		}

		for _, k := range choices {
			if n, _, _ := pRegisterHotkey.Call(h.hwnd, uintptr(500+i), k.mods|0x4000, k.key); n != 0 {
				row.Actual = k.label
				row.Registered = true
				h.shortcutRegs[i] = k
				break
			}
		}
		h.state.ShortcutBindings = append(h.state.ShortcutBindings, row)
	}
	h.refreshBrutalShortcutMask()
}
func (h *host) disableShortcuts() {
	if !h.state.ShortcutsEnabled {
		return
	}
	for i := range h.shortcutRegs {
		pUnregisterHotkey.Call(h.hwnd, uintptr(500+i))
	}
	h.state.ShortcutsEnabled = false
	h.shortcutRegs = nil
	h.shortcutRows()
	h.refreshBrutalShortcutMask()
}
func (h *host) shortcutAction(a string) bool {
	if !h.state.IndependentDock() || !strings.HasPrefix(a, "shortcut:") {
		return false
	}
	if h.state.OverlayMulti && !h.state.OverlayPrimary {
		h.state.Status = "Keyboard shortcuts belong to the primary display"
		return true
	}
	switch a {
	case "shortcut:panel":
		h.state.Panel = "Shortcuts"
		h.state.Menu = model.ContextMenu{}
		h.shortcutRows()
	case "shortcut:toggle":
		if h.state.OverlayBrutal && !h.state.BrutalActive {
			h.state.ShortcutMessage = "Wait for temporary shell readiness"
			return true
		}
		if h.state.ShortcutsEnabled {
			h.disableShortcuts()
		} else {
			h.enableShortcuts()
		}
	default:
		if name, ok := strings.CutPrefix(a, "shortcut:reset:"); ok {
			h.resetShortcut(name)
			return true
		}
		if name, ok := strings.CutPrefix(a, "shortcut:edit:"); ok {
			if h.state.OverlayBrutal && (name == "Run" || name == "Task Manager") {
				h.state.ShortcutMessage = "Recovery shortcuts are fixed during temporary shell"
				return true
			}
			for _, v := range winGoHotkeys {
				if name == v.name {
					h.state.ShortcutEdit = name
					h.state.ShortcutMessage = "Press a new shortcut (Esc cancels)"
					break
				}
			}
			return true
		}
		return false
	}
	return true
}

// Reset a single override without disturbing other registrations. A
// conflicting default leaves the old working binding in place.
func (h *host) resetShortcut(name string) {
	s := h.state
	if s.OverlayBrutal && (name == "Run" || name == "Task Manager") {
		s.ShortcutMessage = "Recovery shortcuts are fixed during temporary shell"
		return
	}
	if _, ok := s.ShortcutOverrides[name]; !ok {
		return
	}
	i := -1
	for j, v := range winGoHotkeys {
		if v.name == name {
			i = j
			break
		}
	}
	if i < 0 {
		return
	}
	choices := defaultHotkeyChoices(winGoHotkeys[i], s.OverlayBrutal)
	id := uintptr(500 + i)
	if s.ShortcutsEnabled {
		if i >= len(s.ShortcutBindings) {
			return
		}
		prior, had := h.shortcutRegs[i]
		if had {
			if r, _, _ := pUnregisterHotkey.Call(h.hwnd, id); r == 0 {
				s.ShortcutMessage = "Could not release current shortcut"
				return
			}
		}
		var chosen hotkeyChoice
		for _, k := range choices {
			if n, _, _ := pRegisterHotkey.Call(h.hwnd, id, k.mods|0x4000, k.key); n != 0 {
				chosen = k
				break
			}
		}
		if chosen.key == 0 && had {
			if n, _, _ := pRegisterHotkey.Call(h.hwnd, id, prior.mods|0x4000, prior.key); n == 0 {
				delete(h.shortcutRegs, i)
				s.ShortcutBindings[i].Registered = false
				s.ShortcutBindings[i].Actual = ""
				s.ShortcutMessage = "Default conflicts; previous binding could not be restored"
			} else {
				s.ShortcutMessage = "Default conflicts; kept current shortcut"
			}
			h.refreshBrutalShortcutMask()
			return
		}
		row := &s.ShortcutBindings[i]
		row.Requested = choices[0].label
		row.Actual = chosen.label
		row.Registered = chosen.key != 0
		if row.Registered {
			h.shortcutRegs[i] = chosen
		} else {
			delete(h.shortcutRegs, i)
		}
	}
	delete(s.ShortcutOverrides, name)
	s.ShortcutEdit = ""
	s.ShortcutMessage = "Default restored for " + name
	h.savePreferences("shortcut:set:" + name)
	if !s.ShortcutsEnabled {
		h.shortcutRows()
	}
	h.refreshBrutalShortcutMask()
}

func (h *host) openShortcutSearch() {
	h.stopSwitchFocus()
	h.closeWindowSwitcher()
	h.state.Menu = model.ContextMenu{}
	h.state.Panel = "Search"
	h.state.Query = ""
	h.state.SetFocus("search")
	h.state.PanelScroll = 0
	h.state.ResetSearchCursor()
	if !h.layerHidden {
		h.focusStartPopup()
	}
}
func (h *host) onShortcut(id uintptr) {
	if h.brutalShortcut(id) {
		return
	}
	if h.state.ShortcutEdit != "" {
		h.state.ShortcutMessage = "Choose a different unreserved combination"
		h.redraw(h.hwnd)
		return
	}
	i := int(id) - 500
	if !h.state.ShortcutsEnabled || i < 0 || i >= len(winGoHotkeys) || i >= len(h.state.ShortcutBindings) || !h.state.ShortcutBindings[i].Registered {
		return
	}
	a := winGoHotkeys[i].action
	switch a {
	case "search":
		h.openShortcutSearch()
	case "emoji":
		h.openEmoji()
		pSetForeground.Call(h.hwnd)
	case "show-desktop":
		h.showDesktopAction()
	case "close-window":
		h.requestForegroundClose()
	case "run":
		h.runAction("run:panel")
		pSetForeground.Call(h.hwnd)
	default:
		h.launchSurface(a, "")
	}
	h.redraw(h.hwnd)
	if a == "search" {
		h.focusStartPopup()
	}
	// A normal Overlay may have hidden its transparent host while another
	// window was fullscreen. Activate the explicitly requested panel after
	// the first paint, not before that host becomes visible again.
	if !h.state.OverlayBrutal {
		switch a {
		case "emoji", "run":
			if h.state.Panel != "" {
				pSetForeground.Call(h.hwnd)
			}
		}
	}
}

func (h *host) captureShortcutKey(wp uintptr) bool {
	s := h.state
	if s.Panel != "Shortcuts" || s.ShortcutEdit == "" {
		return false
	}
	if wp == 0x1b {
		s.ShortcutEdit = ""
		s.ShortcutMessage = ""
		return true
	}
	var mods uint32
	for _, v := range []struct {
		key uintptr
		bit uint32
	}{{0x11, 2}, {0x12, 1}, {0x10, 4}, {0x5b, 8}, {0x5c, 8}} {
		if r, _, _ := pGetKey.Call(v.key); int16(r) < 0 {
			mods |= v.bit
		}
	}
	if wp == 0x11 || wp == 0x12 || wp == 0x10 || wp == 0x5b || wp == 0x5c {
		return true
	}
	chord := model.ShortcutChord{Mods: mods, Key: uint32(wp)}
	if !chord.Valid() {
		s.ShortcutMessage = "Use a modifier with a letter, number or function key"
		return true
	}
	name := s.ShortcutEdit
	if s.OverlayBrutal && (name == "Run" || name == "Task Manager") {
		s.ShortcutEdit = ""
		s.ShortcutMessage = "Recovery shortcuts are fixed during temporary shell"
		return true
	}
	if !chord.AllowedFor(name) {
		s.ShortcutMessage = "Reserved for switching or recovery"
		return true
	}
	i := -1
	for j, v := range winGoHotkeys {
		if v.name == name {
			i = j
			break
		}
	}
	if i < 0 {
		return true
	}
	prior, had := h.shortcutRegs[i]
	if s.ShortcutsEnabled && had {
		pUnregisterHotkey.Call(h.hwnd, uintptr(500+i))
	}
	id := uintptr(500 + i)
	ok, _, _ := pRegisterHotkey.Call(h.hwnd, id, uintptr(chord.Mods)|0x4000, uintptr(chord.Key))
	if ok == 0 {
		if s.ShortcutsEnabled && had {
			if r, _, _ := pRegisterHotkey.Call(h.hwnd, id, prior.mods|0x4000, prior.key); r == 0 {
				delete(h.shortcutRegs, i)
				s.ShortcutBindings[i].Registered = false
				s.ShortcutBindings[i].Actual = ""
			}
		}
		s.ShortcutMessage = "That combination is already reserved"
		return true
	}
	if !s.ShortcutsEnabled {
		pUnregisterHotkey.Call(h.hwnd, id)
	} else {
		h.shortcutRegs[i] = hotkeyChoice{chord.Label(), uintptr(chord.Mods), uintptr(chord.Key)}
		s.ShortcutBindings[i].Requested = chord.Label()
		s.ShortcutBindings[i].Actual = chord.Label()
		s.ShortcutBindings[i].Registered = true
	}
	if s.ShortcutOverrides == nil {
		s.ShortcutOverrides = map[string]model.ShortcutChord{}
	}
	s.ShortcutOverrides[name] = chord
	h.savePreferences("shortcut:set:" + name)
	s.ShortcutEdit = ""
	s.ShortcutMessage = "Saved " + chord.Label()
	if !s.ShortcutsEnabled {
		h.shortcutRows()
	}
	h.refreshBrutalShortcutMask()
	return true
}
