//go:build windows && amd64

package native

import (
	"golang.org/x/sys/windows"
	"math"
	"unsafe"
)

var ole32 = windows.NewLazySystemDLL("ole32.dll")
var pCoInitialize = ole32.NewProc("CoInitializeEx")
var pCoUninitialize = ole32.NewProc("CoUninitialize")
var pCoCreate = ole32.NewProc("CoCreateInstance")
var clsidMMDeviceEnumerator = windows.GUID{Data1: 0xbcde0395, Data2: 0xe52f, Data3: 0x467c, Data4: [8]byte{0x8e, 0x3d, 0xc4, 0x57, 0x92, 0x91, 0x69, 0x2e}}
var iidMMDeviceEnumerator = windows.GUID{Data1: 0xa95664d2, Data2: 0x9614, Data3: 0x4f35, Data4: [8]byte{0xa7, 0x46, 0xde, 0x8d, 0xb6, 0x36, 0x17, 0xe6}}
var iidAudioEndpointVolume = windows.GUID{Data1: 0x5cdf2c82, Data2: 0x841e, Data3: 0x4546, Data4: [8]byte{0x97, 0x22, 0x0c, 0xf7, 0x40, 0x78, 0x22, 0x9a}}

type audioDevice struct{ initialized bool }

func (a *audioDevice) init() { hr, _, _ := pCoInitialize.Call(0, 2); a.initialized = !failed(hr) }
func (a *audioDevice) close() {
	if a.initialized {
		pCoUninitialize.Call()
		a.initialized = false
	}
}
func (a *audioDevice) endpoint() uintptr {
	if !a.initialized {
		return 0
	}
	var enum, dev, vol uintptr
	hr, _, _ := pCoCreate.Call(uintptr(unsafe.Pointer(&clsidMMDeviceEnumerator)), 0, 23, uintptr(unsafe.Pointer(&iidMMDeviceEnumerator)), uintptr(unsafe.Pointer(&enum)))
	if failed(hr) || enum == 0 {
		return 0
	}
	defer com(enum, 2)
	// Default render endpoint, multimedia role.
	if failed(com(enum, 4, 0, 1, uintptr(unsafe.Pointer(&dev)))) || dev == 0 {
		return 0
	}
	defer com(dev, 2)
	if failed(com(dev, 3, uintptr(unsafe.Pointer(&iidAudioEndpointVolume)), 23, 0, uintptr(unsafe.Pointer(&vol)))) {
		return 0
	}
	return vol
}
func (a *audioDevice) read() (int, bool, bool) {
	v := a.endpoint()
	if v == 0 {
		return 0, false, false
	}
	defer com(v, 2)
	var f float32
	var mute int32
	if failed(com(v, 9, uintptr(unsafe.Pointer(&f)))) || failed(com(v, 15, uintptr(unsafe.Pointer(&mute)))) {
		return 0, false, false
	}
	return int(math.Round(float64(f) * 100)), mute != 0, true
}
func (a *audioDevice) set(percent int) bool {
	v := a.endpoint()
	if v == 0 {
		return false
	}
	defer com(v, 2)
	percent = max(0, min(100, percent))
	return !failed(com(v, 7, uintptr(math.Float32bits(float32(percent)/100)), 0))
}
func (a *audioDevice) mute(value bool) bool {
	v := a.endpoint()
	if v == 0 {
		return false
	}
	defer com(v, 2)
	m := uintptr(0)
	if value {
		m = 1
	}
	return !failed(com(v, 14, m, 0))
}
