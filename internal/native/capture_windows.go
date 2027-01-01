//go:build windows

package native

import (
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
	"image"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var pBitBlt = gdi32.NewProc("BitBlt")

func captureScreen(area rect) (*image.RGBA, error) {
	w, h := int(area.R-area.L), int(area.B-area.T)
	if !model.ValidCaptureSize(w, h) {
		return nil, fmt.Errorf("Monitor resolution exceeds capture limit")
	}
	dc, _, _ := pGetDC.Call(0)
	if dc == 0 {
		return nil, fmt.Errorf("Desktop capture unavailable")
	}
	defer pReleaseDC.Call(0, dc)
	mem, _, _ := pCreateDC.Call(dc)
	if mem == 0 {
		return nil, fmt.Errorf("Could not allocate capture context")
	}
	defer pDeleteDC.Call(mem)
	info := bitmapHeader{Size: 40, Width: int32(w), Height: -int32(h), Planes: 1, Bits: 32}
	var ptr uintptr
	bitmap, _, _ := pCreateDIB.Call(mem, uintptr(unsafe.Pointer(&info)), 0, uintptr(unsafe.Pointer(&ptr)), 0, 0)
	if bitmap == 0 || ptr == 0 {
		return nil, fmt.Errorf("Could not allocate monitor bitmap")
	}
	defer pDeleteObject.Call(bitmap)
	prev, _, _ := pSelectObject.Call(mem, bitmap)
	if prev == 0 || prev == ^uintptr(0) {
		return nil, fmt.Errorf("Capture bitmap unavailable")
	}
	defer pSelectObject.Call(mem, prev)
	if r, _, _ := pBitBlt.Call(mem, 0, 0, uintptr(w), uintptr(h), dc, uintptr(int64(area.L)), uintptr(int64(area.T)), 0x40CC0020); r == 0 {
		return nil, fmt.Errorf("Windows refused desktop capture")
	}
	raw := unsafe.Slice((*byte)(unsafe.Pointer(ptr)), w*h*4)
	im := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < len(raw); i += 4 {
		im.Pix[i] = raw[i+2]
		im.Pix[i+1] = raw[i+1]
		im.Pix[i+2] = raw[i]
		im.Pix[i+3] = 255
	}
	return im, nil
}
func (h *host) initCapture() {
	h.captureMonitors = listMonitors()
	h.state.Capture.Monitors = nil
	for i, m := range h.captureMonitors {
		r := m.Info.Monitor
		name := fmt.Sprintf("Monitor %d", i+1)
		if m.Info.Flags&1 != 0 {
			name += " (primary)"
		}
		h.state.Capture.Monitors = append(h.state.Capture.Monitors, model.CaptureMonitor{ID: m.Device, Name: name, Width: int(r.R - r.L), Height: int(r.B - r.T)})
	}
	h.state.Capture.Active = max(0, min(h.state.Capture.Active, len(h.captureMonitors)-1))
}
func (h *host) captureAction(a string) bool {
	if h.state.Window != "Capture" {
		return false
	}
	v := &h.state.Capture
	if v.Countdown > 0 && a != "capture:cancel" {
		return true
	}
	if h.recordAction(a) {
		return true
	}
	if v.Recording.Active {
		return true
	}
	switch a {
	case "capture:prev":
		v.Active = max(0, v.Active-1)
	case "capture:next":
		v.Active = min(max(0, len(v.Monitors)-1), v.Active+1)
	case "capture:take":
		v.Recording.ResetResult()
		if v.Toast {
			h.leaveCaptureToast()
		}
		if v.Busy {
			return true
		}
		target, ok := v.SelectedMonitor()
		if !ok {
			return true
		}
		h.captureChoice = target.ID
		v.Busy = true
		h.captureConfirm = false
		v.Image = nil
		v.Windows = nil
		v.Selection = image.Rectangle{}
		v.Confirmed = false
		v.Copied = false
		v.Saved = false
		v.Error = ""
		pShow.Call(h.hwnd, 0)
		delay := uintptr(350)
		if h.captureDirectStart {
			delay = 10
			h.captureDirectStart = false
		}
		if n, _, _ := pSetTimer.Call(h.hwnd, 7, delay, 0); n == 0 {
			v.Busy = false
			v.Error = "Capture timer unavailable"
			if h.state.IndependentWindow() {
				h.captureFailure(v.Error)
			} else {
				pShow.Call(h.hwnd, 5)
			}
		}
	case "capture:confirm":
		if !v.Overlay || v.Countdown > 0 || v.Mode != "Screen" && v.Selection.Empty() {
			return true
		}
		v.TimerMenu = false
		if v.Recording.Mode && !h.chooseRecordingDestination() {
			return true
		}
		h.captureConfirm = true
		if v.Delay > 0 {
			v.Countdown = v.Delay
			if n, _, _ := pSetTimer.Call(h.hwnd, 14, 1000, 0); n == 0 {
				v.Countdown = 0
				h.captureConfirm = false
				v.Error = "Countdown timer unavailable"
			}
		} else {
			h.captureCommit()
		}
	case "capture:timer":
		v.TimerMenu = !v.TimerMenu
	case "capture:cancel":
		h.captureCancel()
	case "capture:toast-close":
		if v.Toast {
			pKillTimer.Call(h.hwnd, 21)
			pPostMessage.Call(h.hwnd, 0x0010, 0, 0)
			return true
		}
		v.Image = nil
		v.Confirmed = false
	case "capture:reset":
		v.Selection = image.Rectangle{}
	case "capture:copy":
		if v.Image != nil && v.Confirmed {
			if e := writeImageClipboard(h.hwnd, v.Crop()); e != nil {
				h.state.Status = e.Error()
			} else {
				h.state.Status = "Screenshot copied"
				v.Copied = true
				h.resetCaptureToastDeadline(2 * time.Second)
			}
		}
	case "capture:save":
		if v.Image != nil && v.Confirmed {
			h.captureToastBusy = true
			dst, e := chooseFile(h.hwnd, "PNG image\x00*.png", "Save screenshot as new PNG", "png", "Screenshot.png", true)
			h.captureToastBusy = false
			h.resetCaptureToastDeadline(6 * time.Second)
			if e != nil {
				h.state.Status = e.Error()
			} else if dst != "" {
				if e = model.SaveCapturePNG(v.Crop(), dst); e != nil {
					h.state.Status = e.Error()
				} else {
					h.state.Status = "Screenshot saved"
					v.Saved = true
					h.resetCaptureToastDeadline(2 * time.Second)
				}
			}
		}
	default:
		if mode, ok := strings.CutPrefix(a, "capture:mode:"); ok {
			v.SetMode(mode)
			return true
		}
		if d, ok := strings.CutPrefix(a, "capture:delay:"); ok {
			n, _ := strconv.Atoi(d)
			if n == 0 || n == 3 || n == 5 || n == 10 {
				v.Delay = n
			}
			v.TimerMenu = false
			return true
		}
		return false
	}
	return true
}
func (h *host) performCapture() {
	pKillTimer.Call(h.hwnd, 7)
	v := &h.state.Capture
	found := false
	for _, m := range listMonitors() {
		if m.Device == h.captureChoice {
			found = true
			if h.captureConfirm && v.Mode != "Screen" && m.Info.Monitor != h.captureArea {
				v.Error = "Monitor arrangement changed; capture again"
				break
			}
			if h.captureConfirm && v.Mode == "Window" && !h.validateCaptureWindow() {
				v.Error = "Selected window changed; capture again"
				break
			}
			im, e := captureScreen(m.Info.Monitor)
			if e != nil {
				v.Error = e.Error()
				h.state.Status = v.Error
			} else {
				if h.captureConfirm {
					sel := v.Selection
					if v.Mode == "Screen" {
						sel = im.Bounds()
					}
					sel = sel.Intersect(im.Bounds())
					if sel.Empty() {
						v.Error = "Selection no longer available"
					} else {
						crop := image.NewRGBA(image.Rect(0, 0, sel.Dx(), sel.Dy()))
						for yy := 0; yy < sel.Dy(); yy++ {
							copy(crop.Pix[yy*crop.Stride:yy*crop.Stride+sel.Dx()*4], im.Pix[im.PixOffset(sel.Min.X, sel.Min.Y+yy):im.PixOffset(sel.Min.X, sel.Min.Y+yy)+sel.Dx()*4])
						}
						v.SetImage(crop)
						v.Confirmed = true
					}
				} else {
					v.SetImage(im)
					h.captureArea = m.Info.Monitor
					if v.Mode == "" {
						v.Mode = "Region"
					}
					v.Windows = readCaptureWindows(h.hwnd, h.captureArea)
					v.SetMode(v.Mode)
					v.Confirmed = false
					h.enterCaptureOverlay()
				}
				h.state.Status = ""
			}
			break
		}
	}
	if !found {
		v.Error = "Selected monitor unavailable"
		h.state.Status = v.Error
	}
	v.Busy = false
	if v.Image == nil && v.Error == "" {
		v.Error = "Selected monitor unavailable"
	}
	if h.captureConfirm {
		h.captureConfirm = false
		if v.Error != "" || !v.Confirmed {
			if h.state.IndependentWindow() {
				h.captureFailure(v.Error)
				return
			}
			h.leaveCaptureOverlay()
			v.Image = nil
			v.Selection = image.Rectangle{}
			v.Confirmed = false
			h.state.Status = v.Error
		} else if h.state.IndependentWindow() {
			h.finishCaptureToast()
			return
		} else {
			h.leaveCaptureOverlay()
		}
	}
	if v.Error != "" && h.state.IndependentWindow() {
		h.captureFailure(v.Error)
		return
	}
	h.initCapture()
	h.redraw(h.hwnd)
	pShow.Call(h.hwnd, 5)
	pSetForeground.Call(h.hwnd)
	pUpdate.Call(h.hwnd)
}
func (h *host) capturePoint(x, y float64) (image.Point, bool) {
	v := &h.state.Capture
	if v.Image == nil {
		return image.Point{}, false
	}
	for _, hit := range h.frame.Hits {
		if hit.Action == "capture:canvas" {
			return model.ImagePoint(hit.Rect, v.Image.Bounds(), x/h.frame.Scale, y/h.frame.Scale), true
		}
	}
	return image.Point{}, false
}
func (h *host) beginCaptureDrag(x, y float64) bool {
	if h.state.Window != "Capture" {
		return false
	}
	act := h.frame.HitAt(x, y)
	if act != "capture:canvas" && act != "capture:move" && !strings.HasPrefix(act, "capture:handle:") {
		return false
	}
	if h.state.Capture.Overlay && h.state.Capture.Countdown > 0 {
		return true
	}
	p, ok := h.capturePoint(x, y)
	if !ok {
		return false
	}
	v := &h.state.Capture
	if v.Overlay && v.Mode == "Window" {
		v.WindowAt(p)
		h.redraw(h.hwnd)
		return true
	}
	if v.Overlay && v.Mode == "Screen" {
		return true
	}
	h.captureDragging = true
	h.captureAnchor = p
	h.captureOriginal = v.Selection
	h.captureHandle = ""
	if act == "capture:move" {
		h.captureHandle = "move"
	} else if strings.HasPrefix(act, "capture:handle:") {
		h.captureHandle = strings.TrimPrefix(act, "capture:handle:")
	} else {
		v.Selection = image.Rectangle{}
	}
	pCapture.Call(h.hwnd)
	return true
}
func (h *host) updateCaptureDrag(x, y float64) bool {
	if !h.captureDragging {
		return false
	}
	if p, ok := h.capturePoint(x, y); ok {
		previous := h.state.Capture.Selection
		if h.captureHandle != "" {
			h.state.Capture.Selection = model.ResizeCaptureSelection(h.captureOriginal, h.state.Capture.Image.Bounds(), h.captureHandle, p, h.captureAnchor)
		} else {
			h.state.Capture.Selection = model.CaptureSelection(h.captureAnchor, p, h.state.Capture.Image.Bounds())
		}
		if previous != h.state.Capture.Selection {
			h.redraw(h.hwnd)
		}
	}
	return true
}
func (h *host) endCaptureDrag(x, y float64) bool {
	if !h.captureDragging {
		return false
	}
	h.updateCaptureDrag(x, y)
	h.captureDragging = false
	pReleaseCapture.Call()
	return true
}
func writeImageClipboard(hwnd uintptr, im image.Image) error {
	data, e := model.CaptureDIB(im)
	if e != nil {
		return e
	}
	h, _, _ := pGlobalAlloc.Call(2, uintptr(len(data)))
	if h == 0 {
		return fmt.Errorf("Clipboard allocation failed")
	}
	owned := true
	defer func() {
		if owned {
			pGlobalFree.Call(h)
		}
	}()
	p, _, _ := pGlobalLock.Call(h)
	if p == 0 {
		return fmt.Errorf("Clipboard allocation failed")
	}
	copy(unsafe.Slice((*byte)(unsafe.Pointer(p)), len(data)), data)
	pGlobalUnlock.Call(h)
	if r, _, _ := pOpenClip.Call(hwnd); r == 0 {
		return fmt.Errorf("Clipboard is busy")
	}
	defer pCloseClip.Call()
	if r, _, _ := pEmptyClip.Call(); r == 0 {
		return fmt.Errorf("Clipboard unavailable")
	}
	if r, _, _ := pSetClip.Call(8, h); r == 0 {
		return fmt.Errorf("Could not copy screenshot")
	}
	owned = false
	return nil
}

func (h *host) enterCaptureOverlay() {
	v := &h.state.Capture
	if !h.state.IndependentWindow() {
		v.Overlay = true
		h.state.PreviewMax = true
		return
	}
	if v.Overlay {
		return
	}
	var prior rect
	pWindowRect.Call(h.hwnd, uintptr(unsafe.Pointer(&prior)))
	style, _, _ := pGetWindowLong.Call(h.hwnd, ^uintptr(15))
	h.captureFullStyle = style
	h.captureFullRect = prior
	pSetPhotoWindowLong.Call(h.hwnd, ^uintptr(15), style&^uintptr(0x00CF0000))
	a := h.captureArea
	pSetWindowPos.Call(h.hwnd, ^uintptr(0), uintptr(a.L), uintptr(a.T), uintptr(a.R-a.L), uintptr(a.B-a.T), 0x0030)
	v.Overlay = true
}
func (h *host) leaveCaptureOverlay() {
	v := &h.state.Capture
	if !v.Overlay {
		return
	}
	v.Overlay = false
	v.Countdown = 0
	v.TimerMenu = false
	if !h.state.IndependentWindow() {
		h.state.PreviewMax = false
		return
	}
	pSetPhotoWindowLong.Call(h.hwnd, ^uintptr(15), h.captureFullStyle)
	r := h.captureFullRect
	pSetWindowPos.Call(h.hwnd, ^uintptr(1), uintptr(r.L), uintptr(r.T), uintptr(r.R-r.L), uintptr(r.B-r.T), 0x0030)
}
func (h *host) captureCommit() {
	v := &h.state.Capture
	v.Countdown = 0
	pKillTimer.Call(h.hwnd, 14)
	if v.Recording.Mode {
		h.startScreenRecording()
		return
	}
	if v.Delay == 0 && h.state.IndependentWindow() && v.Image != nil {
		crop := v.Crop()
		if crop == nil || crop.Bounds().Empty() {
			return
		}
		// Copy this exact frozen selection; no second screen grab or
		// intermediate workspace after confirming.
		v.SetImage(model.CopyCapturePixels(crop))
		v.Confirmed = true
		h.captureConfirm = false
		h.finishCaptureToast()
		return
	}
	v.Busy = true
	pShow.Call(h.hwnd, 0)
	if n, _, _ := pSetTimer.Call(h.hwnd, 7, 300, 0); n == 0 {
		v.Busy = false
		h.captureConfirm = false
		pShow.Call(h.hwnd, 5)
		v.Error = "Capture timer unavailable"
	}
}
func (h *host) captureCancel() {
	if h.state.Capture.Recording.Active {
		h.stopRecording()
		return
	}
	h.recordDestination = ""
	if h.state.IndependentWindow() {
		pKillTimer.Call(h.hwnd, 7)
		pKillTimer.Call(h.hwnd, 14)
		pShow.Call(h.hwnd, 0)
		pPostMessage.Call(h.hwnd, 0x0010, 0, 0)
		return
	}
	pKillTimer.Call(h.hwnd, 7)
	pKillTimer.Call(h.hwnd, 14)
	h.captureConfirm = false
	h.leaveCaptureOverlay()
	v := &h.state.Capture
	if v.Toast {
		h.leaveCaptureToast()
	}
	v.Image = nil
	v.Selection = image.Rectangle{}
	v.Busy = false
	v.Confirmed = false
	pShow.Call(h.hwnd, 5)
}

var captureEnumArea rect
var captureEnumOwn uintptr
var captureEnumOut []model.CaptureWindow
var captureEnumCallback = syscall.NewCallback(func(hwnd, lp uintptr) uintptr {
	if hwnd == captureEnumOwn || len(captureEnumOut) >= 512 {
		return 1
	}
	visible, _, _ := pVisible.Call(hwnd)
	n, _, _ := pGetWindowTextLen.Call(hwnd)
	if visible == 0 || n == 0 || n > 512 {
		return 1
	}
	var r rect
	if ok, _, _ := pWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&r))); ok == 0 {
		return 1
	}
	a := captureEnumArea
	q := image.Rect(int(r.L-a.L), int(r.T-a.T), int(r.R-a.L), int(r.B-a.T)).Intersect(image.Rect(0, 0, int(a.R-a.L), int(a.B-a.T)))
	if q.Dx() < 20 || q.Dy() < 20 {
		return 1
	}
	title := make([]uint16, n+1)
	pGetWindowText.Call(hwnd, uintptr(unsafe.Pointer(&title[0])), uintptr(len(title)))
	var pid uint32
	pWindowPID.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	var creation uint64
	if ph, e := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid); e == nil {
		var create, exit, k, u windows.Filetime
		if windows.GetProcessTimes(ph, &create, &exit, &k, &u) == nil {
			creation = ticks(create)
		}
		windows.CloseHandle(ph)
	}
	captureEnumOut = append(captureEnumOut, model.CaptureWindow{Title: windows.UTF16ToString(title), Rect: q, ID: uint64(hwnd), ProcessID: pid, Creation: creation})
	return 1
})

