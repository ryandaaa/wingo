//go:build windows && amd64

package native

import (
	"github.com/ryandaaa/wingo/internal/model"
	"github.com/ryandaaa/wingo/internal/ui"
	"golang.org/x/sys/windows"
	"math"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var thumbDWM = windows.NewLazySystemDLL("dwmapi.dll")
var pThumbRegister = thumbDWM.NewProc("DwmRegisterThumbnail")
var pThumbUnregister = thumbDWM.NewProc("DwmUnregisterThumbnail")
var pThumbSize = thumbDWM.NewProc("DwmQueryThumbnailSourceSize")
var pThumbUpdate = thumbDWM.NewProc("DwmUpdateThumbnailProperties")
var pThumbAffinity = user32.NewProc("GetWindowDisplayAffinity")
var pThumbFill = user32.NewProc("FillRect")
var pThumbRound = gdi32.NewProc("CreateRoundRectRgn")
var pThumbRegion = user32.NewProc("SetWindowRgn")

type thumbProperties struct {
	Flags               uint32
	Destination, Source rect
	Opacity             byte
	_                   [3]byte
	Visible, ClientOnly int32
}

var _ [48 - unsafe.Sizeof(thumbProperties{})]byte
var _ [unsafe.Sizeof(thumbProperties{}) - 48]byte

type liveThumb struct {
	HWND, ID uintptr
	Area     rect
	Color    uint32
	Checked  time.Time
}

var thumbPaintColors = map[uintptr]uint32{} // all accesses on the owning GUI thread
func liveThumbProc(hwnd, msg, w, l uintptr) uintptr {
	switch msg {
	case 0x0084:
		return ^uintptr(0) // HTTRANSPARENT, underlying dock receives input
	case 0x0021:
		return 3 // MA_NOACTIVATE
	case 0x0014:
		return 1
	case 0x000f:
		var ps paint
		dc, _, _ := pBegin.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		if dc != 0 {
			var r rect
			pClient.Call(hwnd, uintptr(unsafe.Pointer(&r)))
			brush, _, _ := pNoteBrush.Call(uintptr(thumbPaintColors[hwnd]))
			if brush != 0 {
				pThumbFill.Call(dc, uintptr(unsafe.Pointer(&r)), brush)
				pDeleteObject.Call(brush)
			}
		}
		pEnd.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		return 0
	case 0x0002:
		delete(thumbPaintColors, hwnd)
		return 0
	}
	v, _, _ := pDef.Call(hwnd, msg, w, l)
	return v
}

var liveThumbCallback = syscall.NewCallback(liveThumbProc)

func (h *host) initLiveThumbClass() bool {
	if h.liveThumbClass {
		return true
	}
	class, _ := windows.UTF16PtrFromString("WinGoLiveThumbnail")
	instance, _, _ := pModule.Call(0)
	wc := wndClass{Size: uint32(unsafe.Sizeof(wndClass{})), Proc: liveThumbCallback, Instance: instance, Class: class}
	atom, _, err := pRegister.Call(uintptr(unsafe.Pointer(&wc)))
	h.liveThumbClass = atom != 0 || err == syscall.Errno(1410)
	return h.liveThumbClass
}
func closeThumb(t *liveThumb) {
	if t == nil {
		return
	}
	if t.ID != 0 {
		pThumbUnregister.Call(t.ID)
	}
	if t.HWND != 0 {
		pDestroyWindow.Call(t.HWND)
	}
}
func (h *host) closeLiveThumbs() {
	for _, t := range h.liveThumbs {
		closeThumb(t)
	}
	h.liveThumbs = nil
}
func (h *host) createLiveThumb(source uintptr, area rect, col uint32, scale float64) *liveThumb {
	if !h.initLiveThumbClass() || pThumbRegister.Find() != nil {
		return nil
	}
	var affinity uint32
	if pThumbAffinity.Find() == nil {
		if r, _, _ := pThumbAffinity.Call(source, uintptr(unsafe.Pointer(&affinity))); r != 0 && affinity != 0 {
			return nil
		}
	}
	class, _ := windows.UTF16PtrFromString("WinGoLiveThumbnail")
	title, _ := windows.UTF16PtrFromString("")
	instance, _, _ := pModule.Call(0)
	w, ht := area.R-area.L, area.B-area.T
	if w < 4 || ht < 4 {
		return nil
	}
	hwnd, _, _ := pCreate.Call(0x080000a8, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(title)), 0x80000000, uintptr(int64(area.L)), uintptr(int64(area.T)), uintptr(w), uintptr(ht), h.hwnd, 0, instance, 0)
	if hwnd == 0 {
		return nil
	}
	t := &liveThumb{HWND: hwnd, Area: area, Color: col, Checked: time.Now()}
	thumbPaintColors[hwnd] = col
	hr, _, _ := pThumbRegister.Call(hwnd, source, uintptr(unsafe.Pointer(&t.ID)))
	if failed(hr) || t.ID == 0 {
		closeThumb(t)
		return nil
	}
	var size point
	hr, _, _ = pThumbSize.Call(t.ID, uintptr(unsafe.Pointer(&size)))
	fit, ok := model.FitLiveThumbnail(model.Bounds{Right: w, Bottom: ht}, size.X, size.Y)
	if failed(hr) || !ok {
		closeThumb(t)
		return nil
	}
	props := thumbProperties{Flags: 1 | 4 | 8 | 16, Destination: rect{fit.Left, fit.Top, fit.Right, fit.Bottom}, Opacity: 255, Visible: 1}
	// DWM_TNP_OPACITY / visible / client-only, destination rectangle.
	hr, _, _ = pThumbUpdate.Call(t.ID, uintptr(unsafe.Pointer(&props)))
	if failed(hr) {
		closeThumb(t)
		return nil
	}
	radius := uintptr(max(1, int(math.Round(18*scale))))
	if region, _, _ := pThumbRound.Call(0, 0, uintptr(w+1), uintptr(ht+1), radius, radius); region != 0 {
		if r, _, _ := pThumbRegion.Call(hwnd, region, 1); r == 0 {
			pDeleteObject.Call(region)
		}
	}
	pSetWindowPos.Call(hwnd, ^uintptr(0), uintptr(int64(area.L)), uintptr(int64(area.T)), uintptr(w), uintptr(ht), 0x0010|0x0040)
	pInvalidate.Call(hwnd, 0, 0)
	return t
}

