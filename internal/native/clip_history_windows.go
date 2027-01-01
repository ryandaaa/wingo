//go:build windows

package native

import (
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
	"image"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"
	"unsafe"
)

var pAddClipListener = user32.NewProc("AddClipboardFormatListener")
var pRemoveClipListener = user32.NewProc("RemoveClipboardFormatListener")
var pClipSequence = user32.NewProc("GetClipboardSequenceNumber")
var pRegisterClipFormat = user32.NewProc("RegisterClipboardFormatW")
var pClipAvailable = user32.NewProc("IsClipboardFormatAvailable")

func markerID(name string) uintptr {
	v, _ := windows.UTF16PtrFromString(name)
	id, _, _ := pRegisterClipFormat.Call(uintptr(unsafe.Pointer(v)))
	return id
}

// Called only for an explicitly enabled session. Respect recognized Windows
// history-exclusion markers and reject oversized or malformed payloads.
func readClipForHistory(hwnd uintptr) (string, *image.RGBA, bool) {
	if r, _, _ := pOpenClip.Call(hwnd); r == 0 {
		return "", nil, false
	}
	defer pCloseClip.Call()
	if marker := markerID("ExcludeClipboardContentFromMonitorProcessing"); marker == 0 {
		return "", nil, false
	} else if ok, _, _ := pClipAvailable.Call(marker); ok != 0 {
		return "", nil, false
	}
	if marker := markerID("CanIncludeInClipboardHistory"); marker == 0 {
		return "", nil, false
	} else if ok, _, _ := pClipAvailable.Call(marker); ok != 0 {
		h, _, _ := pGetClip.Call(marker)
		if h == 0 {
			return "", nil, false
		}
		size, _, _ := pGlobalSize.Call(h)
		if size < 4 {
			return "", nil, false
		}
		ptr, _, _ := pGlobalLock.Call(h)
		if ptr == 0 {
			return "", nil, false
		}
		value := *(*uint32)(unsafe.Pointer(ptr))
		pGlobalUnlock.Call(h)
		if value != 1 {
			return "", nil, false
		}
	}
	if h, _, _ := pGetClip.Call(13); h != 0 {
		size, _, _ := pGlobalSize.Call(h)
		if size >= 2 && size <= 2*model.ClipMaxBytes+2 {
			ptr, _, _ := pGlobalLock.Call(h)
			if ptr != 0 {
				raw := unsafe.Slice((*uint16)(unsafe.Pointer(ptr)), int(size)/2)
				n := 0
				for n < len(raw) && raw[n] != 0 {
					n++
				}
				v := string(utf16.Decode(raw[:n]))
				pGlobalUnlock.Call(h)
				if strings.TrimSpace(v) != "" && len(v) <= model.ClipMaxBytes {
					return v, nil, true
				}
			}
		}
	}
	for _, format := range []uintptr{17, 8} {
		if ok, _, _ := pClipAvailable.Call(format); ok == 0 {
			continue
		}
		h, _, _ := pGetClip.Call(format)
		if h == 0 {
			continue
		}
		size, _, _ := pGlobalSize.Call(h)
		if size < 40 || size > model.ClipImageBudget+256 {
			continue
		}
		ptr, _, _ := pGlobalLock.Call(h)
		if ptr == 0 {
			continue
		}
		im, e := model.DecodeClipboardDIB(unsafe.Slice((*byte)(unsafe.Pointer(ptr)), int(size)))
		pGlobalUnlock.Call(h)
		if e == nil {
			return "", im, true
		}
	}
	return "", nil, false
}

type clipLoad struct {
	generation uint64
	sequence   uintptr
	text       string
	im         *image.RGBA
	ok         bool
}