func readCaptureWindows(own uintptr, area rect) []model.CaptureWindow {
	captureEnumArea = area
	captureEnumOwn = own
	captureEnumOut = nil
	pEnumWindows.Call(captureEnumCallback, 0)
	out := captureEnumOut
	captureEnumOut = nil
	return out
}

func (h *host) validateCaptureWindow() bool {
	v := &h.state.Capture
	if v.SelectedWindow < 0 || v.SelectedWindow >= len(v.Windows) {
		return false
	}
	target := v.Windows[v.SelectedWindow]
	now := readCaptureWindows(h.hwnd, h.captureArea)
	for _, w := range now {
		if w.ID == target.ID && w.ProcessID == target.ProcessID && w.Title == target.Title && w.Rect == target.Rect && (target.Creation == 0 || w.Creation == target.Creation) {
			return true
		}
	}
	return false
}
func (h *host) enterCaptureToast() {
	v := &h.state.Capture
	if v.Toast {
		return
	}
	area, e := workArea(h.hwnd)
	if e != nil {
		return
	}
	dpi := uintptr(96)
	if pDPI.Find() == nil {
		if d, _, _ := pDPI.Call(h.hwnd); d > 0 {
			dpi = d
		}
	}
	w, height := uintptr(410)*dpi/96, uintptr(126)*dpi/96
	style, _, _ := pGetWindowLong.Call(h.hwnd, ^uintptr(15))
	// Preserve the original placement/style from selection mode for Capture again.
	if h.captureFullStyle == 0 {
		h.captureFullStyle = style
	}
	v.Toast = true
	pSetPhotoWindowLong.Call(h.hwnd, ^uintptr(15), style&^uintptr(0x00CF0000))
	h.resetCaptureToastDeadline(6 * time.Second)
	pSetTimer.Call(h.hwnd, 21, 80, 0)
	pSetWindowPos.Call(h.hwnd, ^uintptr(0), uintptr(int64(area.R)-int64(w)-24*int64(dpi)/96), uintptr(int64(area.T)+18*int64(dpi)/96), w, height, 0x0030)
	h.roundOwnPopup(23)
}
func (h *host) leaveCaptureToast() {
	v := &h.state.Capture
	if !v.Toast {
		return
	}
	v.Toast = false
	pKillTimer.Call(h.hwnd, 21)
	h.captureToastDeadline = time.Time{}
	pSetOwnRegion.Call(h.hwnd, 0, 1)
	pSetPhotoWindowLong.Call(h.hwnd, ^uintptr(15), h.captureFullStyle)
	r := h.captureFullRect
	pSetWindowPos.Call(h.hwnd, ^uintptr(1), uintptr(r.L), uintptr(r.T), uintptr(r.R-r.L), uintptr(r.B-r.T), 0x0030)
}

