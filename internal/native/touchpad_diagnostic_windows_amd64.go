//go:build windows && amd64

package native

import (
	"errors"
	"fmt"
	"runtime"
	"syscall"
	"time"
	"unsafe"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
)

var touchpadRegisterRaw = user32.NewProc("RegisterRawInputDevices")

type touchpadRawRegistration struct {
	Page, Usage uint16
	Flags       uint32
	Target      uintptr
}

// RunTouchpadDiagnostic is an explicitly invoked, time-bounded, read-only
// console diagnostic. It registers only the Digitizer/Touchpad usage, counts
// synthetic recognition results without dispatching them, and unregisters on
// exit. It does not change settings, stop Explorer, record coordinates, capture
// keyboards/mice, or start any shell action. Windows' own gestures remain active.
func RunTouchpadDiagnostic(seconds int) error {
	return runTouchpadDiagnostic(seconds, false)
}

// RunTouchpadPreflight is an explicitly launched, read-only prerequisite. It
// fails unless all four three-finger directions are verified on one device.
func RunTouchpadPreflight(seconds int) error {
	return runTouchpadDiagnostic(seconds, true)
}

func runTouchpadDiagnostic(seconds int, strict bool) error {
	if seconds < 5 || seconds > 30 {
		return errors.New("diagnostic duration must be 5–30 seconds")
	}
	if touchpadRegisterRaw.Find() != nil {
		return errors.New("Raw Input registration unavailable")
	}
	if windows.GetCurrentProcessToken().IsElevated() {
		return errors.New("run diagnostic as your normal user")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	// This is permission to count an expressly requested diagnostic only;
	// no host action dispatch or Windows gesture takeover occurs.
	session, err := newNativeTouchpadSession(model.TouchpadGesturePlan{Three: [4]bool{true, true, true, true}, Four: [4]bool{true, false, true, false}}, true)
	if err != nil {
		return err
	}
	defer session.close()
	var received, accepted, rejected uint64
	var verified bool
	var evidence touchpadEvidence
	var counts [11]uint64
	record := func(a []model.TouchpadGesture) {
		for _, v := range a {
			if v > model.GestureNone && int(v) < len(counts) {
				counts[v]++
			}
		}
	}
	var destroyed bool
	deadline := time.Now().Add(time.Duration(seconds) * time.Second)
	callback := syscall.NewCallback(func(hwnd, msg, wp, lp uintptr) uintptr {
		switch msg {
		case 0x00ff: // WM_INPUT, always allow default processing
			received++
			acts, e := session.acceptRaw(lp, time.Now())
			if e != nil {
				rejected++
			} else {
				accepted++
			}
			verified = verified || session.layout.Device != 0
			evidence.observe(session.layout.Device, acts, e == nil)
			record(acts)
		case 0x00fe: // WM_INPUT_DEVICE_CHANGE
			if wp == 2 {
				a := session.deviceRemoved(uint64(lp))
				evidence.observe(session.layout.Device, []model.TouchpadGesture{a}, true)
				record([]model.TouchpadGesture{a})
			}
		case 0x0113:
			a := session.expire(time.Now())
			evidence.observe(session.layout.Device, []model.TouchpadGesture{a}, true)
			record([]model.TouchpadGesture{a})
			if !time.Now().Before(deadline) {
				pDestroyWindow.Call(hwnd)
			}
			return 0
		case 0x0002: // WM_DESTROY
			destroyed = true
			pQuit.Call(0)
			return 0
		}
		r, _, _ := pDef.Call(hwnd, msg, wp, lp)
		return r
	})
	class, _ := windows.UTF16PtrFromString(fmt.Sprintf("WinGoTouchpadDiagnostic-%d", windows.GetCurrentProcessId()))
	instance, _, _ := pModule.Call(0)
	wc := wndClass{Size: uint32(unsafe.Sizeof(wndClass{})), Proc: callback, Instance: instance, Class: class}
	if n, _, _ := pRegister.Call(uintptr(unsafe.Pointer(&wc))); n == 0 {
		return errors.New("diagnostic window class unavailable")
	}
	defer func() {
		user32.NewProc("UnregisterClassW").Call(uintptr(unsafe.Pointer(class)), instance)
		runtime.KeepAlive(class)
	}()
	// HWND_MESSAGE, not an Explorer or taskbar class.
	hwnd, _, _ := pCreate.Call(0, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(class)), 0, 0, 0, 0, 0, ^uintptr(2), 0, instance, 0)
	if hwnd == 0 {
		return errors.New("diagnostic message window unavailable")
	}
	defer func() {
		if !destroyed {
			pDestroyWindow.Call(hwnd)
		}
	}()
	reg := touchpadRawRegistration{Page: 0x0d, Usage: 0x05, Flags: 0x100 | 0x2000, Target: hwnd}
	if n, _, _ := touchpadRegisterRaw.Call(uintptr(unsafe.Pointer(&reg)), 1, unsafe.Sizeof(reg)); n == 0 {
		return errors.New("touchpad Raw Input subscription denied")
	}
	defer func() {
		unreg := touchpadRawRegistration{Page: 0x0d, Usage: 0x05, Flags: 1}
		touchpadRegisterRaw.Call(uintptr(unsafe.Pointer(&unreg)), 1, unsafe.Sizeof(unreg))
	}()
	if n, _, _ := pSetTimer.Call(hwnd, 1, 100, 0); n == 0 {
		return errors.New("diagnostic timer unavailable")
	}
	defer pKillTimer.Call(hwnd, 1)
	fmt.Printf("Touchpad diagnostic: %d seconds. Repeat 3-finger left/right/up/down and 4-finger left/right twice. Lift all fingers between each swipe. Windows gestures remain active. No contacts or device IDs are recorded.\n", seconds)
	var m msg
	for {
		r, _, _ := pGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) < 0 {
			return errors.New("diagnostic message loop failed")
		}
		if r == 0 {
			break
		}
		pTranslate.Call(uintptr(unsafe.Pointer(&m)))
		pDispatch.Call(uintptr(unsafe.Pointer(&m)))
	}
	fmt.Printf("\nVerified precision descriptor: %v\nRaw messages: %d, accepted: %d, rejected: %d\n", verified, received, accepted, rejected)
	fmt.Printf("3-finger app previous/next: %d/%d; steps previous/next: %d/%d; commit/cancel: %d/%d\n", counts[model.GestureSwitchPrevious], counts[model.GestureSwitchNext], counts[model.GestureSwitchStepPrevious], counts[model.GestureSwitchStepNext], counts[model.GestureSwitchCommit], counts[model.GestureSwitchCancel])
	fmt.Printf("3-finger overview/desktop: %d/%d; 4-finger desktop previous/next: %d/%d\n", counts[model.GestureWorkspaceOverview], counts[model.GestureShowDesktop], counts[model.GestureWorkspacePrevious], counts[model.GestureWorkspaceNext])
	fmt.Printf("Three-finger preflight evidence: %v\n", evidence.ready())
	fmt.Println("These counts are read-only recognition, not actual shell actions. A zero count does not prove missing hardware support.")
	if strict && !evidence.ready() {
		return errors.New("all four three-finger directions were not verified; leave Windows gestures unchanged")
	}
	return nil
}
