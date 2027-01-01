//go:build windows

package native

import (
	"runtime"
	"syscall"
	"time"
	"unsafe"

	"github.com/ryandaaa/wingo/internal/model"
)

var pMinimizedSPI = user32.NewProc("SystemParametersInfoW")
var pArrangeIconicWindows = user32.NewProc("ArrangeIconicWindows")
var pIconicDesktop = user32.NewProc("GetDesktopWindow")

type minimizedStubScan struct {
	monitors []monitorChoice
	windows  []uintptr
}

var minimizedStubScans callbackRegistry[minimizedStubScan]
var minimizedStubCallback = syscall.NewCallback(func(hwnd, data uintptr) uintptr {
	scan, ok := minimizedStubScans.get(data)
	if !ok || len(scan.windows) >= 256 {
		return 0
	}
	if z, _, _ := pIsIconic.Call(hwnd); z == 0 {
		return 1
	}
	if !visibleIconicCaptionCandidate(hwnd) {
		return 1
	}
	var r rect
	if n, _, _ := pWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&r))); n == 0 {
		return 1
	}
	for _, m := range scan.monitors {
		if model.MinimizedCaptionStub(true, asBounds(r), asBounds(m.Info.Monitor)) {
			scan.windows = append(scan.windows, hwnd)
			break
		}
	}
	return 1
})

// Owned/tool windows are excluded from the task list, but Windows may
// still arrange them as visible iconic captions when Explorer is absent.
func visibleIconicCaptionCandidate(hwnd uintptr) bool {
	exists, _, _ := pIsRealWindow.Call(hwnd)
	visible, _, _ := pVisible.Call(hwnd)
	iconic, _, _ := pIsIconic.Call(hwnd)
	return exists != 0 && visible != 0 && iconic != 0 && !windowCloaked(hwnd)
}
func minimizedCaptionIdentity(hwnd uintptr) model.WindowIdentity {
	if !visibleIconicCaptionCandidate(hwnd) {
		return model.WindowIdentity{}
	}
	var pid uint32
	tid, _, _ := pWindowPID.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	proc := processWindowIdentity(pid)
	return model.WindowIdentity{PID: pid, TID: uint32(tid), ProcessStarted: proc.Started, Class: windowClass(hwnd), Path: proc.Path}
}

func visibleMinimizedStubs(monitors []monitorChoice) []uintptr {
	scan := &minimizedStubScan{monitors: monitors}
	token := minimizedStubScans.add(scan)
	defer minimizedStubScans.remove(token)
	pEnumWindows.Call(minimizedStubCallback, token)
	return scan.windows
}

type minimizedMetrics struct {
	Size                             uint32
	Width, HorzGap, VertGap, Arrange int32
}

func readMinimizedArrange() (int32, bool) {
	m := minimizedMetrics{Size: uint32(unsafe.Sizeof(minimizedMetrics{}))}
	ok, _, _ := pMinimizedSPI.Call(0x2b, uintptr(m.Size), uintptr(unsafe.Pointer(&m)), 0)
	return m.Arrange, ok != 0
}
func setMinimizedHidden(hide bool) {
	m := minimizedMetrics{Size: uint32(unsafe.Sizeof(minimizedMetrics{}))}
	ok, _, _ := pMinimizedSPI.Call(0x2b, uintptr(m.Size), uintptr(unsafe.Pointer(&m)), 0)
	if ok == 0 {
		return
	}
	next := model.MinimizedArrange(m.Arrange, hide)
	if next == m.Arrange {
		return
	}
	m.Arrange = next
	// Session only, no SPIF_UPDATEINIFILE and no global registry changes.
	pMinimizedSPI.Call(0x2c, uintptr(m.Size), uintptr(unsafe.Pointer(&m)), 0)
}

const minimizedCaptionTimer = 180

