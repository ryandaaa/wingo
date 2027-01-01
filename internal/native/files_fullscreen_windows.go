//go:build windows

package native

import (
	"errors"
	"strings"
	"unsafe"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
)

// Only our own top-level Files window is ever restyled. The snapshot is
// process-local and never persisted as a fullscreen window-memory record.
const filesFrameMask uint32 = 0x80cf0000 // WS_POPUP | WS_OVERLAPPEDWINDOW
const filesFrame uint32 = 0x00cf0000
const filesPopup uint32 = 0x80000000
const filesFrameChanged = 0x0034 // SWP_FRAMECHANGED|NOZORDER|NOACTIVATE

type filesFullSnapshot struct {
	hwnd          uintptr
	style         uint32
	placement     windowPlacement
	normal        rect
	monitor, work rect
	device        string
	dpi           int32
	maximized     bool
}

func ownFilesHWND(hwnd uintptr) bool {
	if hwnd == 0 {
		return false
	}
	var pid uint32
	tid, _, _ := pWindowPID.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	owner, _, _ := pGetWindow.Call(hwnd, 4)
	style, _, _ := pGetWindowLong.Call(hwnd, ^uintptr(15))
	return pid == windows.GetCurrentProcessId() && tid == uintptr(windows.GetCurrentThreadId()) && owner == 0 && uint32(style)&0x40000000 == 0
}
func filesWindowStyle(hwnd uintptr) uint32 {
	v, _, _ := pGetWindowLong.Call(hwnd, ^uintptr(15))
	return uint32(v)
}
func filesWindowRect(hwnd uintptr) (rect, bool) {
	var r rect
	n, _, _ := pWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
	return r, n != 0 && r.R > r.L && r.B > r.T
}
func filesApplyFrame(hwnd uintptr, frame uint32) bool {
	if !ownFilesHWND(hwnd) {
		return false
	}
	prior := filesWindowStyle(hwnd)
	next := prior&^filesFrameMask | frame&filesFrameMask
	if next != prior {
		// A visible ordinary window always has a nonzero prior style.
		// Read back the frame bits even if Windows returns a previous style.
		pSetPhotoWindowLong.Call(hwnd, ^uintptr(15), uintptr(next))
	}
	return filesWindowStyle(hwnd)&filesFrameMask == frame&filesFrameMask
}
func filesPlace(hwnd uintptr, r rect) bool {
	if !ownFilesHWND(hwnd) || r.R <= r.L || r.B <= r.T {
		return false
	}
	n, _, _ := pSetWindowPos.Call(hwnd, 0, uintptr(int64(r.L)), uintptr(int64(r.T)), uintptr(r.R-r.L), uintptr(r.B-r.T), filesFrameChanged)
	got, ok := filesWindowRect(hwnd)
	return n != 0 && ok && got == r
}
func filesVisibleNormal(hwnd uintptr) bool {
	v, _, _ := pVisible.Call(hwnd)
	i, _, _ := pIsIconic.Call(hwnd)
	z, _, _ := pIsZoomed.Call(hwnd)
	return v != 0 && i == 0 && z == 0
}
func filesFullscreenGeometry(hwnd uintptr, m rect) bool {
	if !ownFilesHWND(hwnd) || !filesVisibleNormal(hwnd) || filesWindowStyle(hwnd)&filesFrameMask != filesPopup {
		return false
	}
	got, ok := filesWindowRect(hwnd)
	if !ok || got != m {
		return false
	}
	var client rect
	n, _, _ := pClient.Call(hwnd, uintptr(unsafe.Pointer(&client)))
	return n != 0 && client.L == 0 && client.T == 0 && client.R == m.R-m.L && client.B == m.B-m.T
}