// Use separate non-layered DWM destinations. The dock's rounded alpha
// surface remains the control owner; thumbnail windows are click-through and
// never save pixels. Never display a preview over a context menu or motion.
func (h *host) syncLiveThumbs(area rect) {
	s := h.state
	if h.smoke != nil || (s.Panel != "Windows" || !s.GroupPreview) && s.Panel != "Window switcher" || len(s.Menu.Items) > 0 || h.layerHidden || (!s.ReducedMotion && s.Motion.Ready && (s.Motion.Panel.CurrentValue < .999 || s.Motion.Panel.PreviousValue > .001)) {
		h.closeLiveThumbs()
		return
	}
	if h.liveThumbs == nil {
		h.liveThumbs = map[string]*liveThumb{}
	}
	if s.GroupPreviewUnavailable == nil {
		s.GroupPreviewUnavailable = map[string]bool{}
	}
	keep := map[string]bool{}
	col := colorref(ui.Theme(s).Chrome)
	scale := h.frame.Scale
	for _, hit := range h.frame.Hits {
		token, ok := strings.CutPrefix(hit.Action, "live-window:")
		if !ok || len(keep) >= 3 || s.GroupPreviewUnavailable[token] {
			continue
		}
		r := hit.Rect
		a := rect{area.L + int32(math.Round(r.X*scale)), area.T + int32(math.Round(r.Y*scale)), area.L + int32(math.Round(r.Right()*scale)), area.T + int32(math.Round(r.Bottom()*scale))}
		if a.L < area.L || a.T < area.T || a.R > area.R || a.B > area.B || a.R-a.L < 10 || a.B-a.T < 10 {
			continue
		}
		old := h.liveThumbs[token]
		if old != nil && old.Area == a && old.Color == col && time.Since(old.Checked) < 500*time.Millisecond {
			keep[token] = true
			continue
		}
		source, valid := h.validatedWindow(token)
		if !valid || !tileSameUser(source.Identity.PID) {
			if old != nil {
				closeThumb(old)
				delete(h.liveThumbs, token)
			}
			s.GroupPreviewUnavailable[token] = true
			continue
		}
		if old != nil && old.Area == a && old.Color == col {
			old.Checked = time.Now()
			keep[token] = true
			continue
		}
		if old != nil {
			closeThumb(old)
			delete(h.liveThumbs, token)
		}
		t := h.createLiveThumb(source.Handle, a, col, scale)
		if t == nil {
			s.GroupPreviewUnavailable[token] = true
			continue
		}
		h.liveThumbs[token] = t
		keep[token] = true
	}
	for token, t := range h.liveThumbs {
		if !keep[token] {
			closeThumb(t)
			delete(h.liveThumbs, token)
		}
	}
}