func (h *host) captureOnCurrentMonitor() {
	var p point
	if r, _, _ := pCursorPoint.Call(uintptr(unsafe.Pointer(&p))); r == 0 {
		return
	}
	for i, m := range h.captureMonitors {
		a := m.Info.Monitor
		if p.X >= a.L && p.X < a.R && p.Y >= a.T && p.Y < a.B {
			h.state.Capture.Active = i
			break
		}
	}
}

func (h *host) tickCaptureToast() {
	v := &h.state.Capture
	if !v.Toast {
		pKillTimer.Call(h.hwnd, 21)
		return
	}
	var p point
	var r rect
	ok, _, _ := pCursorPoint.Call(uintptr(unsafe.Pointer(&p)))
	b, _, _ := pWindowRect.Call(h.hwnd, uintptr(unsafe.Pointer(&r)))
	hover := ok != 0 && b != 0 && p.X >= r.L && p.X < r.R && p.Y >= r.T && p.Y < r.B
	held := hover || h.captureToastBusy
	now := time.Now()
	previous := v.ToastFraction
	if held && !h.captureToastLast.IsZero() {
		h.captureToastDeadline = h.captureToastDeadline.Add(max(time.Duration(0), now.Sub(h.captureToastLast)))
	}
	h.captureToastLast = now
	if h.captureToastDuration > 0 {
		v.ToastFraction = max(0, min(1, float64(h.captureToastDeadline.Sub(now))/float64(h.captureToastDuration)))
	}
	if model.CaptureToastCanDismiss(v.Confirmed, v.Copied, v.Saved, held, h.captureToastDeadline, now) {
		pKillTimer.Call(h.hwnd, 21)
		pPostMessage.Call(h.hwnd, 0x0010, 0, 0)
	} else if (v.Copied || v.Saved) && previous != v.ToastFraction {
		h.redraw(h.hwnd)
	}
}
func (h *host) resetCaptureToastDeadline(duration time.Duration) {
	now := time.Now()
	h.captureToastDeadline = now.Add(duration)
	h.captureToastLast = now
	h.captureToastDuration = duration
	h.state.Capture.ToastFraction = 1
}