// Enter only after snapshotting the exact original screen bounds, normal
// placement and frame. Maximized windows first restore to their normal
// window; any rejected fullscreen transition restores the snapshot.
func (h *host) enterFilesFullscreen() error {
	if h.filesFull != nil || h.filesFullBusy || !ownFilesHWND(h.hwnd) {
		return errors.New("Files window unavailable")
	}
	hwnd := h.hwnd
	style := filesWindowStyle(hwnd)
	if style&filesFrameMask != filesFrame {
		return errors.New("Files window has a different frame")
	}
	if v, _, _ := pWindowEnabled.Call(hwnd); v == 0 {
		return errors.New("Close the Files dialog first")
	}
	if v, _, _ := pVisible.Call(hwnd); v == 0 {
		return errors.New("Files window is not visible")
	}
	if i, _, _ := pIsIconic.Call(hwnd); i != 0 {
		return errors.New("Restore Files first")
	}
	info, e := monitorArea(hwnd)
	if e != nil {
		return e
	}
	dev := windowMonitorDevice(hwnd)
	dpi := ownWindowMemoryDPI(hwnd)
	if dev == "" || info.Monitor.R-info.Monitor.L < 200 || info.Monitor.B-info.Monitor.T < 150 {
		return errors.New("Invalid display bounds")
	}
	p := windowPlacement{Length: uint32(unsafe.Sizeof(windowPlacement{}))}
	if ok, _, _ := pGetPlacement.Call(hwnd, uintptr(unsafe.Pointer(&p))); ok == 0 {
		return errors.New("Could not read window placement")
	}
	normal, ok := filesWindowRect(hwnd)
	if !ok {
		return errors.New("Could not read window bounds")
	}
	z, _, _ := pIsZoomed.Call(hwnd)
	r := &filesFullSnapshot{hwnd: hwnd, style: style, placement: p, normal: normal, monitor: info.Monitor, work: info.Work, device: dev, dpi: dpi, maximized: z != 0}
	h.filesFull = r
	h.filesFullRecoveryPending = false
	h.filesFullBusy = true
	h.state.FilesFullscreen = true
	defer func() { h.filesFullBusy = false }()
	if r.maximized {
		pShow.Call(hwnd, 9) // SW_RESTORE; user initiated on own active window
		if !filesVisibleNormal(hwnd) {
			// No frame change happened. Restore the original placement if
			// the attempted normal transition partially changed it.
			pSetPlacement.Call(hwnd, uintptr(unsafe.Pointer(&p)))
			h.filesFull = nil
			h.state.FilesFullscreen = false
			return errors.New("Could not restore maximized Files")
		}
		normal, ok = filesWindowRect(hwnd)
		if !ok {
			pSetPlacement.Call(hwnd, uintptr(unsafe.Pointer(&p)))
			h.filesFull = nil
			h.state.FilesFullscreen = false
			return errors.New("Could not read normal Files bounds")
		}
		r.normal = normal
	}
	// ShowWindow can move the normal placement to another monitor. Retain
	// the recorded monitor only if still present; otherwise roll back.
	live, err := monitorByDevice(r.device)
	if err != nil || live.Info.Monitor != r.monitor || !filesApplyFrame(hwnd, filesPopup) || !filesPlace(hwnd, r.monitor) || !filesFullscreenGeometry(hwnd, r.monitor) {
		if restoreErr := h.restoreFilesFullSnapshot(false); restoreErr != nil {
			h.filesFullRecoveryPending = true
			return errors.New("Fullscreen failed; retry F11 to restore Files")
		}
		return errors.New("Fullscreen unavailable; original window restored")
	}
	return nil
}

