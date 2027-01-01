//go:build windows && amd64

package native

import (
	"errors"
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	touchpadGetRawInputData       = user32.NewProc("GetRawInputData")
	touchpadGetRawInputDeviceInfo = user32.NewProc("GetRawInputDeviceInfoW")
	touchpadHID                   = windows.NewLazySystemDLL("hid.dll")
	touchpadGetHIDCaps            = touchpadHID.NewProc("HidP_GetCaps")
)

// The Windows x64 raw receive API is not registered or used by startup.
// Call only from a future explicitly enabled WM_INPUT handler.
func readTouchpadRawPacket(raw uintptr) (rawTouchpadPacket, error) {
	const ridInput = 0x10000003
	const headerSize = 24
	fail := func() (rawTouchpadPacket, error) { return rawTouchpadPacket{}, errors.New("raw input unavailable") }
	if raw == 0 || touchpadGetRawInputData.Find() != nil {
		return fail()
	}
	var size uint32
	n, _, _ := touchpadGetRawInputData.Call(raw, ridInput, 0, uintptr(unsafe.Pointer(&size)), headerSize)
	if n != 0 || size < 32 || size > rawTouchpadMaxPacket {
		return fail()
	}
	buf := make([]byte, size)
	n, _, _ = touchpadGetRawInputData.Call(raw, ridInput, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size)), headerSize)
	runtime.KeepAlive(buf)
	if n == 0xffffffff || n != uintptr(size) || size > uint32(len(buf)) {
		return fail()
	}
	return decodeRawTouchpadPacketAMD64(buf[:size])
}

// RID_DEVICE_INFO is a 32-byte x64 structure: size, type, largest union.
// Only the HID union's usage page/usage is inspected; no device names,
// paths, vendor serials or unrelated keyboard/mouse collections are retained.
type touchpadRIDInfo struct {
	Size, Kind               uint32
	Vendor, Product, Version uint32
	UsagePage, Usage         uint16
	Reserved                 [8]byte
}

type touchpadHIDCaps struct {
	Usage, UsagePage, InputBytes, OutputBytes, FeatureBytes uint16
	Reserved                                                [17]uint16
	LinkNodes, InputButtons, InputValues, InputIndices      uint16
	OutputButtons, OutputValues, OutputIndices              uint16
	FeatureButtons, FeatureValues, FeatureIndices           uint16
}

type precisionTouchpadLayout struct {
	Device      uint64
	ReportBytes uint16
	ValueCaps   uint16
	// Aligned preparsed data, only for the currently verified device. Future
	// input-session cache must discard it on device change or session stop.
	Preparsed []uint64
}

// A verified device must report both digitizer/touchpad collection identity
// and matching HID descriptor caps. Refuse unknown formats; no fallback to
// keyboard/mouse collection capture or guessed contact coordinates.
func readPrecisionTouchpadLayout(device uint64) (precisionTouchpadLayout, error) {
	fail := func() (precisionTouchpadLayout, error) {
		return precisionTouchpadLayout{}, errors.New("unsupported precision touchpad descriptor")
	}
	if device == 0 || touchpadGetRawInputDeviceInfo.Find() != nil || touchpadGetHIDCaps.Find() != nil {
		return fail()
	}
	const deviceInfo = 0x2000000b
	const preparsedData = 0x20000005
	var info touchpadRIDInfo
	info.Size = uint32(unsafe.Sizeof(info))
	size := info.Size
	n, _, _ := touchpadGetRawInputDeviceInfo.Call(uintptr(device), deviceInfo, uintptr(unsafe.Pointer(&info)), uintptr(unsafe.Pointer(&size)))
	if n == 0xffffffff || n != uintptr(info.Size) || size != info.Size || info.Kind != 2 || info.UsagePage != 0x0d || info.Usage != 0x05 {
		return fail()
	}
	var bytes uint32
	n, _, _ = touchpadGetRawInputDeviceInfo.Call(uintptr(device), preparsedData, 0, uintptr(unsafe.Pointer(&bytes)))
	if n == 0xffffffff || bytes == 0 || bytes > rawTouchpadMaxPacket {
		return fail()
	}
	aligned := make([]uint64, (bytes+7)/8)
	n, _, _ = touchpadGetRawInputDeviceInfo.Call(uintptr(device), preparsedData, uintptr(unsafe.Pointer(&aligned[0])), uintptr(unsafe.Pointer(&bytes)))
	if n == 0xffffffff || n == 0 || n != uintptr(bytes) || uint64(bytes) > uint64(len(aligned))*8 {
		return fail()
	}
	var caps touchpadHIDCaps
	status, _, _ := touchpadGetHIDCaps.Call(uintptr(unsafe.Pointer(&aligned[0])), uintptr(unsafe.Pointer(&caps)))
	runtime.KeepAlive(aligned)
	if uint32(status) != 0x00110000 || caps.UsagePage != 0x0d || caps.Usage != 0x05 || caps.InputBytes == 0 || caps.InputBytes > rawTouchpadMaxReport || caps.InputValues == 0 || caps.InputValues > 256 || caps.LinkNodes > 256 {
		return fail()
	}
	return precisionTouchpadLayout{Device: device, ReportBytes: caps.InputBytes, ValueCaps: caps.InputValues, Preparsed: aligned}, nil
}
