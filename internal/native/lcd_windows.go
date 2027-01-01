//go:build windows

package native

// Windows display-brightness driver interface, matching the WinRust
// common/src/brightness.rs behavior (MIT OR Apache-2.0).
import (
	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
	"time"
	"unsafe"
)

var (
	pDisplayConfigSizes = user32.NewProc("GetDisplayConfigBufferSizes")
	pQueryDisplayConfig = user32.NewProc("QueryDisplayConfig")
	pDisplayDeviceInfo  = user32.NewProc("DisplayConfigGetDeviceInfo")
)

type displayLUID struct {
	Low  uint32
	High int32
}
type displaySource struct {
	Adapter         displayLUID
	ID, Mode, Flags uint32
}
type displayTarget struct {
	Adapter                                                          displayLUID
	ID, Mode, Technology, Rotation, Scaling                          uint32
	RefreshNumerator, RefreshDenominator, Scanline, Available, Flags uint32
}
type displayPath struct {
	Source displaySource
	Target displayTarget
	Flags  uint32
}
type displayMode struct {
	Type, ID uint32
	Adapter  displayLUID
	Data     [6]uint64
}
type monitorInfoEx struct {
	Info   monitorInfo
	Device [32]uint16
}
type sourceName struct {
	Type, Size uint32
	Adapter    displayLUID
	ID         uint32
	Device     [32]uint16
}

var _ [72 - unsafe.Sizeof(displayPath{})]byte
var _ [unsafe.Sizeof(displayPath{}) - 72]byte
var _ [64 - unsafe.Sizeof(displayMode{})]byte
var _ [unsafe.Sizeof(displayMode{}) - 64]byte

func internalMonitor(hmon uintptr) (bool, bool) {
	if pDisplayConfigSizes.Find() != nil || pQueryDisplayConfig.Find() != nil || pDisplayDeviceInfo.Find() != nil {
		return false, false
	}
	info := monitorInfoEx{}
	info.Info.Size = uint32(unsafe.Sizeof(info))
	if r, _, _ := pMonitorInfo.Call(hmon, uintptr(unsafe.Pointer(&info))); r == 0 {
		return false, false
	}
	for attempt := 0; attempt < 2; attempt++ {
		var n, m uint32
		if r, _, _ := pDisplayConfigSizes.Call(2, uintptr(unsafe.Pointer(&n)), uintptr(unsafe.Pointer(&m))); r != 0 || n == 0 || m == 0 || n > 128 || m > 1024 {
			return false, false
		}
		paths := make([]displayPath, n)
		modes := make([]displayMode, m)
		r, _, _ := pQueryDisplayConfig.Call(2, uintptr(unsafe.Pointer(&n)), uintptr(unsafe.Pointer(&paths[0])), uintptr(unsafe.Pointer(&m)), uintptr(unsafe.Pointer(&modes[0])), 0)
		if r == 122 {
			continue
		}
		if r != 0 || n > uint32(len(paths)) {
			return false, false
		}
		for _, p := range paths[:n] {
			name := sourceName{Type: 1, Size: uint32(unsafe.Sizeof(sourceName{})), Adapter: p.Source.Adapter, ID: p.Source.ID}
			if r, _, _ := pDisplayDeviceInfo.Call(uintptr(unsafe.Pointer(&name))); r == 0 && name.Device == info.Device {
				return model.IsInternalDisplayTechnology(p.Target.Technology), true
			}
		}
	}
	return false, false
}
func lcdBrightness(set *int) brightnessResult {
	p, _ := windows.UTF16PtrFromString(`\\.\LCD`)
	h, err := windows.CreateFile(p, windows.GENERIC_READ|windows.GENERIC_WRITE, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, nil, windows.OPEN_EXISTING, 0, 0)
	if err != nil {
		return brightnessResult{}
	}
	defer windows.CloseHandle(h)
	read := func() (int, bool) {
		var n uint32
		b := [3]byte{}
		if e := windows.DeviceIoControl(h, 0x230498, nil, 0, &b[0], 3, &n, nil); e != nil || n < 3 {
			return 0, false
		}
		var status powerStatus
		pGetPower.Call(uintptr(unsafe.Pointer(&status)))
		v := b[2]
		if status.AC == 1 {
			v = b[1]
		}
		if v > 100 {
			return 0, false
		}
		return int(v), true
	}
	before, beforeOK := read()
	if set == nil {
		return brightnessResult{value: before, available: beforeOK, confirmed: beforeOK}
	}
	v := byte(max(0, min(100, *set)))
	in := [3]byte{3, v, v}
	var n uint32
	if err = windows.DeviceIoControl(h, 0x23049c, &in[0], 3, nil, 0, &n, nil); err != nil {
		return brightnessResult{value: before, available: beforeOK, confirmed: beforeOK}
	}
	value, confirmed := model.BrightnessReadback(before, beforeOK, *set, read, time.Sleep)
	return brightnessResult{value: value, available: true, written: true, confirmed: confirmed}
}
