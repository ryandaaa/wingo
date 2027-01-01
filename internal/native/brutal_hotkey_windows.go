//go:build windows

package native

import (
	"errors"
	"runtime"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
)

// Windows reserves the Win modifier; RegisterHotKey can refuse Win+R even
// without Explorer. Only during the user's temporary-shell session, the
// fallback recognizes only explicit core shell chords on a dedicated message-pump thread.
// No keystroke logging, no general-purpose keyboard recording or injection.
var brutalSetHook = user32.NewProc("SetWindowsHookExW")
var brutalUnhook = user32.NewProc("UnhookWindowsHookEx")
var brutalNextHook = user32.NewProc("CallNextHookEx")
var brutalPeek = user32.NewProc("PeekMessageW")
var brutalPostThread = user32.NewProc("PostThreadMessageW")
var brutalHookTarget atomic.Uintptr
var brutalHookMask atomic.Uint32
var brutalHookStop windows.Handle             // hook thread only
var brutalRunFilter model.TemporaryShellChord // hook thread only

type brutalKeyData struct {
	VK, Scan, Flags, Time uint32
	Extra                 uintptr
}

var brutalRunCallback = syscall.NewCallback(func(code, wParam, lParam uintptr) uintptr {
	if int32(code) == 0 && lParam != 0 && brutalHookTarget.Load() != 0 {
		if wParam == 0x100 || wParam == 0x104 || wParam == 0x101 || wParam == 0x105 {
			v := (*brutalKeyData)(unsafe.Pointer(lParam))
			if !eventIsSet(brutalHookStop) {
				consume, action := brutalRunFilter.ObserveActions(v.VK, wParam == 0x100 || wParam == 0x104, v.Flags&0x10 != 0, model.ShellChordAction(brutalHookMask.Load()))
				var id uintptr
				switch action {
				case model.ShellChordTopBar:
					id = brutalTopBarID
				case model.ShellChordWorkspaces:
					id = brutalWorkspacesID
				case model.ShellChordRun:
					id = brutalRunID
				case model.ShellChordVolumeMute:
					id = brutalVolumeMuteID
				case model.ShellChordVolumeDown:
					id = brutalVolumeDownID
				case model.ShellChordVolumeUp:
					id = brutalVolumeUpID
				case model.ShellChordSwitch:
					id = brutalSwitchID
				case model.ShellChordSwitchBack:
					id = brutalSwitchBackID
				case model.ShellChordSwitchCancel:
					id = brutalSwitchCancelID
				case model.ShellChordSwitchCommit:
					id = brutalSwitchCommitID
				case model.ShellChordStart:
					id = brutalStartID
				case model.ShellChordFiles:
					id = brutalFilesID
				case model.ShellChordStudio:
					id = brutalStudioID
				case model.ShellChordDesktop:
					id = brutalDesktopID
				case model.ShellChordSearch:
					id = brutalSearchID
				case model.ShellChordClose:
					id = brutalCloseID
				}
				if id != 0 {
					if target := brutalHookTarget.Load(); target != 0 {
						pPostMessage.Call(target, 0x0312, id, 0)
					}
				}
				if consume {
					return 1
				}

			}
		}
	}
	r, _, _ := brutalNextHook.Call(0, code, wParam, lParam)
	return r
})

type brutalRunHook struct {
	thread uint32
	done   <-chan struct{}
}

func startBrutalRunHook(hwnd uintptr, stopName string, mask model.ShellChordAction) (*brutalRunHook, error) {
	if hwnd == 0 || !brutalHookTarget.CompareAndSwap(0, hwnd) {
		return nil, errors.New("Recovery hotkey hook is unavailable")
	}
	brutalHookMask.Store(uint32(mask))
	type startup struct {
		thread uint32
		err    error
	}
	ready := make(chan startup, 1)
	done := make(chan struct{})
	cancel := make(chan struct{})
	accepted := make(chan struct{})
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		defer close(done)
		defer brutalHookTarget.Store(0)
		stop, e := openBrutalEvent(stopName, windows.SYNCHRONIZE)
		if e != nil {
			ready <- startup{err: e}
			return
		}
		brutalHookStop = stop
		defer func() { windows.CloseHandle(stop); brutalHookStop = 0 }()
		brutalRunFilter = model.TemporaryShellChord{}
		// Initialize modifier state before installing; the callback itself never
		// queries asynchronous key state for the current input.
		for _, key := range []uint32{0x5b, 0x5c, 0xa2, 0xa3, 0xa4, 0xa5, 0xa0, 0xa1} {
			if v, _, _ := pGetKey.Call(uintptr(key)); int16(v) < 0 {
				brutalRunFilter.ObserveActions(key, true, false, 0)
			}
		}
		var m msg
		brutalPeek.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0, 0) // create thread queue
		module, _, _ := pModule.Call(0)
		hook, _, e := brutalSetHook.Call(13, brutalRunCallback, module, 0)
		if hook == 0 {
			if e == nil {
				e = errors.New("Win+R recovery hook installation failed")
			}
			ready <- startup{err: e}
			return
		}
		defer brutalUnhook.Call(hook)
		select {
		case <-cancel:
			return
		default:
		}
		ready <- startup{thread: windows.GetCurrentThreadId()}
		select {
		case <-accepted:
		case <-cancel:
			return
		}
		for {
			v, _, _ := pGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
			if int32(v) <= 0 {
				return
			}
			pTranslate.Call(uintptr(unsafe.Pointer(&m)))
			pDispatch.Call(uintptr(unsafe.Pointer(&m)))
		}
	}()
	select {
	case r := <-ready:
		if r.err != nil {
			return nil, r.err
		}
		close(accepted)
		return &brutalRunHook{thread: r.thread, done: done}, nil
	case <-time.After(1500 * time.Millisecond):
		close(cancel)
		return nil, errors.New("Recovery keyboard chord did not initialize")
	}
}
func (h *brutalRunHook) close() {
	if h == nil {
		return
	}
	brutalHookMask.Store(0)
	brutalHookTarget.Store(0)
	brutalPostThread.Call(uintptr(h.thread), 0x12, 0, 0) // WM_QUIT, never global input
	select {
	case <-h.done:
	case <-time.After(400 * time.Millisecond):
	}
}
func (h *brutalRunHook) alive() bool {
	if h == nil {
		return false
	}
	select {
	case <-h.done:
		return false
	default:
		return true
	}
}