func (h *host) recordClip(explicit bool) {
	if !h.state.ClipHistory.Active {
		return
	}
	seq, _, _ := pClipSequence.Call()
	if !explicit && seq == h.clipSeq {
		return
	}
	if h.clipBusy {
		h.clipPending = true
		return
	}
	h.clipSeq = seq
	h.clipBusy = true
	if h.clipResults == nil {
		h.clipResults = make(chan clipLoad, 1)
	}
	gen, ch, hwnd := h.clipGeneration, h.clipResults, h.hwnd
	go func() {
		before, _, _ := pClipSequence.Call()
		text, im, ok := readClipForHistory(0)
		after, _, _ := pClipSequence.Call()
		ch <- clipLoad{generation: gen, sequence: after, text: text, im: im, ok: ok && before == after && before == seq}
		pPostMessage.Call(hwnd, 0x8046, 0, 0)
	}()
}
func (h *host) finishClipLoad() {
	select {
	case v := <-h.clipResults:
		h.clipBusy = false
		if h.state.ClipHistory.Active && v.generation == h.clipGeneration && v.ok {
			if v.im != nil {
				h.state.ClipHistory.AddImage(v.im, time.Now())
			} else {
				h.state.ClipHistory.Add(v.text, time.Now())
			}
		}
		if h.clipPending {
			h.clipPending = false
			h.recordClip(true)
		} else if h.state.ClipHistory.Active && v.sequence != h.clipSeq {
			h.recordClip(false)
		}
	default:
	}
}
func (h *host) stopClip() {
	if h.clipListening {
		pRemoveClipListener.Call(h.hwnd)
		h.clipListening = false
	}
	h.clipGeneration++
	h.clipPending = false
	h.state.ClipHistory.Stop()
}
func (h *host) clipAction(a string) bool {
	if h.state.Window != "Clipboard" || !strings.HasPrefix(a, "clip:") {
		return false
	}
	switch a {
	case "clip:start":
		if h.clipListening {
			return true
		}
		if ok, _, _ := pAddClipListener.Call(h.hwnd); ok == 0 {
			h.state.Status = "Clipboard session listener unavailable"
			return true
		}
		h.clipListening = true
		h.clipGeneration++
		h.state.ClipHistory.Start()
		h.clipSeq, _, _ = pClipSequence.Call()
		h.state.Status = ""
	case "clip:close":
		h.stopClip()
		if h.state.IndependentWindow() {
			pPostMessage.Call(h.hwnd, 0x0010, 0, 0)
		} else {
			h.state.Window = ""
		}
	case "clip:clear":
		h.state.ClipHistory.ConfirmClear = true
	case "clip:clear-confirm":
		h.state.ClipHistory.ClearRecent()
	case "clip:clear-cancel":
		h.state.ClipHistory.ConfirmClear = false
	case "clip:clear-search":
		h.state.ClipHistory.Query = ""
		h.state.ClipHistory.Scroll = 0
	case "clip:up":
		h.state.ClipHistory.Step(-1)
	case "clip:down":
		h.state.ClipHistory.Step(1)
	case "clip:paste":
		if v, ok := h.state.ClipHistory.SelectedEntry(); ok {
			h.applyClipEntry(v, true)
		}
	case "clip:stop":
		h.stopClip()
		h.state.Focus = ""
		h.state.Status = ""
	case "clip:current":
		h.recordClip(true)
	default:
		if !h.state.ClipHistory.Active {
			return true
		}
		op, id, ok := strings.Cut(strings.TrimPrefix(a, "clip:"), ":")
		if !ok {
			return true
		}
		n, e := strconv.ParseUint(id, 10, 64)
		if e != nil {
			return true
		}
		switch op {
		case "pin":
			h.state.ClipHistory.Pin(n)
		case "remove":
			h.state.ClipHistory.Remove(n)
		case "select":
			h.state.ClipHistory.Select(n)
		case "copy":
			if v, ok := h.state.ClipHistory.Find(n); ok {
				h.applyClipEntry(v, false)
			}
		case "paste":
			if v, ok := h.state.ClipHistory.Find(n); ok {
				h.applyClipEntry(v, true)
			}
		}
	}
	return true
}

type clipGUIInfo struct {
	Size, Flags                                        uint32
	Active, Focus, Capture, MenuOwner, MoveSize, Caret uintptr
	CaretRect                                          rect
}

var pClipGUIInfo = user32.NewProc("GetGUIThreadInfo")

