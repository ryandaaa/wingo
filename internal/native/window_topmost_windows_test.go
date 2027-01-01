//go:build windows && amd64

package native

import (
	"runtime"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
)

func TestExplicitTopmostDisposableWindow(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	class, _ := windows.UTF16PtrFromString("STATIC")
	title, _ := windows.UTF16PtrFromString("WinGo disposable topmost")
	hwnd, _, e := pCreate.Call(0, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(title)), 0x00CF0000, 30, 30, 360, 180, 0, 0, 0, 0)
	if hwnd == 0 {
		t.Fatal(e)
	}
	defer pDestroyWindow.Call(hwnd)
	fg, _, _ := pForeground.Call()
	var before, after rect
	pWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&before)))
	for _, value := range []bool{true, true, false, false} {
		if !setWindowTopmost(hwnd, value) {
			t.Fatal("SetWindowPos refused")
		}
		ex, _, _ := pGetWindowLong.Call(hwnd, ^uintptr(19))
		if (ex&8 != 0) != value {
			t.Fatal("unexpected topmost style")
		}
		pWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&after)))
		now, _, _ := pForeground.Call()
		if before != after || now != fg {
			t.Fatal("unexpected geometry or activation change")
		}
	}
}
