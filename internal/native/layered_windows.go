//go:build windows

package native

import (
	"encoding/hex"
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
	"github.com/ryandaaa/wingo/internal/ui"
	"golang.org/x/sys/windows"
	"runtime"
	"unsafe"
)

var (
	pUpdateLayered = user32.NewProc("UpdateLayeredWindow")
	pMonitorInfo   = user32.NewProc("GetMonitorInfoW")
	pGetDC         = user32.NewProc("GetDC")
	pReleaseDC     = user32.NewProc("ReleaseDC")
)

type monitorInfo struct {
	Size          uint32
	Monitor, Work rect
	Flags         uint32
}
type blend struct{ Op, Flags, Alpha, Format byte }

func monitorArea(hwnd uintptr) (monitorInfo, error) {
	m, _, _ := pMonitorFromWindow.Call(hwnd, 1)
	info := monitorInfo{Size: uint32(unsafe.Sizeof(monitorInfo{}))}
	if m != 0 {
		if r, _, _ := pMonitorInfo.Call(m, uintptr(unsafe.Pointer(&info))); r != 0 && info.Work.R > info.Work.L && info.Work.B > info.Work.T {
			return info, nil
		}
	}
	return monitorInfo{}, fmt.Errorf("could not locate monitor work area")
}
func workArea(hwnd uintptr) (rect, error) { i, e := monitorArea(hwnd); return i.Work, e }

var pWindowRect = user32.NewProc("GetWindowRect")

func asBounds(r rect) model.Bounds { return model.Bounds{Left: r.L, Top: r.T, Right: r.R, Bottom: r.B} }
func (h *host) fullscreenForeground(info monitorInfo) bool {
	fg, _, _ := pForeground.Call()
	if fg == 0 || fg == h.hwnd {
		return false
	}
	var r rect
	if ok, _, _ := pWindowRect.Call(fg, uintptr(unsafe.Pointer(&r))); ok == 0 {
		return false
	}
	style, _, _ := pGetWindowLong.Call(fg, ^uintptr(15)) // GWL_STYLE (-16)
	return model.FullscreenForeground(asBounds(r), asBounds(info.Monitor), style&0x00C00000 != 0 || style&0x00040000 != 0)
}
func dockMutex(device string) (windows.Handle, error) {
	name, _ := windows.UTF16PtrFromString("Local\\WinGoBloomDock-" + hex.EncodeToString([]byte(device)))
	h, err := windows.CreateMutex(nil, false, name)
	if err != nil {
		if h != 0 {
			windows.CloseHandle(h)
		}
		return 0, fmt.Errorf("dock already running or mutex unavailable: %w", err)
	}
	return h, nil
}

type layeredPresenter struct {
	dc, bmp, old, bits uintptr
	w, h               int
	previousTop        int
}

func (l *layeredPresenter) close() {
	if l.dc != 0 && l.old != 0 {
		pSelectObject.Call(l.dc, l.old)
	}
	if l.bmp != 0 {
		pDeleteObject.Call(l.bmp)
	}
	if l.dc != 0 {
		pDeleteDC.Call(l.dc)
	}
	*l = layeredPresenter{}
}
func (l *layeredPresenter) resize(w, h int) error {
	if l.w == w && l.h == h && l.bits != 0 {
		return nil
	}
	l.close()
	dc, _, _ := pCreateDC.Call(0)
	if dc == 0 {
		return fmt.Errorf("CreateCompatibleDC failed")
	}
	l.dc = dc
	bi := bitmapHeader{Size: 40, Width: int32(w), Height: -int32(h), Planes: 1, Bits: 32}
	bmp, _, _ := pCreateDIB.Call(dc, uintptr(unsafe.Pointer(&bi)), 0, uintptr(unsafe.Pointer(&l.bits)), 0, 0)
	l.bmp = bmp
	if bmp == 0 || l.bits == 0 {
		l.close()
		return fmt.Errorf("CreateDIBSection failed")
	}
	l.old, _, _ = pSelectObject.Call(dc, bmp)
	if l.old == 0 || l.old == ^uintptr(0) {
		l.old = 0
		l.close()
		return fmt.Errorf("SelectObject failed")
	}
	l.w, l.h = w, h
	return nil
}
func (l *layeredPresenter) present(hwnd uintptr, area rect, f ui.Frame) error {
	w, h := f.Image.Bounds().Dx(), f.Image.Bounds().Dy()
	if w <= 0 || h <= 0 {
		return fmt.Errorf("invalid layered dimensions")
	}
	if err := l.resize(w, h); err != nil {
		return err
	}
	pixels := unsafe.Slice((*byte)(unsafe.Pointer(l.bits)), w*h*4)
	copyPremultipliedBGRAFrom(f.Image, pixels, min(l.previousTop, f.PaintTop))
	l.previousTop = f.PaintTop
	dst := point{area.L, area.T}
	size := point{int32(w), int32(h)}
	src := point{}
	b := blend{Alpha: 255, Format: 1}
	dc, _, _ := pGetDC.Call(0)
	if dc == 0 {
		return fmt.Errorf("GetDC failed")
	}
	defer pReleaseDC.Call(0, dc)
	r, _, err := pUpdateLayered.Call(hwnd, dc, uintptr(unsafe.Pointer(&dst)), uintptr(unsafe.Pointer(&size)), l.dc, uintptr(unsafe.Pointer(&src)), 0, uintptr(unsafe.Pointer(&b)), 2)
	runtime.KeepAlive(f.Image)
	if r == 0 {
		return fmt.Errorf("UpdateLayeredWindow: %w", err)
	}
	return nil
}
func (h *host) renderDock() {
	if h.layerRendering {
		return
	}
	h.layerRendering = true
	defer func() { h.layerRendering = false }()
	info, err := h.dockArea()
	if err != nil {
		h.layerError = err
		pDestroyWindow.Call(h.hwnd)
		return
	}
	area := info.Work
	h.syncTopBarHidden()
	h.syncTopBarFullscreen(info)
	if h.smoke == nil && (!h.state.UsesTopBar() && h.state.Panel == "" && len(h.state.Menu.Items) == 0 && h.fullscreenForeground(info)) {
		h.closeLiveThumbs()
		if !h.layerHidden {
			h.layerHidden = true
			pShow.Call(h.hwnd, 0)
		}
		return
	}
	dpi := uintptr(96)
	if pDPI.Find() == nil {
		if v, _, _ := pDPI.Call(h.hwnd); v != 0 {
			dpi = v
		}
	}
	w, ht := int(area.R-area.L), int(area.B-area.T)
	if w <= 0 || ht <= 0 || w > 16384 || ht > 16384 || int64(w)*int64(ht) > 48_000_000 {
		h.layerError = fmt.Errorf("unsupported work area")
		pDestroyWindow.Call(h.hwnd)
		return
	}
	h.frame = h.engine.RenderReusable(h.state, w, ht, float64(dpi)/96, h.frame.Image, h.motionTick)
	h.dirty = false
	if h.state.Panel == "Start" || h.state.Panel == "Search" || h.state.Panel == "All apps" || h.state.Panel == "Overflow" || h.state.Panel == "Window switcher" {
		h.reconcileDockIcons()
	}
	h.dispatchListings()
	h.dispatchThumbnails()
	h.dispatchTypeIcons()
	if err := h.layer.present(h.hwnd, area, h.frame); err != nil {
		h.layerError = err
		pDestroyWindow.Call(h.hwnd)
		return
	}
	h.backend = "Layered Win32"
	if h.layerHidden {
		h.layerHidden = false
		pShow.Call(h.hwnd, 4)
	}
	h.syncLiveThumbs(area)
}
