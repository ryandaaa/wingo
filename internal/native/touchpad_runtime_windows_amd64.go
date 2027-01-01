//go:build windows && amd64

package native

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"time"
	"unsafe"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
)

const touchpadRuntimeTimer = 0x74a1

var threeFingerPlan = model.TouchpadGesturePlan{Three: [4]bool{true, true, true, true}}

type dockTouchpadRuntime struct {
	session     *nativeTouchpadSession
	dispatch    model.TouchpadDispatch
	ready, stop windows.Handle
	timer       bool
	bad         int
}

// Physical preflight is a bounded read-only child of the opted-in session.
// It must see all four three-finger directions before any setting changes.
func runTouchpadPhysicalPreflight() (bool, error) {
	if _, ok := touchpadKnownCacheIDs(); !ok {
		return false, errors.New("Three-finger takeover is not verified for this Windows build")
	}
	title, _ := windows.UTF16PtrFromString("WinGo experimental three-finger gestures")
	body, _ := windows.UTF16PtrFromString("Windows' three-finger gestures will be temporarily replaced only during this session, with backup and recovery. Two- and four-finger settings are unchanged.\r\n\r\nAfter choosing Yes, repeatedly swipe three fingers left, right, up and down for 25 seconds, lifting all fingers between swipes. Windows' own gestures still work during this read-only test. If the input cannot be verified, WinGo will not change settings or stop Explorer.\r\n\r\nRun the test now?")
	v, _, _ := brutalMessageBox.Call(0, uintptr(unsafe.Pointer(body)), uintptr(unsafe.Pointer(title)), 0x4|0x30|0x100|0x10000)
	if v != 6 {
		return false, nil
	}
	exe, e := os.Executable()
	if e != nil {
		return false, e
	}
	ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
	defer cancel()
	if e = exec.CommandContext(ctx, exe, "-touchpad-preflight").Run(); e != nil {
		return false, errors.New("Touchpad preflight could not verify all four three-finger directions; Windows settings and Explorer were not changed")
	}
	return true, nil
}