// Restore the verified original normal placement when the monitor/work
// area/DPI are unchanged. If a display changed, return to a bounded normal
// window on the current work area; never move a window off a removed display.
func (h *host) restoreFilesFullSnapshot(displayChanged bool) error {
	r := h.filesFull
	if r == nil {
		return nil
	}
	if r.hwnd != h.hwnd || !ownFilesHWND(r.hwnd) {
		return errors.New("Original Files window unavailable")
	}
	hwnd := r.hwnd
	if i, _, _ := pIsIconic.Call(hwnd); i != 0 {
		return errors.New("Restore Files before exiting fullscreen")
	}
	if z, _, _ := pIsZoomed.Call(hwnd); z != 0 {
		if displayChanged {
			return errors.New("Files is maximized; focus it and press F11 to recover")
		}
		pShow.Call(hwnd, 9)
		if !filesVisibleNormal(hwnd) {
			return errors.New("Could not restore normal Files")
		}
	}
	if !filesApplyFrame(hwnd, r.style) {
		return errors.New("Could not restore window frame")
	}
	// Apply the nonclient frame even if the geometry operation later fails,
	// so title-bar close controls remain available.
	n, _, _ := pSetWindowPos.Call(hwnd, 0, 0, 0, 0, 0, filesFrameChanged|0x0003)
	if n == 0 {
		return errors.New("Could not restore window frame")
	}
	live, e := monitorByDevice(r.device)
	unchanged := e == nil && live.Info.Monitor == r.monitor && live.Info.Work == r.work && ownWindowMemoryDPI(hwnd) == r.dpi && !displayChanged
	target := r.normal
	if !unchanged {
		info, e := monitorArea(hwnd)
		if e != nil {
			return e
		}
		dpi := ownWindowMemoryDPI(hwnd)
		memory, ok := model.ObserveWindowMemory(asBounds(r.normal), asBounds(r.work), r.device, r.dpi, false)
		if !ok {
			return errors.New("Original layout unavailable")
		}
		b, ok := model.FitWindowMemory(memory, asBounds(info.Work), windowMonitorDevice(hwnd), dpi, 690*dpi/96, 440*dpi/96)
		if !ok {
			return errors.New("Current display unavailable")
		}
		target = rect{b.Left, b.Top, b.Right, b.Bottom}
	}
	if !filesPlace(hwnd, target) || filesWindowStyle(hwnd)&filesFrameMask != r.style&filesFrameMask {
		return errors.New("Could not restore normal Files position")
	}
	if unchanged && r.maximized {
		p := r.placement
		n, _, _ := pSetPlacement.Call(hwnd, uintptr(unsafe.Pointer(&p)))
		z, _, _ := pIsZoomed.Call(hwnd)
		var got windowPlacement
		got.Length = uint32(unsafe.Sizeof(got))
		read, _, _ := pGetPlacement.Call(hwnd, uintptr(unsafe.Pointer(&got)))
		if n == 0 || z == 0 || read == 0 || got.Normal != p.Normal {
			// Retain recovery state if a partial maximization happened.
			return errors.New("Normal frame restored; retry F11 to restore original maximized placement")
		}
	}
	h.filesFull = nil
	h.filesFullRecoveryPending = false
	h.state.FilesFullscreen = false
	return nil
}
func (h *host) exitFilesFullscreen(displayChanged bool) error {
	if h.filesFullBusy {
		return errors.New("Fullscreen transition in progress")
	}
	h.filesFullBusy = true
	defer func() { h.filesFullBusy = false }()
	e := h.restoreFilesFullSnapshot(displayChanged)
	h.filesFullRecoveryPending = e != nil
	return e
}
func (h *host) filesFullscreenScope() bool {
	return h.state != nil && h.state.Window == "Files" && h.state.NativeMode && h.state.IndependentWindow() && h.smoke == nil
}
func (h *host) filesFullAction(action string) bool {
	if action != "files:fullscreen" {
		return false
	}
	if !h.filesFullscreenScope() {
		return true
	}
	var e error
	if h.filesFull != nil {
		e = h.exitFilesFullscreen(false)
	} else if windows.GetCurrentProcessToken().IsElevated() {
		e = errors.New("Fullscreen is for ordinary-user Files")
	} else if h.drag.Action != "" || h.sidebarDrag.Active || h.rightFileDrag.Pressed != "" {
		e = errors.New("Finish dragging before fullscreen")
	} else {
		e = h.enterFilesFullscreen()
	}
	if e != nil {
		h.state.Status = e.Error()
	} else {
		h.state.Status = ""
	}
	h.applyCaption()
	return true
}
func (h *host) filesFullscreenKey(m msg) bool {
	if !h.filesFullscreenScope() || m.HWND != h.hwnd || m.Message != 0x0100 {
		return false
	}
	ctrl, _, _ := pGetKey.Call(0x11)
	shift, _, _ := pGetKey.Call(0x10)
	alt, _, _ := pGetKey.Call(0x12)
	winL, _, _ := pGetKey.Call(0x5b)
	winR, _, _ := pGetKey.Call(0x5c)
	if int16(ctrl) < 0 || int16(shift) < 0 || int16(alt) < 0 || int16(winL) < 0 || int16(winR) < 0 {
		return false
	}
	if m.WParam != 0x7a && !(m.WParam == 0x1b && h.filesFull != nil && h.state.Focus == "" && h.state.Panel == "" && !h.compactFilesDetail()) {
		return false
	}
	if m.LParam&(1<<30) != 0 {
		return true
	}
	if m.WParam == 0x1b {
		h.menuConsumedKey = m.WParam
	}
	h.filesFullAction("files:fullscreen")
	h.redraw(h.hwnd)
	return true
}
func (h *host) checkFilesFullscreen(displayChanged bool) {
	if h.filesFull == nil || h.filesFullBusy || h.filesFullRecoveryPending {
		return
	}
	if iconic, _, _ := pIsIconic.Call(h.hwnd); iconic != 0 {
		return
	}
	r := h.filesFull
	live, e := monitorByDevice(r.device)
	if !displayChanged && e == nil && live.Info.Monitor == r.monitor && strings.EqualFold(windowMonitorDevice(h.hwnd), r.device) && ownWindowMemoryDPI(h.hwnd) == r.dpi && filesFullscreenGeometry(h.hwnd, r.monitor) {
		return
	}
	if e := h.exitFilesFullscreen(true); e != nil {
		h.state.Status = "Fullscreen interrupted: " + e.Error()
	} else {
		h.state.Status = "Fullscreen ended because window or display changed"
	}
	h.applyCaption()
	if h.hwnd != 0 {
		h.redraw(h.hwnd)
	}
}
