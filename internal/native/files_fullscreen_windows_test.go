//go:build windows && amd64

package native

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
	"unsafe"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
)

// Exercise real geometry on hosted Windows only, using a disposable HWND
// owned by this test thread. Does not change taskbar/work area/topology.
func TestFilesFullscreenNativeRoundTrip(t *testing.T) {
	if os.Getenv("GITHUB_ACTIONS") != "true" {
		t.Skip("hosted Windows fullscreen fixture only")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	cls, _ := windows.UTF16PtrFromString("STATIC")
	title, _ := windows.UTF16PtrFromString("WinGo disposable Files fullscreen fixture")
	desktop, _, _ := pIconicDesktop.Call()
	info, e := monitorArea(desktop)
	if e != nil {
		t.Fatal(e)
	}
	w := info.Work
	hwnd, _, e := pCreate.Call(0, uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(title)), uintptr(filesFrame), uintptr(int64(w.L+20)), uintptr(int64(w.T+20)), uintptr(min(800, w.R-w.L-40)), uintptr(min(550, w.B-w.T-40)), 0, 0, 0, 0)
	if hwnd == 0 {
		t.Fatal(e)
	}
	defer pDestroyWindow.Call(hwnd)
	pShow.Call(hwnd, 4)
	s := model.New(t.TempDir())
	s.NativeMode = true
	s.Surface = model.SurfaceWindow
	s.Window = "Files"
	h := &host{state: s, hwnd: hwnd, configPath: filepath.Join(t.TempDir(), "settings.json")}
	h.windowMemoryPath = filepath.Join(t.TempDir(), "files.json")
	h.observeOwnWindowGeometry(false)
	normal, ok := filesWindowRect(hwnd)
	if !ok {
		t.Fatal("fixture rect")
	}
	before := h.windowMemory
	if e = h.enterFilesFullscreen(); e != nil {
		t.Fatal("normal enter", e)
	}
	if !s.FilesFullscreen || !filesFullscreenGeometry(hwnd, info.Monitor) {
		t.Fatal("not fullscreen")
	}
	h.observeOwnWindowGeometry(false)
	if h.windowMemory != before {
		t.Fatal("fullscreen persisted as normal geometry")
	}
	for i := 0; i < 10 && !fullscreenTopBarWindow(hwnd, info); i++ {
		time.Sleep(25 * time.Millisecond)
	}
	if !fullscreenTopBarWindow(hwnd, info) {
		t.Fatal("top bar detector did not recognize fullscreen")
	}
	if e = h.exitFilesFullscreen(false); e != nil {
		t.Fatal("normal exit", e)
	}
	got, ok := filesWindowRect(hwnd)
	if !ok || got != normal || s.FilesFullscreen || filesWindowStyle(hwnd)&filesFrameMask != filesFrame {
		t.Fatal("normal restoration", got, normal)
	}
	pShow.Call(hwnd, 3)
	if z, _, _ := pIsZoomed.Call(hwnd); z == 0 {
		t.Fatal("fixture did not maximize")
	}
	if e = h.enterFilesFullscreen(); e != nil {
		t.Fatal("maximized enter", e)
	}
	if !filesFullscreenGeometry(hwnd, info.Monitor) {
		t.Fatal("maximized to fullscreen")
	}
	if e = h.exitFilesFullscreen(false); e != nil {
		t.Fatal("maximized exit", e)
	}
	if z, _, _ := pIsZoomed.Call(hwnd); z == 0 || s.FilesFullscreen {
		t.Fatal("maximized restoration")
	}
	if e = h.enterFilesFullscreen(); e != nil {
		t.Fatal("display fallback enter", e)
	}
	if e = h.exitFilesFullscreen(true); e != nil {
		t.Fatal("display fallback exit", e)
	}
	got, ok = filesWindowRect(hwnd)
	if !ok || got.L < w.L || got.T < w.T || got.R > w.R || got.B > w.B || s.FilesFullscreen {
		t.Fatal("outside bounded work area", got, w)
	}
}