func (h *host) startDockTouchpad() error {
	if h.state.OverlayTouchpadReady == "" {
		return nil
	}
	if !h.state.OverlayBrutal || !h.state.IndependentDock() || touchpadRegisterRaw.Find() != nil {
		return errors.New("Touchpad gesture registration unavailable")
	}
	ready, e := openBrutalEvent(h.state.OverlayTouchpadReady, windows.SYNCHRONIZE)
	if e != nil {
		return e
	}
	stop, e := openBrutalEvent(h.state.OverlayStop, windows.SYNCHRONIZE)
	if e != nil {
		windows.CloseHandle(ready)
		return e
	}
	session, e := newNativeTouchpadSession(threeFingerPlan, true)
	if e != nil {
		windows.CloseHandle(ready)
		windows.CloseHandle(stop)
		return e
	}
	reg := touchpadRawRegistration{Page: 0x0d, Usage: 0x05, Flags: 0x100 | 0x2000, Target: h.hwnd}
	if n, _, _ := touchpadRegisterRaw.Call(uintptr(unsafe.Pointer(&reg)), 1, unsafe.Sizeof(reg)); n == 0 {
		session.close()
		windows.CloseHandle(ready)
		windows.CloseHandle(stop)
		return errors.New("Touchpad Raw Input registration denied; Explorer was not stopped")
	}
	h.touchpadRuntime = &dockTouchpadRuntime{session: session, ready: ready, stop: stop}
	return nil
}
func (h *host) touchpadLeaseActive() bool {
	d := h.touchpadRuntime
	if d == nil || !h.state.BrutalActive {
		return false
	}
	ready, rerr := windows.WaitForSingleObject(d.ready, 0)
	stop, serr := windows.WaitForSingleObject(d.stop, 0)
	// Unknown wait state fails closed. The watchdog revokes the ready event
	// and signals stop before restoring the original gesture settings.
	return rerr == nil && serr == nil && ready == windows.WAIT_OBJECT_0 && stop == uint32(windows.WAIT_TIMEOUT)
}
func (h *host) interruptDockTouchpad() {
	d := h.touchpadRuntime
	if d == nil {
		return
	}
	d.session.assembler.reset()
	d.session.stream.cancel()
	if d.dispatch.Interrupt() == model.TouchpadActionCancel {
		h.closeWindowSwitcher()
	}
}
func (h *host) stopDockTouchpad() {
	d := h.touchpadRuntime
	if d == nil {
		return
	}
	d.dispatch.Interrupt()
	if d.timer {
		pKillTimer.Call(h.hwnd, touchpadRuntimeTimer)
	}
	unreg := touchpadRawRegistration{Page: 0x0d, Usage: 0x05, Flags: 1}
	touchpadRegisterRaw.Call(uintptr(unsafe.Pointer(&unreg)), 1, unsafe.Sizeof(unreg))
	d.session.close()
	windows.CloseHandle(d.ready)
	windows.CloseHandle(d.stop)
	h.touchpadRuntime = nil
}
func (h *host) dispatchDockTouchpad(g model.TouchpadGesture) {
	d := h.touchpadRuntime
	if d == nil {
		return
	}
	active := h.touchpadLeaseActive()
	switch d.dispatch.Apply(g, threeFingerPlan, active, h.state.Panel == "Window switcher") {
	case model.TouchpadActionPrevious:
		h.stepWindowSwitcher(-1)
	case model.TouchpadActionNext:
		h.stepWindowSwitcher(1)
	case model.TouchpadActionCommit:
		h.commitWindowSwitcher()
	case model.TouchpadActionCancel:
		if active {
			h.cancelWindowSwitcher()
		} else {
			h.closeWindowSwitcher()
		}
	case model.TouchpadActionOverview:
		h.stopSwitchFocus()
		h.workspaceAction("workspace:panel")
		h.redraw(h.hwnd)
		pSetForeground.Call(h.hwnd)
	case model.TouchpadActionDesktop:
		h.showDesktopAction()
		h.redraw(h.hwnd)
	}
}
func (h *host) handleDockTouchpadRaw(raw uintptr) {
	d := h.touchpadRuntime
	if d == nil {
		return
	}
	if !h.touchpadLeaseActive() {
		h.interruptDockTouchpad()
		return
	}
	old := d.session.layout.Device
	actions, e := d.session.acceptRaw(raw, time.Now())
	if old != 0 && old != d.session.layout.Device {
		h.interruptDockTouchpad()
		_ = brutalSignalStop(h.state)
		return
	}
	if e != nil {
		h.interruptDockTouchpad()
		d.bad++
		// Never continue disabling Windows gestures on an unsupported stream.
		if d.bad >= 16 {
			_ = brutalSignalStop(h.state)
		}
		return
	}
	d.bad = 0
	for _, a := range actions {
		h.dispatchDockTouchpad(a)
	}
	if !d.timer && !d.session.stream.last.IsZero() {
		if n, _, _ := pSetTimer.Call(h.hwnd, touchpadRuntimeTimer, 120, 0); n != 0 {
			d.timer = true
		} else {
			h.interruptDockTouchpad()
			_ = brutalSignalStop(h.state)
		}
	}
}
func (h *host) handleDockTouchpadRemoval(device uintptr) {
	d := h.touchpadRuntime
	if d == nil {
		return
	}
	same := d.session.layout.Device == uint64(device)
	a := d.session.deviceRemoved(uint64(device))
	if same {
		h.interruptDockTouchpad()
		if h.touchpadLeaseActive() {
			_ = brutalSignalStop(h.state)
		}
	} else {
		h.dispatchDockTouchpad(a)
	}
}
func (h *host) tickDockTouchpad() {
	d := h.touchpadRuntime
	if d == nil {
		return
	}
	if !h.touchpadLeaseActive() {
		h.interruptDockTouchpad()
	} else {
		h.dispatchDockTouchpad(d.session.expire(time.Now()))
	}
	if d.timer && d.session.stream.last.IsZero() {
		pKillTimer.Call(h.hwnd, touchpadRuntimeTimer)
		d.timer = false
	}
}
