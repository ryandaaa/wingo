//go:build windows

package native

import (
	"path/filepath"
	"strings"
	"unsafe"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
)

func ownWindowMemoryDPI(hwnd uintptr) int32 {
	if pDPI.Find() == nil {
		if d, _, _ := pDPI.Call(hwnd); d >= 48 && d <= 960 {
			return int32(d)
		}
	}
	return 96
}
func (h *host) ownWindowMemoryEligible() bool {
	return h != nil && h.state != nil && h.hwnd != 0 && h.smoke == nil &&
		h.state.NativeMode && h.state.IndependentWindow() && model.WindowMemoryKey(h.state.Window) != "" &&
		h.configPath != "" && !windows.GetCurrentProcessToken().IsElevated()
}
func (h *host) normalOwnWindow() bool {
	if h.windowMemoryPath == "" || h.state == nil || h.hwnd == 0 || (h.state.Window == "Photo" && h.state.Photo.Fullscreen || h.state.Window == "Player" && h.state.Player.Fullscreen) {
		return false
	}
	if zoomed, _, _ := pIsZoomed.Call(h.hwnd); zoomed != 0 {
		return false
	}
	if iconic, _, _ := pIsIconic.Call(h.hwnd); iconic != 0 {
		return false
	}
	style, _, _ := pGetWindowLong.Call(h.hwnd, ^uintptr(15))
	return style&0x00040000 != 0
}

// Remember normal *screen* bounds while the actual window is normal. Do not
// feed WINDOWPLACEMENT.rcNormalPosition (workspace coordinates) to
// SetWindowPos, which would introduce drift with bars on the top/left edge.
func (h *host) observeOwnWindowGeometry(allowHidden bool) {
	if h.windowMemoryPath == "" || h.windowMemoryRestoring || !h.normalOwnWindow() {
		return
	}
	if visible, _, _ := pVisible.Call(h.hwnd); visible == 0 && !allowHidden {
		return
	}
	var r rect
	if ok, _, _ := pWindowRect.Call(h.hwnd, uintptr(unsafe.Pointer(&r))); ok == 0 {
		return
	}
	device := windowMonitorDevice(h.hwnd)
	info, e := monitorArea(h.hwnd)
	if e != nil {
		return
	}
	if v, ok := model.ObserveWindowMemory(asBounds(r), asBounds(info.Work), device, ownWindowMemoryDPI(h.hwnd), false); ok {
		h.windowMemory = v
	}
}

func moveOwnHiddenWindow(hwnd uintptr, b model.Bounds) bool {
	if b.Right <= b.Left || b.Bottom <= b.Top {
		return false
	}
	r, _, _ := pSetWindowPos.Call(hwnd, 0, uintptr(int64(b.Left)), uintptr(int64(b.Top)), uintptr(b.Right-b.Left), uintptr(b.Bottom-b.Top), 0x0014)
	return r != 0
}

// Run before the initial ShowWindow call. An explicit launch monitor wins;
// otherwise use the monitor from the last close when still available. Move
// the hidden HWND to the intended screen first if necessary so GetDpiForWindow
// observes that monitor's effective DPI (not a guessed system-wide scale).
func (h *host) restoreOwnWindowGeometry() uintptr {
	const showNormal = 5
	if !h.ownWindowMemoryEligible() {
		return showNormal
	}
	h.windowMemoryPath = filepath.Join(filepath.Dir(h.configPath), "windows", model.WindowMemoryKey(h.state.Window)+".json")
	saved, e := model.LoadWindowMemory(h.windowMemoryPath)
	if e != nil {
		return showNormal
	}
	return h.restoreOwnWindowGeometryRecord(saved)
}

// Separated from the normal-user storage boundary so native CI can test a
// disposable HWND even on an administrator-runner desktop.
func (h *host) restoreOwnWindowGeometryRecord(saved model.WindowMemory) uintptr {
	const showNormal = 5
	if !saved.Valid() {
		return showNormal
	}
	h.windowMemoryRestoring = true
	defer func() { h.windowMemoryRestoring = false }()
	device := windowMonitorDevice(h.hwnd)
	target := monitorChoice{}
	if h.state.WindowMonitorDevice != "" {
		target, _ = monitorByDevice(h.state.WindowMonitorDevice)
	} else {
		target, _ = monitorByDevice(saved.Monitor)
	}
	if target.Handle == 0 {
		var e error
		target, e = monitorByDevice(device)
		if e != nil {
			return showNormal
		}
	}
	work := asBounds(target.Info.Work)
	aw, ah := work.Right-work.Left, work.Bottom-work.Top
	if aw < 200 || ah < 150 || aw > 32768 || ah > 32768 {
		return showNormal
	}
	if !strings.EqualFold(device, target.Device) {
		var r rect
		if ok, _, _ := pWindowRect.Call(h.hwnd, uintptr(unsafe.Pointer(&r))); ok == 0 {
			return showNormal
		}
		w := max(int32(200), min(aw, r.R-r.L))
		height := max(int32(150), min(ah, r.B-r.T))
		x, y := work.Left+(aw-w)/2, work.Top+(ah-height)/2
		if !moveOwnHiddenWindow(h.hwnd, model.Bounds{Left: x, Top: y, Right: x + w, Bottom: y + height}) ||
			!strings.EqualFold(windowMonitorDevice(h.hwnd), target.Device) {
			return showNormal
		}
	}
	dpi := ownWindowMemoryDPI(h.hwnd)
	b, ok := model.FitWindowMemory(saved, work, target.Device, dpi, 690*dpi/96, 440*dpi/96)
	if !ok || !moveOwnHiddenWindow(h.hwnd, b) {
		return showNormal
	}
	// Capture the real accepted normal placement before showing maximized.
	h.windowMemoryRestoring = false
	h.observeOwnWindowGeometry(true)
	if saved.Maximized && h.windowMemory.Valid() {
		return 3
	} // SW_SHOWMAXIMIZED
	return showNormal
}

// Only called after ordinary close confirmations succeeded. A minimized app
// is never reopened minimized; the last normal bounds are retained and a
// remembered maximized state is restored. Fullscreen Photos deliberately
// leaves the previous saved geometry alone. No foreign HWND is ever touched.
func (h *host) saveOwnWindowGeometry() {
	if !h.ownWindowMemoryEligible() || h.windowMemoryPath == "" || (h.state.Window == "Photo" && h.state.Photo.Fullscreen || h.state.Window == "Player" && h.state.Player.Fullscreen) {
		return
	}
	h.observeOwnWindowGeometry(true)
	if !h.windowMemory.Valid() {
		return
	}
	var wp windowPlacement
	wp.Length = uint32(unsafe.Sizeof(wp))
	if ok, _, _ := pGetPlacement.Call(h.hwnd, uintptr(unsafe.Pointer(&wp))); ok == 0 {
		return
	}
	zoomed, _, _ := pIsZoomed.Call(h.hwnd)
	iconic, _, _ := pIsIconic.Call(h.hwnd)
	saved := h.windowMemory
	saved.Maximized = zoomed != 0 || iconic != 0 && wp.Flags&2 != 0
	// Per-app atomic file, no global settings/registry writes.
	_ = model.SaveWindowMemory(h.windowMemoryPath, saved)
}
