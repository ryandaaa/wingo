//go:build windows

package native

import (
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"
)

const noteFindTimer = 177
const emFindTextExW = 0x047c

type richFindRequest struct {
	Range richRange
	Text  *uint16
	Found richRange
}

func (r richNoteBody) findRange(query string, start, end int32, forward bool) (richRange, bool) {
	if r.hwnd == 0 || query == "" || len([]rune(query)) > 256 {
		return richRange{}, false
	}
	if forward && end != -1 && end < start || !forward && end > start {
		return richRange{}, false
	}
	text, e := windows.UTF16PtrFromString(query)
	if e != nil {
		return richRange{}, false
	}
	q := richFindRequest{Range: richRange{start, end}, Text: text, Found: richRange{-1, -1}}
	flags := uintptr(0)
	if forward {
		flags = 1
	}
	result, _, _ := pSendNote.Call(r.hwnd, emFindTextExW, flags, uintptr(unsafe.Pointer(&q)))
	runtime.KeepAlive(text)
	if int32(result) < 0 || q.Found.A != int32(result) || q.Found.A < 0 || q.Found.B <= q.Found.A {
		return richRange{}, false
	}
	return q.Found, true
}
func (r richNoteBody) findLength() int32 {
	req := richGetLength{Flags: 2 | 8, CodePage: 1200}
	n, _, _ := pSendNote.Call(r.hwnd, emGetTextLengthEx, uintptr(unsafe.Pointer(&req)), 0)
	if n > 1<<20 {
		return 0
	}
	return int32(n)
}
func (h *host) ensureNoteFind() {
	w, n := &h.state.NoteSpace, &h.notes
	if !w.Active || !w.Ready || !w.FindOpen || w.Current == "" {
		if n.findPendingNote != "" {
			pKillTimer.Call(h.hwnd, noteFindTimer)
			n.findPendingNote = ""
			n.findPendingQuery = ""
		}
		return
	}
	if n.findPendingNote == w.Current && n.findPendingQuery == w.FindQuery {
		return
	}
	pKillTimer.Call(h.hwnd, noteFindTimer)
	n.findPendingNote, n.findPendingQuery = w.Current, w.FindQuery
	if w.FindQuery == "" {
		w.FindStatus = ""
		return
	}
	if len([]rune(w.FindQuery)) > 256 {
		w.FindStatus = "Find text too long"
		return
	}
	if timer, _, _ := pSetTimer.Call(h.hwnd, noteFindTimer, 150, 0); timer == 0 {
		w.FindStatus = "Press Enter to find"
	}
}
func (h *host) noteFindTick() {
	pKillTimer.Call(h.hwnd, noteFindTimer)
	w := &h.state.NoteSpace
	if !w.FindOpen || h.notes.findPendingNote != w.Current || h.notes.findPendingQuery != w.FindQuery {
		return
	}
	h.runNoteFind(true, true)
}
func (h *host) runNoteFind(forward, live bool) {
	w, n := &h.state.NoteSpace, &h.notes
	if !w.FindOpen || !w.Ready || h.notes.body.hwnd == 0 {
		return
	}
	pKillTimer.Call(h.hwnd, noteFindTimer)
	n.findPendingNote, n.findPendingQuery = w.Current, w.FindQuery
	query := w.FindQuery
	if query == "" {
		w.FindStatus = ""
		h.redraw(h.hwnd)
		return
	}
	if len([]rune(query)) > 256 {
		w.FindStatus = "Find text too long"
		h.redraw(h.hwnd)
		return
	}
	length := n.body.findLength()
	if length < 1 {
		w.FindStatus = "No match"
		h.redraw(h.hwnd)
		return
	}
	sel := n.body.selection()
	same := n.findLastNote == w.Current && n.findLastQuery == query
	start := max(int32(0), min(length, sel.A))
	if forward && same && !live {
		start = max(int32(0), min(length, sel.B))
	}
	if !forward && same && start > 0 {
		start--
	}
	var found richRange
	var ok, wrapped bool
	if forward {
		found, ok = n.body.findRange(query, start, -1, true)
		if !ok && start > 0 {
			found, ok = n.body.findRange(query, 0, start, true)
			wrapped = ok
		}
	} else {
		found, ok = n.body.findRange(query, start, 0, false)
		if !ok && start < length {
			found, ok = n.body.findRange(query, length, start, false)
			wrapped = ok
		}
	}
	n.findLastNote, n.findLastQuery = w.Current, query
	if ok && found.B <= length {
		n.body.selectRange(found)
		pSendNote.Call(n.body.hwnd, 0x00b7, 0, 0) // EM_SCROLLCARET; no content changes
		w.FindStatus = "Match"
		if wrapped {
			w.FindStatus = "Wrapped"
		}
	} else {
		w.FindStatus = "No match"
	}
	h.redraw(h.hwnd)
}
func (h *host) noteFindAction(cmd string) bool {
	w := &h.state.NoteSpace
	switch cmd {
	case "find-open":
		if !w.Ready || w.Current == "" {
			return true
		}
		w.FindOpen = true
		w.ImageExpanded = false
		h.state.Panel = ""
		h.state.SetFocus("notes-find")
		h.state.SelectAll()
		pNoteFocus.Call(h.hwnd)
		h.redraw(h.hwnd)
	case "find-close":
		w.FindOpen = false
		w.FindStatus = ""
		pKillTimer.Call(h.hwnd, noteFindTimer)
		h.notes.findPendingNote = ""
		h.state.SetFocus("")
		if h.notes.body.hwnd != 0 {
			pNoteFocus.Call(h.notes.body.hwnd)
		}
		h.redraw(h.hwnd)
	case "find-next":
		h.runNoteFind(true, false)
	case "find-prev":
		h.runNoteFind(false, false)
	default:
		return false
	}
	return true
}
