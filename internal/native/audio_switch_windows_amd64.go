//go:build windows && amd64

package native

import (
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
	"runtime"
	"time"
	"unsafe"
)

// Compatibility interface used by WinRust's default output switcher
// (common/src/audio.rs, pinned upstream commit). Not a documented public
// Windows API. Never instantiate it during launch or on automatic refresh.
var policyClient = windows.GUID{Data1: 0x870af99c, Data2: 0x171d, Data3: 0x4f9e, Data4: [8]byte{0xaf, 0x0d, 0xe6, 0x3d, 0xf4, 0x0c, 0x2b, 0xc9}}
var iidPolicyConfig = windows.GUID{Data1: 0xf8679f50, Data2: 0x850a, Data3: 0x41cf, Data4: [8]byte{0x9c, 0x72, 0x43, 0x0f, 0x29, 0x02, 0x90, 0xc8}}

func audioDefaultRole(e uintptr, role int) (string, error) {
	var d uintptr
	if hr := com(e, 4, 0, uintptr(role), uintptr(unsafe.Pointer(&d))); failed(hr) || d == 0 {
		return "", fmt.Errorf("Could not read default endpoint for role %d", role)
	}
	defer com(d, 2)
	id := oleString(d, 5)
	if id == "" {
		return "", fmt.Errorf("Default endpoint identity unavailable")
	}
	return id, nil
}
func switchAudioOutput(target string) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	var a audioDevice
	a.init()
	defer a.close()
	e := a.enumerator()
	if e == 0 {
		return fmt.Errorf("Core Audio unavailable")
	}
	defer com(e, 2)
	found := false
	for _, d := range outputDevices(e, "") {
		if d.ID == target {
			found = true
			break
		}
	}
	if !found {
		return fmt.Errorf("The selected output is no longer active")
	}
	var policy uintptr
	hr, _, _ := pCoCreate.Call(uintptr(unsafe.Pointer(&policyClient)), 0, 23, uintptr(unsafe.Pointer(&iidPolicyConfig)), uintptr(unsafe.Pointer(&policy)))
	if failed(hr) || policy == 0 {
		return fmt.Errorf("Default switching unavailable on this Windows version; open Sound settings")
	}
	defer com(policy, 2)
	read := func(role int) (string, error) { return audioDefaultRole(e, role) }
	set := func(role int, id string) error {
		w, err := windows.UTF16PtrFromString(id)
		if err != nil {
			return err
		}
		hr := com(policy, 13, uintptr(unsafe.Pointer(w)), uintptr(role))
		runtime.KeepAlive(w)
		if failed(hr) {
			return fmt.Errorf("Windows refused audio output switch (0x%08x)", uint32(hr))
		}
		return nil
	}
	wait := func(role int, id string) bool {
		for i := 0; i < 8; i++ {
			if v, e := read(role); e == nil && v == id {
				return true
			}
			time.Sleep(100 * time.Millisecond)
		}
		return false
	}
	return model.SwitchAudioDefaults(target, model.AudioRoleIO{Read: read, Set: set, Wait: wait})
}