func clipFocus(tid uint32) uintptr {
	v := clipGUIInfo{Size: uint32(unsafe.Sizeof(clipGUIInfo{}))}
	if n, _, _ := pClipGUIInfo.Call(uintptr(tid), uintptr(unsafe.Pointer(&v))); n == 0 {
		return 0
	}
	return v.Focus
}
func (h *host) rememberClipTarget() {
	w, _, _ := pForeground.Call()
	id := readWindowIdentity(w, nil)
	if !id.Valid() || id.PID == uint32(os.Getpid()) {
		return
	}
	var token windows.Token
	ph, e := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, id.PID)
	if e != nil {
		return
	}
	defer windows.CloseHandle(ph)
	if windows.OpenProcessToken(ph, windows.TOKEN_QUERY, &token) != nil {
		return
	}
	defer token.Close()
	owner, e1 := token.GetTokenUser()
	self, e2 := windows.GetCurrentProcessToken().GetTokenUser()
	if e1 != nil || e2 != nil || !owner.User.Sid.Equals(self.User.Sid) {
		return
	}
	focus := clipFocus(id.TID)
	if focus == 0 {
		return
	}
	var pid uint32
	pWindowPID.Call(focus, uintptr(unsafe.Pointer(&pid)))
	if pid != id.PID {
		return
	}
	h.clipTargetHWND = w
	h.clipTargetIdentity = id
	h.clipTargetTitle = windowTitle(w)
	h.clipFocusHWND = focus
	h.state.ClipHistory.PasteTarget = true
}
func (h *host) applyClipEntry(v model.ClipEntry, paste bool) {
	var err error
	if v.Image != nil {
		err = writeImageClipboard(h.hwnd, v.Image)
	} else {
		err = writeClipboard(h.hwnd, v.Text)
	}
	if err != nil {
		h.state.Status = err.Error()
		return
	}
	h.clipSeq, _, _ = pClipSequence.Call()
	h.state.Status = "Copied to clipboard"
	if !paste {
		return
	}
	hwnd := h.clipTargetHWND
	id := h.clipTargetIdentity
	if hwnd == 0 || !h.state.ClipHistory.PasteTarget || !id.Equal(readWindowIdentity(hwnd, nil)) || windowTitle(hwnd) != h.clipTargetTitle {
		h.state.Status = "Copied. Press Ctrl+V"
		return
	}
	pShow.Call(h.hwnd, 0)
	pSetForeground.Call(hwnd)
	fg, _, _ := pForeground.Call()
	if fg != hwnd || clipFocus(id.TID) != h.clipFocusHWND || !id.Equal(readWindowIdentity(hwnd, nil)) {
		pShow.Call(h.hwnd, 5)
		h.state.Status = "Copied. Press Ctrl+V"
		return
	}
	// Do not inject into a different target, or synthesize while user modifiers are held.
	if err = sendClipPasteChord(); err != nil {
		pShow.Call(h.hwnd, 5)
		h.state.Status = "Copied. Press Ctrl+V"
		return
	}
	h.stopClip()
	h.state.Status = "Paste shortcut sent"
	pPostMessage.Call(h.hwnd, 0x0010, 0, 0)
}

var pRoundRegion = gdi32.NewProc("CreateRoundRectRgn")
var pSetOwnRegion = user32.NewProc("SetWindowRgn")

func (h *host) roundOwnPopup(radius int) {
	var q rect
	if n, _, _ := pWindowRect.Call(h.hwnd, uintptr(unsafe.Pointer(&q))); n == 0 {
		return
	}
	dpi := uintptr(96)
	if pDPI.Find() == nil {
		if d, _, _ := pDPI.Call(h.hwnd); d > 0 {
			dpi = d
		}
	}
	rr := uintptr(radius*2) * dpi / 96
	region, _, _ := pRoundRegion.Call(0, 0, uintptr(q.R-q.L+1), uintptr(q.B-q.T+1), rr, rr)
	if region == 0 {
		return
	}
	if ok, _, _ := pSetOwnRegion.Call(h.hwnd, region, 1); ok == 0 {
		pDeleteObject.Call(region)
	}
}

var _ = fmt.Sprint
