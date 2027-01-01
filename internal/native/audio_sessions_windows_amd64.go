//go:build windows && amd64

package native

import (
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
	"math"
	"path/filepath"
	"runtime"
	"strings"
	"unsafe"
)

var (
	iidAudioSessionManager2 = windows.GUID{Data1: 0x77aa99a0, Data2: 0x1bd6, Data3: 0x484f, Data4: [8]byte{0x8b, 0xc7, 0x2c, 0x65, 0x4c, 0x9a, 0x9b, 0x6f}}
	iidAudioSessionControl2 = windows.GUID{Data1: 0xbfb7ff88, Data2: 0x7239, Data3: 0x4fc9, Data4: [8]byte{0x8f, 0xa2, 0x07, 0xc9, 0x50, 0xbe, 0x9c, 0x6d}}
	iidSimpleAudioVolume    = windows.GUID{Data1: 0x87ce5498, Data2: 0x68d6, Data3: 0x44e5, Data4: [8]byte{0x92, 0x15, 0x6d, 0xa4, 0x7e, 0xf8, 0x83, 0xd8}}
	pCoTaskMemFree          = ole32.NewProc("CoTaskMemFree")
	friendlyNameKey         = propertyKey{windows.GUID{Data1: 0xa45c254e, Data2: 0xdf1c, Data3: 0x4efd, Data4: [8]byte{0x80, 0x20, 0x67, 0xd1, 0x46, 0xa8, 0x50, 0xe0}}, 14}
)

func (a *audioDevice) enumerator() uintptr {
	if !a.initialized {
		return 0
	}
	var e uintptr
	r, _, _ := pCoCreate.Call(uintptr(unsafe.Pointer(&clsidMMDeviceEnumerator)), 0, 23, uintptr(unsafe.Pointer(&iidMMDeviceEnumerator)), uintptr(unsafe.Pointer(&e)))
	if failed(r) {
		return 0
	}
	return e
}
func defaultDevice(e uintptr) uintptr {
	var d uintptr
	if failed(com(e, 4, 0, 1, uintptr(unsafe.Pointer(&d)))) {
		return 0
	}
	return d
}
func oleString(obj uintptr, slot int) string {
	var p uintptr
	if failed(com(obj, slot, uintptr(unsafe.Pointer(&p)))) || p == 0 {
		return ""
	}
	defer pCoTaskMemFree.Call(p)
	out := make([]uint16, 0, 128)
	for i := 0; i < 8192; i++ {
		v := *(*uint16)(unsafe.Pointer(p + uintptr(i*2)))
		if v == 0 {
			return windows.UTF16ToString(out)
		}
		out = append(out, v)
	}
	return ""
}
func deviceName(d uintptr) string {
	var p uintptr
	if failed(com(d, 4, 0, uintptr(unsafe.Pointer(&p)))) || p == 0 {
		return ""
	}
	defer com(p, 2)
	return readPropertyString(p, &friendlyNameKey)
}
func outputDevices(e uintptr, defaultID string) []model.OutputDevice {
	var collection uintptr
	if failed(com(e, 3, 0, 1, uintptr(unsafe.Pointer(&collection)))) || collection == 0 {
		return nil
	}
	defer com(collection, 2)
	var count uint32
	if failed(com(collection, 3, uintptr(unsafe.Pointer(&count)))) {
		return nil
	}
	var out []model.OutputDevice
	for i := uint32(0); i < min(count, 64); i++ {
		var d uintptr
		if failed(com(collection, 4, uintptr(i), uintptr(unsafe.Pointer(&d)))) || d == 0 {
			continue
		}
		id := oleString(d, 5)
		name := deviceName(d)
		com(d, 2)
		if id != "" {
			if name == "" {
				name = "Audio output"
			}
			out = append(out, model.OutputDevice{Name: name, ID: id, Default: id == defaultID})
		}
	}
	return out
}
func processLabel(pid uint32) string {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return fmt.Sprintf("Process %d", pid)
	}
	defer windows.CloseHandle(h)
	buf := make([]uint16, 32768)
	n := uint32(len(buf))
	r, _, _ := pQueryProcess.Call(uintptr(h), 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&n)))
	if r == 0 {
		return fmt.Sprintf("Process %d", pid)
	}
	path := windows.UTF16ToString(buf[:n])
	return strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
}
func sessionEnumerator(d uintptr) uintptr {
	var manager uintptr
	if failed(com(d, 3, uintptr(unsafe.Pointer(&iidAudioSessionManager2)), 23, 0, uintptr(unsafe.Pointer(&manager)))) || manager == 0 {
		return 0
	}
	defer com(manager, 2)
	var e uintptr
	if failed(com(manager, 5, uintptr(unsafe.Pointer(&e)))) {
		return 0
	}
	return e
}

