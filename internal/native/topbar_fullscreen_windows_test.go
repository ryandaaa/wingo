//go:build windows && amd64

package native

import (
	"os"
	"runtime"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Use an expendable unactivated popup, never a real application. This
// visibility test runs on the hosted Windows desktop only.
func TestFullscreenTopBarNativePopup(t *testing.T) {
	if os.Getenv("GITHUB_ACTIONS") != "true" {
		t.Skip("hosted Windows popup fixture only")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	desktop, _, _ := pIconicDesktop.Call()
	info, err := monitorArea(desktop)
	if err != nil {
		t.Fatal(err)
	}
	m := info.Monitor
	cls, _ := windows.UTF16PtrFromString("STATIC")
	hwnd, _, e := pCreate.Call(0, uintptr(unsafe.Pointer(cls)), 0, 0x80000000, uintptr(int64(m.L)), uintptr(int64(m.T)), uintptr(m.R-m.L), uintptr(m.B-m.T), 0, 0, 0, 0)
	if hwnd == 0 {
		t.Fatal(e)
	}
	defer pDestroyWindow.Call(hwnd)
	pShow.Call(hwnd, 4) // SW_SHOWNOACTIVATE
	for i := 0; i < 10 && !fullscreenTopBarWindow(hwnd, info); i++ {
		time.Sleep(25 * time.Millisecond)
	}
	if !fullscreenTopBarWindow(hwnd, info) {
		t.Fatalf("fullscreen popup not recognized: monitor %+v", m)
	}
	if n, _, _ := pSetWindowPos.Call(hwnd, 0, uintptr(int64(m.L)), uintptr(int64(m.T+32)), uintptr(m.R-m.L), uintptr(m.B-m.T-32), 0x14); n == 0 {
		t.Fatal("fixture resize")
	}
	// Use the same native detector for the ordinary work-area window.
	for i := 0; i < 10; i++ {
		if !fullscreenTopBarWindow(hwnd, info) {
			return
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatal("work-area popup hid the bar")
}