func (h *host) canSweepMinimizedCaptions() bool {
	return h.state.IndependentDock() && h.state.BrutalActive && h.smoke == nil &&
		(!h.state.OverlayMulti || h.state.OverlayPrimary)
}
func (h *host) hideMinimizedCaptionStubs() {
	if !h.canSweepMinimizedCaptions() {
		return
	}
	h.minimizedSweep.Trigger(time.Now())
	if !h.minimizedSweepTimer {
		if id, _, _ := pSetTimer.Call(h.hwnd, minimizedCaptionTimer, 175, 0); id != 0 {
			h.minimizedSweepTimer = true
		}
	}
	h.tickMinimizedCaptionStubs()
}
func (h *host) tickMinimizedCaptionStubs() {
	now := time.Now()
	if !h.canSweepMinimizedCaptions() || !h.minimizedSweep.Pending(now) {
		h.minimizedSweep.Stop()
		pKillTimer.Call(h.hwnd, minimizedCaptionTimer)
		h.minimizedSweepTimer = false
		return
	}
	if !h.minimizedSweep.Due(now, h.minimizedArrangeBusy.Load()) || !h.minimizedArrangeBusy.CompareAndSwap(false, true) {
		return
	}
	device, multi := h.dockMonitor.Device, h.state.OverlayMulti
	go func() {
		defer h.minimizedArrangeBusy.Store(false)
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		if !stockShellAbsent() {
			return
		}
		monitors := listMonitors()
		if !multi {
			m, e := monitorByDevice(device)
			if e != nil {
				return
			}
			monitors = []monitorChoice{m}
		}
		if len(monitors) == 0 || len(monitors) > 4 {
			return
		}
		// Detect actual caption stubs, independent of titles, app catalog,
		// monitor-association guesses or the last window discovery snapshot.
		stubs := visibleMinimizedStubs(monitors)
		if len(stubs) == 0 {
			return
		}
		// Use the documented Windows iconic-window arrangement API when the
		// watchdog's session-only ARW_HIDE bit is confirmed. This runs on
		// one worker: a stalled target must not block the shell or recovery.
		if flags, ok := readMinimizedArrange(); ok && flags&model.MinimizedHideFlag != 0 && stockShellAbsent() {
			if desktop, _, _ := pIconicDesktop.Call(); desktop != 0 {
				pArrangeIconicWindows.Call(desktop)
			}
		}
		if !stockShellAbsent() {
			return
		}
		// DWM may still be finishing a rapid minimize/restore animation.
		// Give the OS arrangement time to settle before considering a move.
		time.Sleep(80 * time.Millisecond)
		if !stockShellAbsent() {
			return
		}
		// Reobserve after OS arrangement and only move still-visible iconic
		// captions with exact ordinary window identities. Never hide a
		// normal/restored window or change its restore placement.
		for _, hwnd := range visibleMinimizedStubs(monitors) {
			id := minimizedCaptionIdentity(hwnd)
			if !id.Valid() || !sameSession(id.PID) || !ordinaryCloseProcess(id) || !sameCloseClass(id.Class) {
				continue
			}
			if z, _, _ := pIsIconic.Call(hwnd); z == 0 {
				continue
			}
			if !stockShellAbsent() || !id.Equal(minimizedCaptionIdentity(hwnd)) {
				continue
			}
			var r rect
			if n, _, _ := pWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&r))); n == 0 {
				continue
			}
			visible := false
			for _, m := range monitors {
				if model.MinimizedCaptionStub(true, asBounds(r), asBounds(m.Info.Monitor)) {
					visible = true
					break
				}
			}
			if !visible {
				continue
			}
			if z, _, _ := pIsIconic.Call(hwnd); z == 0 {
				continue
			}
			x, y := int32(-32000), int32(-32000)
			pSetWindowPos.Call(hwnd, 0, uintptr(int64(x)), uintptr(int64(y)), 0, 0, 0x0001|0x0004|0x0010|0x4000)
		}
	}()
}