func (h *host) finishCaptureToast() {
	v := &h.state.Capture
	// Make the mode transition while still hidden. Never return through
	// the app workspace or activate a non-interactive confirmation toast.
	pShow.Call(h.hwnd, 0)
	v.Overlay = false
	v.Countdown = 0
	v.TimerMenu = false
	v.Busy = false
	h.captureConfirm = false
	if e := writeImageClipboard(h.hwnd, v.Crop()); e == nil {
		v.Copied = true
		h.state.Status = ""
	} else {
		h.state.Status = "Copy failed: " + e.Error()
	}
	h.enterCaptureToast()
	h.redraw(h.hwnd)
	pShow.Call(h.hwnd, 4)
	pUpdate.Call(h.hwnd)
}
func (h *host) captureFailure(message string) {
	if message == "" {
		message = "Capture unavailable"
	}
	pShow.Call(h.hwnd, 0)
	title, _ := windows.UTF16PtrFromString("Screenshot")
	body, _ := windows.UTF16PtrFromString(message)
	pNoteMessage.Call(0, uintptr(unsafe.Pointer(body)), uintptr(unsafe.Pointer(title)), 0x10)
	pPostMessage.Call(h.hwnd, 0x0010, 0, 0)
}

// Keep the actual panel open during activation of the exact Capture child
// launched by this dock. Other foreground transfers retain existing outside
// dismissal; a recycled PID cannot impersonate the screenshot session.
func (h *host) captureChildActivation(hwnd uintptr) bool {
	if hwnd == 0 || h.captureChildPID == 0 || h.captureChildIdentity.Started == 0 {
		return false
	}
	var pid uint32
	if tid, _, _ := pWindowPID.Call(hwnd, uintptr(unsafe.Pointer(&pid))); tid == 0 || pid != h.captureChildPID {
		return false
	}
	live := processWindowIdentity(pid)
	return live.Started == h.captureChildIdentity.Started && strings.EqualFold(live.Path, h.captureChildIdentity.Path)
}
