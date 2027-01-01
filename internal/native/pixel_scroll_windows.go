//go:build windows

package native

import (
	"time"

	"github.com/ryandaaa/wingo/internal/model"
)

const pixelScrollTimer = 178

type pixelScrollJob struct {
	path, scope string
	last        int
	motion      model.PixelScroll
}

func (h *host) scrollScope(path string) string {
	switch path {
	case "@all-apps":
		if h.state.Panel == "All apps" && h.state.Query == "" {
			return "apps"
		}
	case "@notes":
		w := &h.state.NoteSpace
		if w.Active {
			return "notes:" + w.Filter + "\x00" + w.Query + "\x00" + w.Order + "\x00" + h.state.Panel
		}
	}
	return ""
}
func (h *host) scrollOffset(path string) (int, int, bool) {
	switch path {
	case "@all-apps", "@notes":
		for _, r := range h.frame.Scrolls {
			if r.Path == path {
				v := h.state.PanelScroll
				if path == "@notes" {
					v = h.state.NoteSpace.Scroll
				}
				return max(0, min(v, r.Limit)), r.Limit, true
			}
		}
	}
	return 0, 0, false
}
func (h *host) setPixelScroll(path string, v int) int {
	switch path {
	case "@all-apps":
		h.state.PanelScroll = v
		h.showPanelScrollIndicator()
		h.redraw(h.hwnd)
	case "@notes":
		h.state.NoteSpace.Scroll = v
		h.redraw(h.hwnd)
	}
	return v
}
func (h *host) cancelPixelScroll() {
	if h.pixelScroll.path != "" {
		h.pixelScroll = pixelScrollJob{}
		pKillTimer.Call(h.hwnd, pixelScrollTimer)
	}
}
func (h *host) queuePixelScroll(path string, wheel int) bool {
	scope := h.scrollScope(path)
	if scope == "" {
		return false
	}
	offset, limit, ok := h.scrollOffset(path)
	if !ok {
		return false
	}
	if wheel == 0 {
		return true
	}
	perNotch := 78.
	if path == "@notes" {
		perNotch = 90
	}

	running := h.pixelScroll.path != ""
	continuing := h.pixelScroll.path == path && h.pixelScroll.scope == scope && h.pixelScroll.last == offset
	now := time.Now()
	h.pixelScroll.motion.Queue(now, offset, model.WheelPixels(wheel, perNotch), limit, continuing)
	h.pixelScroll.path, h.pixelScroll.scope, h.pixelScroll.last = path, scope, offset
	if h.state.ReducedMotion {
		v, _ := h.pixelScroll.motion.Value(now, limit, true)
		h.setPixelScroll(path, v)
		h.cancelPixelScroll()
		return true
	}
	if running {
		return true
	}
	if r, _, _ := pSetTimer.Call(h.hwnd, pixelScrollTimer, 16, 0); r == 0 {
		v, _ := h.pixelScroll.motion.Value(now, limit, true)
		h.setPixelScroll(path, v)
		h.cancelPixelScroll()
	}
	return true
}
func (h *host) tickPixelScroll() {
	j := &h.pixelScroll
	if j.path == "" || h.scrollScope(j.path) != j.scope {
		h.cancelPixelScroll()
		return
	}
	offset, limit, ok := h.scrollOffset(j.path)
	if !ok || offset != j.last {
		h.cancelPixelScroll()
		return
	}
	v, active := j.motion.Value(time.Now(), limit, h.state.ReducedMotion)
	if v != offset {
		actual := h.setPixelScroll(j.path, v)
		j.last = actual
	}
	if !active {
		h.cancelPixelScroll()
	}
}

// RichEdit's documented EM_SETSCROLLPOS snaps to complete lines, so use
// native one-line advances at a short cadence instead of jumping three at once.
const noteBodyWheelTimer = 179

type noteBodyScrollJob struct {
	note               string
	remainder, pending int
	running            bool
}

func (h *host) cancelNoteBodyWheel() {
	h.noteBodyScroll = noteBodyScrollJob{}
	pKillTimer.Call(h.hwnd, noteBodyWheelTimer)
}
func (h *host) queueNoteBodyWheel(wheel int) bool {
	if h.state.ReducedMotion || h.notes.body.hwnd == 0 {
		h.cancelNoteBodyWheel()
		return false
	}
	j := &h.noteBodyScroll
	if j.note != h.state.NoteSpace.Current {
		h.cancelNoteBodyWheel()
		j.note = h.state.NoteSpace.Current
	}
	j.remainder += wheel
	j.pending = max(-24, min(24, j.pending+j.remainder/40))
	j.remainder %= 40
	if j.pending != 0 && !j.running {
		if r, _, _ := pSetTimer.Call(h.hwnd, noteBodyWheelTimer, 24, 0); r == 0 {
			h.cancelNoteBodyWheel()
			return false
		}
		j.running = true
	}
	return true
}
func (h *host) tickNoteBodyWheel() {
	j := &h.noteBodyScroll
	if !h.state.NoteSpace.Active || h.notes.body.hwnd == 0 || j.note != h.state.NoteSpace.Current {
		h.cancelNoteBodyWheel()
		return
	}
	if j.pending == 0 {
		j.running = false
		pKillTimer.Call(h.hwnd, noteBodyWheelTimer)
		return
	}
	direction := 1
	if j.pending < 0 {
		direction = -1
	}
	j.pending -= direction
	pSendNote.Call(h.notes.body.hwnd, 0x00b6, 0, uintptr(int64(direction))) // EM_LINESCROLL
	if j.pending == 0 {
		j.running = false
		pKillTimer.Call(h.hwnd, noteBodyWheelTimer)
	}
}
