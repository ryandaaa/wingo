//go:build windows && amd64

package native

import (
	"errors"
	"github.com/ryandaaa/wingo/internal/model"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf16"
	"unsafe"
)

type emojiTarget struct {
	HWND, Focus uintptr
	Identity    model.WindowIdentity
	Title       string
}

func (h *host) openEmoji() {
	s := h.state
	s.Emoji.Reset()
	s.Emoji.CanInsert = false
	s.Emoji.TargetName = ""
	h.emojiTarget = emojiTarget{}
	fg, _, _ := pForeground.Call()
	if fg == h.hwnd {
		fg = h.focusBeforeDock
	}
	if fg != 0 && fg != h.hwnd {
		id := readWindowIdentity(fg, nil)
		if id.Valid() && tileSameUser(id.PID) {
			focus := clipFocus(id.TID)
			var pid uint32
			pWindowPID.Call(focus, uintptr(unsafe.Pointer(&pid)))
			if focus != 0 && pid == id.PID {
				h.emojiTarget = emojiTarget{fg, focus, id, windowTitle(fg)}
				s.Emoji.CanInsert = true
				s.Emoji.TargetName = strings.TrimSuffix(filepath.Base(id.Path), filepath.Ext(id.Path))
			}
		}
	}
	s.Panel = "Emoji"
	s.Menu = model.ContextMenu{}
	s.SetFocus("emoji")
	s.PanelScroll = 0
}
func emojiUnicodeInput(v string) error {
	units := utf16.Encode([]rune(v))
	if len(units) == 0 || len(units) > 32 {
		return errors.New("Invalid emoji")
	}
	for _, k := range []uintptr{0x10, 0x11, 0x12, 0x5b, 0x5c} {
		if r, _, _ := pAccessAsyncKey.Call(k); int16(r) < 0 {
			return errors.New("Release modifier keys")
		}
	}
	input := make([]accessInput, 0, len(units)*2)
	for _, u := range units {
		input = append(input, accessInput{Kind: 1, Keyboard: accessKey{Scan: u, Flags: 4}}, accessInput{Kind: 1, Keyboard: accessKey{Scan: u, Flags: 6}})
	}
	n, _, _ := pAccessInput.Call(uintptr(len(input)), uintptr(unsafe.Pointer(&input[0])), unsafe.Sizeof(accessInput{}))
	if n != uintptr(len(input)) {
		if n%2 == 1 && int(n) < len(input) {
			release := input[n]
			pAccessInput.Call(1, uintptr(unsafe.Pointer(&release)), unsafe.Sizeof(accessInput{}))
		}
		return errors.New("Windows did not accept the full input")
	}
	return nil
}
func (h *host) chooseEmoji(id int) {
	s := h.state
	entry, ok := s.Emoji.Resolve(id)
	if !ok {
		return
	}
	action := "emoji:pick:" + strconv.Itoa(id)
	drawn := false
	for _, hit := range h.frame.Hits {
		if hit.Action == action {
			drawn = true
			break
		}
	}
	if !drawn {
		return
	}
	target := h.emojiTarget
	// Verify target before returning foreground and again after activation.
	if s.Emoji.CanInsert && target.HWND != 0 && target.Identity.Equal(readWindowIdentity(target.HWND, nil)) && windowTitle(target.HWND) == target.Title && tileSameUser(target.Identity.PID) {
		pSetForeground.Call(target.HWND)
		fg, _, _ := pForeground.Call()
		if fg == target.HWND && clipFocus(target.Identity.TID) == target.Focus && target.Identity.Equal(readWindowIdentity(target.HWND, nil)) && windowTitle(target.HWND) == target.Title {
			if e := emojiUnicodeInput(entry.Text); e == nil {
				s.Emoji.Remember(entry.Text)
				h.savePreferences("emoji:recent")
				s.Panel = ""
				s.Focus = ""
				h.emojiTarget = emojiTarget{}
				return
			}
			// A partially accepted sequence is not retried, to prevent duplicate insertion.
			s.Emoji.Status = "Input may be incomplete; select again if needed"
			s.Notify("Emoji", "Input not confirmed", "Check the active text field before trying again.", "shapes")
			return
		}
	}
	// No verified focused target: copy only the explicitly selected glyph.
	if e := writeClipboard(h.hwnd, entry.Text); e != nil {
		s.Emoji.Status = e.Error()
		return
	}
	s.Emoji.Remember(entry.Text)
	h.savePreferences("emoji:recent")
	s.Emoji.CanInsert = false
	s.Emoji.Status = "Copied. Press Ctrl+V"
	if s.Panel != "Emoji" {
		s.Notify("Emoji", "Copied to clipboard", "Paste the selected emoji when ready.", "shapes")
	}
}
func (h *host) emojiAction(a string) bool {
	if !h.state.IndependentDock() || !strings.HasPrefix(a, "emoji:") {
		return false
	}
	s := h.state
	if a == "emoji:panel" {
		h.openEmoji()
		return true
	}
	if s.Panel != "Emoji" {
		return true
	}
	switch a {
	case "emoji:close":
		s.Panel = ""
		s.Focus = ""
		h.emojiTarget = emojiTarget{}
	case "emoji:clear-search":
		s.Emoji.Query = ""
		s.Emoji.Cursor = 0
		s.Emoji.Scroll = 0
		s.SetFocus("emoji")
	case "emoji:clear-recent":
		s.Emoji.Recent = nil
		s.Emoji.Scroll = 0
		s.Emoji.Cursor = 0
		h.savePreferences("emoji:clear-recent")
	default:
		if v, ok := strings.CutPrefix(a, "emoji:category:"); ok {
			n, e := strconv.Atoi(v)
			if e == nil {
				s.Emoji.ChooseCategory(n)
				s.SetFocus("emoji")
			}
		}
		if v, ok := strings.CutPrefix(a, "emoji:pick:"); ok {
			n, e := strconv.Atoi(v)
			if e == nil {
				h.chooseEmoji(n)
			}
		}
	}
	return true
}
func (h *host) emojiKey(key uintptr) bool {
	s := h.state
	if s.Panel != "Emoji" || len(s.Menu.Items) > 0 {
		return false
	}
	for _, k := range []uintptr{0x11, 0x12, 0x5b, 0x5c} {
		if r, _, _ := pAccessAsyncKey.Call(k); int16(r) < 0 {
			return false
		}
	}
	cols, rows := 0, 0
	firstY := -1.
	n := 0
	for _, hit := range h.frame.Hits {
		if strings.HasPrefix(hit.Action, "emoji:pick:") {
			n++
			if firstY < 0 {
				firstY = hit.Rect.Y
			}
			if hit.Rect.Y == firstY {
				cols++
			}
		}
	}
	cols = max(1, cols)
	rows = max(1, (n+cols-1)/cols)
	switch key {
	case 0x0d:
		if id, ok := s.Emoji.Selected(); ok {
			h.chooseEmoji(id)
		}
		return true
	case 0x26:
		s.Emoji.Step(-cols, cols, rows)
		return true
	case 0x28:
		s.Emoji.Step(cols, cols, rows)
		return true
	case 0x25, 0x27:
		if s.Focus == "emoji" {
			return false
		}
		d := 1
		if key == 0x25 {
			d = -1
		}
		s.Emoji.Step(d, cols, rows)
		return true
	case 0x09:
		if s.Focus == "emoji" {
			s.Focus = ""
		} else {
			s.SetFocus("emoji")
		}
		return true
	case 0x1b:
		s.Panel = ""
		s.Focus = ""
		h.emojiTarget = emojiTarget{}
		return true
	}
	return false
}
