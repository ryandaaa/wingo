//go:build windows && amd64

package native

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
	"unsafe"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
)

var (
	touchpadImmersiveShell   = windows.GUID{Data1: 0xc2f03a33, Data2: 0x21f5, Data3: 0x47fa, Data4: [8]byte{0xb4, 0xbb, 0x15, 0x63, 0x62, 0xa2, 0xf2, 0x39}}
	touchpadServiceProvider  = windows.GUID{Data1: 0x6d5140c1, Data2: 0x7436, Data3: 0x11ce, Data4: [8]byte{0x80, 0x34, 0x00, 0xaa, 0x00, 0x60, 0x09, 0xfa}}
	touchpadSettingsCacheSID = windows.GUID{Data1: 0x53660488, Data2: 0x8855, Data3: 0x460b, Data4: [8]byte{0xa9, 0xab, 0x5c, 0xfc, 0x6b, 0x50, 0x12, 0xca}}
	touchpadSettingsCacheIID = windows.GUID{Data1: 0x4214f6fa, Data2: 0xeb36, Data3: 0x4e2f, Data4: [8]byte{0x9c, 0xa2, 0x23, 0xfd, 0xc1, 0x83, 0x2d, 0xf7}}
)

// Private Windows shell settings cache IDs are pinned strictly to the
// referenced 24H2 build. No probing of unrelated IDs when the build differs.
// Four-finger cache IDs are not verified and are deliberately out of scope.
func touchpadKnownCacheIDs() (ids [5]uint32, ok bool) {
	v := windows.RtlGetVersion()
	if v == nil || v.BuildNumber != 26100 {
		return ids, false
	}
	return [5]uint32{0x11, 0x14, 0x16, 0x18, 0x1a}, true
}
func touchpadCacheExpected(v model.TouchpadThreeSettings) [5]uint32 {
	out := [5]uint32{1, 1, 2, 1, 3}
	for i, x := range v {
		if x.Present {
			out[i] = x.Value
		}
	}
	return out
}
func withTouchpadCache(fn func(uintptr, [5]uint32) error) error {
	ids, known := touchpadKnownCacheIDs()
	if !known {
		return errors.New("Windows touchpad settings cache build not verified")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hr, _, _ := pCoInitialize.Call(0, 2)
	if failed(hr) {
		return errors.New("could not initialize touchpad settings cache")
	}
	defer pCoUninitialize.Call()
	var provider uintptr
	hr, _, _ = pCoCreate.Call(uintptr(unsafe.Pointer(&touchpadImmersiveShell)), 0, 4,
		uintptr(unsafe.Pointer(&touchpadServiceProvider)), uintptr(unsafe.Pointer(&provider)))
	if failed(hr) || provider == 0 {
		return errors.New("Windows touchpad settings cache not available")
	}
	defer com(provider, 2)
	var cache uintptr
	if failed(com(provider, 3, uintptr(unsafe.Pointer(&touchpadSettingsCacheSID)), uintptr(unsafe.Pointer(&touchpadSettingsCacheIID)), uintptr(unsafe.Pointer(&cache)))) || cache == 0 {
		return errors.New("touchpad settings cache interface unavailable")
	}
	defer com(cache, 2)
	return fn(cache, ids)
}
func verifyTouchpadCache(cache uintptr, ids [5]uint32, v model.TouchpadThreeSettings) error {
	want := touchpadCacheExpected(v)
	for i, id := range ids {
		var got uint32
		if failed(com(cache, 5, uintptr(id), uintptr(unsafe.Pointer(&got)))) || got != want[i] {
			return fmt.Errorf("gesture cache did not confirm setting %d", i+1)
		}
	}
	return nil
}
func notifyTouchpadCache(cache uintptr, ids [5]uint32, v model.TouchpadThreeSettings) error {
	for i, id := range ids {
		if failed(com(cache, 3, uintptr(id))) {
			return fmt.Errorf("gesture cache refresh failed for setting %d", i+1)
		}
	}
	return verifyTouchpadCache(cache, ids, v)
}

// Cache access is isolated from the owner of the durable journal. A
// blocked private COM call can never trap the registry recovery goroutine.
func RunTouchpadCacheHelper(refresh bool) error {
	if windows.GetCurrentProcessToken().IsElevated() {
		return errors.New("touchpad cache requires the normal user")
	}
	if _, _, e := requireStockExplorer(); e != nil {
		return errors.New("stock Explorer is not verified")
	}
	store, e := openTouchpadRegistryStore(false)
	if e != nil {
		return e
	}
	defer store.key.Close()
	v, e := model.ReadTouchpadThreeSettings(store)
	if e != nil {
		return e
	}
	return withTouchpadCache(func(cache uintptr, ids [5]uint32) error {
		if refresh {
			return notifyTouchpadCache(cache, ids, v)
		}
		return verifyTouchpadCache(cache, ids, v)
	})
}
func runTouchpadCacheHelper(refresh bool) error {
	exe, e := os.Executable()
	if e != nil {
		return e
	}
	mode := "-touchpad-cache-check"
	if refresh {
		mode = "-touchpad-cache-refresh"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	// CommandContext terminates only this exact owned helper on timeout.
	// The helper has no registry write permission or write path.
	output, e := exec.CommandContext(ctx, exe, mode).CombinedOutput()
	if ctx.Err() != nil {
		return errors.New("touchpad cache helper timed out")
	}
	if e != nil {
		msg := strings.TrimSpace(string(output))
		if msg == "" {
			msg = e.Error()
		}
		return fmt.Errorf("touchpad cache: %s", msg)
	}
	return nil
}

type temporaryTouchpadLease struct {
	store  touchpadRegistryStore
	lock   windows.Handle
	closed bool
}

// The verified supervisor/guardian may call this only after explicit
// consent while the verified stock shell is available. It remains dormant
// until wired into a recoverable session. Cache helper is time bounded.
func beginTemporaryTouchpadLease(confirmed bool) (*temporaryTouchpadLease, error) {
	if !confirmed {
		return nil, errors.New("gesture takeover not confirmed")
	}
	if _, known := touchpadKnownCacheIDs(); !known {
		return nil, errors.New("Windows touchpad build not verified")
	}
	if _, _, e := requireStockExplorer(); e != nil {
		return nil, e
	}
	lock, e := touchpadRecoveryMutex()
	if e != nil {
		return nil, e
	}
	store, e := openTouchpadRegistryStore(true)
	if e != nil {
		windows.CloseHandle(lock)
		return nil, e
	}
	cleanup := func() { store.key.Close(); windows.CloseHandle(lock) }
	if _, pending, e := store.Backup(); e != nil || pending {
		cleanup()
		return nil, errors.New("pending or unreadable gesture recovery; restore first")
	}
	old, e := model.ReadTouchpadThreeSettings(store)
	if e != nil {
		cleanup()
		return nil, e
	}
	if e = runTouchpadCacheHelper(false); e != nil {
		cleanup()
		return nil, e
	}
	if e = model.BeginTouchpadThreeLease(store, old); e != nil {
		if _, re := restoreTouchpadAndRefresh(store); re != nil {
			e = fmt.Errorf("%v; %w", e, re)
		}
		cleanup()
		return nil, e
	}
	if e = runTouchpadCacheHelper(true); e == nil {
		if v, re := model.ReadTouchpadThreeSettings(store); re != nil || v != model.ThreeGestureDisabledSettings() {
			e = errors.New("gesture target changed during cache refresh")
		}
	}
	if e != nil {
		if _, re := restoreTouchpadAndRefresh(store); re != nil {
			e = fmt.Errorf("%v; gesture recovery pending: %w", e, re)
		}
		cleanup()
		return nil, e
	}
	return &temporaryTouchpadLease{store: store, lock: lock}, nil
}

func restoreTouchpadAndRefresh(store touchpadRegistryStore) (model.TouchpadRestoreOutcome, error) {
	return model.RestoreTouchpadThreeLease(store, func() error {
		// Never start immersive shell while Explorer is absent. Restore the
		// registry first, but keep its recovery record until stock Explorer
		// is back and a bounded cache refresh has verified all values.
		if _, _, e := requireStockExplorer(); e != nil {
			return errors.New("Windows Explorer unavailable; restart Explorer and run Restore WinGo gestures.cmd")
		}
		return runTouchpadCacheHelper(true)
	})
}
func (l *temporaryTouchpadLease) restore() (model.TouchpadRestoreOutcome, error) {
	if l == nil || l.closed {
		return model.TouchpadRestoreOutcome{}, nil
	}
	l.closed = true
	defer l.store.key.Close()
	defer windows.CloseHandle(l.lock)
	return restoreTouchpadAndRefresh(l.store)
}

func CheckTouchpadGestureSettings() error {
	store, e := openTouchpadRegistryStore(false)
	if e != nil {
		return e
	}
	defer store.key.Close()
	v, e := model.ReadTouchpadThreeSettings(store)
	if e != nil {
		return e
	}
	_, pending, e := store.Backup()
	if e != nil {
		return e
	}
	msg := "Three-finger Windows gesture settings (read-only):\n"
	for i, x := range v {
		text := "absent"
		if x.Present {
			text = fmt.Sprintf("DWORD %d", x.Value)
		}
		msg += touchpadThreeNames[i] + ": " + text + "\n"
	}
	msg += fmt.Sprintf("\nPending touchpad recovery backup: %v", pending)
	title, _ := windows.UTF16PtrFromString("WinGo touchpad check")
	body, _ := windows.UTF16PtrFromString(msg)
	brutalMessageBox.Call(0, uintptr(unsafe.Pointer(body)), uintptr(unsafe.Pointer(title)), 0x40)
	runtime.KeepAlive(title)
	runtime.KeepAlive(body)
	return nil
}
func RestoreTouchpadGestureSettings() error {
	lock, e := touchpadRecoveryMutex()
	if e != nil {
		return e
	}
	defer windows.CloseHandle(lock)
	store, e := openTouchpadRegistryStore(true)
	if e != nil {
		return e
	}
	defer store.key.Close()
	out, e := restoreTouchpadAndRefresh(store)
	if e != nil {
		return e
	}
	msg := "Three-finger gesture recovery complete (or no pending backup)."
	if out.ExternalMask != 0 {
		msg += " External changes to gesture settings were preserved."
	}
	msg += " If Explorer is missing, use Ctrl+Shift+Esc > Run new task > explorer.exe."
	title, _ := windows.UTF16PtrFromString("WinGo touchpad recovery")
	body, _ := windows.UTF16PtrFromString(msg)
	brutalMessageBox.Call(0, uintptr(unsafe.Pointer(body)), uintptr(unsafe.Pointer(title)), 0x40)
	runtime.KeepAlive(title)
	runtime.KeepAlive(body)
	return nil
}

func (l *temporaryTouchpadLease) restoreRegistry() error {
	if l == nil || l.closed {
		return nil
	}
	_, e := model.RestoreTouchpadThreeRegistry(l.store)
	return e
}
func (l *temporaryTouchpadLease) healthy() bool {
	if l == nil || l.closed {
		return false
	}
	current, e := model.ReadTouchpadThreeSettings(l.store)
	if e != nil || current != model.ThreeGestureDisabledSettings() {
		return false
	}
	_, pending, e := l.store.Backup()
	return e == nil && pending
}
func recoverPendingTouchpad(verifyCache bool) error {
	// Look for a journal before opening a hardware settings key. This is
	// also safe on a machine where the preflight refused gesture takeover.
	if _, pending, e := (touchpadRegistryStore{}).Backup(); e != nil {
		return e
	} else if !pending {
		return nil
	}
	lock, e := touchpadRecoveryMutex()
	if e != nil {
		return e
	} // A live guardian still owns it; never compete.
	defer windows.CloseHandle(lock)
	store, e := openTouchpadRegistryStore(true)
	if e != nil {
		return e
	}
	defer store.key.Close()
	if verifyCache {
		_, e = restoreTouchpadAndRefresh(store)
	} else {
		_, e = model.RestoreTouchpadThreeRegistry(store)
	}
	return e
}
