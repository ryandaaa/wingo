//go:build windows && amd64

package native

import (
	"crypto/sha1"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Metadata-only test. Never access Windows notifications or request consent.
func TestNotificationDelegateIdentity(t *testing.T) {
	ns := []byte{0x11, 0xf4, 0x7a, 0xd5, 0x7b, 0x73, 0x42, 0xc0, 0xab, 0xae, 0x87, 0x8b, 0x1e, 0x16, 0xad, 0xee}
	sig := "pinterface({9de1c535-6ae1-11e0-84e1-18a905bcc53f};rc(Windows.UI.Notifications.Management.UserNotificationListener;{62553e41-8a06-4cef-8215-6033a5be4b03});rc(Windows.UI.Notifications.UserNotificationChangedEventArgs;{b6bd6839-79cf-4b25-82c0-0ce1eef81f8c}))"
	h := sha1.Sum(append(ns, []byte(sig)...))
	h[6] = (h[6] & 0x0f) | 0x50
	h[8] = (h[8] & 0x3f) | 0x80
	want := []byte{0x13, 0x1c, 0xeb, 0xd4, 0x37, 0xf8, 0x56, 0x75, 0xbe, 0x90, 0x74, 0x3b, 0xed, 0x0c, 0x56, 0x0c}
	for i, v := range want {
		if h[i] != v {
			t.Fatal("delegate generic IID mismatch")
		}
	}
	addr, _, _ := pCallbackAlloc.Call(unsafe.Sizeof(noticeDelegate{}))
	if addr == 0 {
		t.Fatal("native allocation")
	}
	d := (*noticeDelegate)(unsafe.Pointer(addr))
	*d = noticeDelegate{Vtable: uintptr(unsafe.Pointer(&noticeDelegateVtable[0])), Refs: 1}
	defer noticeDelegateRelease(addr)
	for _, iid := range []windows.GUID{iidCallbackUnknown, iidCallbackAgile, iidNotificationChanged} {
		var out uintptr
		if hr := com(addr, 0, uintptr(unsafe.Pointer(&iid)), uintptr(unsafe.Pointer(&out))); failed(hr) || out != addr {
			t.Fatal("delegate QI failed")
		}
		if n := com(out, 2); n != 1 {
			t.Fatal("unexpected delegate references", n)
		}
	}
	unknown := windows.GUID{Data1: 1}
	var out uintptr = 123
	if hr := com(addr, 0, uintptr(unsafe.Pointer(&unknown)), uintptr(unsafe.Pointer(&out))); !failed(hr) || out != 0 {
		t.Fatal("unexpected delegate interface")
	}
}