// Enumerate only the default output endpoint. GetSimpleAudioVolume is queried
// from each existing audio session, never creates a new audio session.
func visitSessions(d uintptr, visit func(model.AudioSession, uintptr) bool) {
	e := sessionEnumerator(d)
	if e == 0 {
		return
	}
	defer com(e, 2)
	var count int32
	if failed(com(e, 3, uintptr(unsafe.Pointer(&count)))) || count < 0 {
		return
	}
	for i := int32(0); i < min(count, 128); i++ {
		var control uintptr
		if failed(com(e, 4, uintptr(i), uintptr(unsafe.Pointer(&control)))) || control == 0 {
			continue
		}
		stop := func() bool {
			defer com(control, 2)
			var state int32
			if failed(com(control, 3, uintptr(unsafe.Pointer(&state)))) || state == 2 {
				return false
			}
			var c2, vol uintptr
			if failed(com(control, 0, uintptr(unsafe.Pointer(&iidAudioSessionControl2)), uintptr(unsafe.Pointer(&c2)))) || c2 == 0 {
				return false
			}
			defer com(c2, 2)
			if failed(com(control, 0, uintptr(unsafe.Pointer(&iidSimpleAudioVolume)), uintptr(unsafe.Pointer(&vol)))) || vol == 0 {
				return false
			}
			defer com(vol, 2)
			var pid uint32
			var scalar float32
			var mute int32
			if failed(com(c2, 14, uintptr(unsafe.Pointer(&pid)))) || failed(com(vol, 4, uintptr(unsafe.Pointer(&scalar)))) || failed(com(vol, 6, uintptr(unsafe.Pointer(&mute)))) {
				return false
			}
			id := oleString(c2, 13)
			if id == "" {
				return false
			}
			name := oleString(control, 4)
			if com(c2, 15) == 0 {
				name = "System sounds"
			} else if name == "" || strings.HasPrefix(name, "@") {
				name = processLabel(pid)
			}
			return visit(model.AudioSession{ID: id, Name: name, PID: pid, Volume: max(0, min(100, int(math.Round(float64(scalar)*100)))), Muted: mute != 0}, vol)
		}()
		if stop {
			return
		}
	}
}
func (a *audioDevice) details() model.AudioDetails {
	e := a.enumerator()
	if e == 0 {
		return model.AudioDetails{Status: "Core Audio is unavailable"}
	}
	defer com(e, 2)
	d := defaultDevice(e)
	if d == 0 {
		return model.AudioDetails{Outputs: outputDevices(e, ""), Status: "No default output device"}
	}
	defer com(d, 2)
	defaultID := oleString(d, 5)
	out := model.AudioDetails{Available: true, Outputs: outputDevices(e, defaultID)}
	console, _ := audioDefaultRole(e, 0)
	call, _ := audioDefaultRole(e, 2)
	for i := range out.Outputs {
		out.Outputs[i].AllRolesDefault = out.Outputs[i].ID == defaultID && defaultID == console && defaultID == call
	}
	visitSessions(d, func(s model.AudioSession, _ uintptr) bool { out.Sessions = append(out.Sessions, s); return false })
	return out
}
func (a *audioDevice) setSession(id string, percent int, mute *bool) bool {
	e := a.enumerator()
	if e == 0 {
		return false
	}
	defer com(e, 2)
	d := defaultDevice(e)
	if d == 0 {
		return false
	}
	defer com(d, 2)
	ok := false
	visitSessions(d, func(s model.AudioSession, v uintptr) bool {
		if s.ID != id {
			return false
		}
		if mute != nil {
			x := uintptr(0)
			if *mute {
				x = 1
			}
			ok = !failed(com(v, 5, x, 0))
		} else {
			ok = !failed(com(v, 3, uintptr(math.Float32bits(float32(max(0, min(100, percent)))/100)), 0))
		}
		return true
	})
	return ok
}
func readAudioDetails() model.AudioDetails {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	var a audioDevice
	a.init()
	defer a.close()
	return a.details()
}
