//go:build windows

package native

import (
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
	"github.com/ryandaaa/wingo/internal/ui"
	"golang.org/x/sys/windows"
	"math"
	"path/filepath"
	"strconv"
	"strings"
	"unsafe"
)

var pSendNote = user32.NewProc("SendMessageW")
var pSetNoteText = user32.NewProc("SetWindowTextW")
var pGetNoteText = user32.NewProc("GetWindowTextW")
var pGetNoteLength = user32.NewProc("GetWindowTextLengthW")
var pNoteFocus = user32.NewProc("SetFocus")
var pNoteMessage = user32.NewProc("MessageBoxW")
var pNoteSetTextColor = gdi32.NewProc("SetTextColor")
var pNoteSetBkColor = gdi32.NewProc("SetBkColor")
var pNoteBrush = gdi32.NewProc("CreateSolidBrush")
var pNoteDelete = gdi32.NewProc("DeleteObject")
var pNoteFont = gdi32.NewProc("CreateFontW")

type noteEditor struct {
	hwnd, font, brush uintptr
	dpi               uintptr
	dark, updating    bool
}

func (h *host) createNoteEditor() error {
	class, _ := windows.UTF16PtrFromString("EDIT")
	// Native multiline edit control supplies selection, IME, clipboard, and undo.
	style := uintptr(0x40000000 | 0x10000000 | 0x00200000 | 0x00000004 | 0x00000040 | 0x00001000)
	id, _, e := pCreate.Call(0, uintptr(unsafe.Pointer(class)), 0, style, 0, 0, 1, 1, h.hwnd, 101, 0, 0)
	if id == 0 {
		return fmt.Errorf("Create EDIT: %w", e)
	}
	h.note.hwnd = id
	pSendNote.Call(id, 0x00C5, model.MaxNoteBytes, 0)
	pSendNote.Call(id, 0x00D3, 3, 0x00030003)
	h.noteSetText()
	h.layoutNoteEditor()
	pNoteFocus.Call(id)
	return nil
}
func (h *host) noteSetText() {
	if h.note.hwnd == 0 {
		return
	}
	h.note.updating = true
	v, _ := windows.UTF16PtrFromString(strings.ReplaceAll(h.state.Note.Text, "\n", "\r\n"))
	pSetNoteText.Call(h.note.hwnd, uintptr(unsafe.Pointer(v)))
	pSendNote.Call(h.note.hwnd, 0x00CD, 0, 0) // empty undo buffer
	pSendNote.Call(h.note.hwnd, 0x00B9, 0, 0)
	h.note.updating = false
}
func (h *host) noteReadText() {
	if h.note.hwnd == 0 || h.note.updating {
		return
	}
	n, _, _ := pGetNoteLength.Call(h.note.hwnd)
	if n > model.MaxNoteBytes {
		return
	}
	b := make([]uint16, int(n)+1)
	pGetNoteText.Call(h.note.hwnd, uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)))
	t := strings.ReplaceAll(windows.UTF16ToString(b), "\r\n", "\n")
	if t != h.state.Note.Text {
		h.state.Note.Text = t
		h.state.Note.Dirty = true
	}
}
func (h *host) layoutNoteEditor() {
	if h.note.hwnd == 0 {
		return
	}
	var r rect
	pClient.Call(h.hwnd, uintptr(unsafe.Pointer(&r)))
	dpi := uintptr(96)
	if pDPI.Find() == nil {
		if v, _, _ := pDPI.Call(h.hwnd); v > 0 {
			dpi = v
		}
	}
	scale := float64(dpi) / 96
	a := ui.NoteEditorRect(float64(r.R)/scale, float64(r.B)/scale)
	px := func(v float64) uintptr { return uintptr(math.Round(v * scale)) }
	pSetWindowPos.Call(h.note.hwnd, 0, px(a.X), px(a.Y), px(a.W), px(a.H), 0x0014)
	if h.note.dpi != dpi || h.note.font == 0 {
		name, _ := windows.UTF16PtrFromString("Segoe UI")
		font, _, _ := pNoteFont.Call(uintptr(int64(-math.Round(17*scale))), 0, 0, 0, 400, 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(name)))
		if font != 0 {
			pSendNote.Call(h.note.hwnd, 0x0030, font, 1)
			if h.note.font != 0 {
				pNoteDelete.Call(h.note.font)
			}
			h.note.font = font
			h.note.dpi = dpi
		}
	}
}
func noteColor(hex string) uintptr {
	v, _ := strconv.ParseUint(strings.TrimPrefix(hex, "#"), 16, 32)
	return uintptr((v>>16)&255 | v&0xff00 | (v&255)<<16)
}
func (h *host) noteColors(hdc uintptr) uintptr {
	p := ui.Theme(h.state)
	if h.note.brush == 0 || h.note.dark != h.state.Dark {
		if h.note.brush != 0 {
			pNoteDelete.Call(h.note.brush)
		}
		h.note.brush, _, _ = pNoteBrush.Call(noteColor(p.Paper))
		h.note.dark = h.state.Dark
	}
	pNoteSetTextColor.Call(hdc, noteColor(p.Ink))
	pNoteSetBkColor.Call(hdc, noteColor(p.Paper))
	return h.note.brush
}
func (h *host) closeNoteEditor() {
	for _, v := range []uintptr{h.note.font, h.note.brush} {
		if v != 0 {
			pNoteDelete.Call(v)
		}
	}
}
func (h *host) confirmDiscardNote() bool {
	h.noteReadText()
	if !h.state.Note.Dirty {
		return true
	}
	text, _ := windows.UTF16PtrFromString("Discard unsaved changes? Choose No to keep editing.")
	title, _ := windows.UTF16PtrFromString(model.InternalAppTitle("Notes"))
	result, _, _ := pNoteMessage.Call(h.hwnd, uintptr(unsafe.Pointer(text)), uintptr(unsafe.Pointer(title)), 0x00000124)
	return result == 6
}
func (h *host) noteAction(a string) bool {
	if a == "note:open-selected" {
		p := h.state.Explorer.Tab().Current.Selected
		switch strings.ToLower(filepath.Ext(p)) {
		case ".txt", ".md", ".log", ".ini", ".csv", ".json", ".xml":
			h.launchSurface("note", p)
		}
		return true
	}
	if h.state.Window != "Notes" {
		return false
	}
	switch a {
	case "note:new":
		if h.confirmDiscardNote() {
			h.state.Note = model.EmptyNote()
			h.noteSetText()
			h.state.Status = ""
		}
	case "note:open":
		if !h.confirmDiscardNote() {
			return true
		}
		p, e := chooseFile(h.hwnd, "Text files\x00*.txt;*.md;*.log;*.ini;*.csv;*.json;*.xml\x00All files\x00*.*", "Open text file", "", "", false)
		if e != nil {
			h.state.Status = e.Error()
		} else if p != "" {
			n, e := model.OpenNote(p)
			if e != nil {
				h.state.Status = e.Error()
			} else {
				h.state.Note = n
				h.noteSetText()
				h.state.Status = ""
			}
		}
	case "note:save":
		h.noteReadText()
		p, e := chooseFile(h.hwnd, "Text files\x00*.txt\x00All files\x00*.*", "Save a copy", "txt", h.state.Note.Path, true)
		if e != nil {
			h.state.Status = e.Error()
		} else if p != "" {
			if e = h.state.Note.SaveAs(p); e != nil {
				h.state.Status = e.Error()
			} else {
				h.state.Status = "Saved"
				h.state.Notify("Notes", "Note saved", "Your note was exported.", "file-text")
				pSendNote.Call(h.note.hwnd, 0x00B9, 0, 0)
			}
		}
	default:
		return false
	}
	if h.note.hwnd != 0 {
		pNoteFocus.Call(h.note.hwnd)
	}
	h.redraw(h.hwnd)
	return true
}
func (h *host) noteKey(m msg) bool {
	if h.note.hwnd == 0 || m.HWND != h.note.hwnd || m.Message != 0x0100 {
		return false
	}
	ctrl, _, _ := pGetKey.Call(0x11)
	if int16(ctrl) >= 0 {
		return false
	}
	switch m.WParam {
	case 'A':
		pSendNote.Call(h.note.hwnd, 0x00B1, 0, ^uintptr(0))
		return true
	case 'N':
		return h.noteAction("note:new")
	case 'O':
		return h.noteAction("note:open")
	case 'S':
		return h.noteAction("note:save")
	}
	return false
}
