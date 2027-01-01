//go:build windows && amd64

package native

import (
	"testing"
	"unsafe"
)

func TestPrecisionTouchpadWindowsABI(t *testing.T) {
	if unsafe.Sizeof(touchpadRIDInfo{}) != 32 || unsafe.Sizeof(touchpadHIDCaps{}) != 64 || unsafe.Offsetof(touchpadRIDInfo{}.UsagePage) != 20 || unsafe.Offsetof(touchpadHIDCaps{}.InputValues) != 48 {
		t.Fatal("unexpected Raw Input/HID descriptor ABI")
	}
	if unsafe.Sizeof(touchpadRawRegistration{}) != 16 || unsafe.Offsetof(touchpadRawRegistration{}.Target) != 8 {
		t.Fatal("unexpected Raw Input registration ABI")
	}
	if unsafe.Sizeof(touchpadValueCaps{}) != 72 || unsafe.Offsetof(touchpadValueCaps{}.UnitsExp) != 32 || unsafe.Offsetof(touchpadValueCaps{}.UsageUnion) != 56 {
		t.Fatal("unexpected HID value-cap ABI")
	}
	if _, err := readTouchpadRawPacket(0); err == nil {
		t.Fatal("null raw input accepted")
	}
	if _, err := readPrecisionTouchpadLayout(0); err == nil {
		t.Fatal("unknown device accepted")
	}
}
