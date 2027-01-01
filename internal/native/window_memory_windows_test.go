//go:build windows && amd64

package native

import (
	"path/filepath"
	"runtime"
	"testing"
	"unsafe"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
)

// This test creates only its own invisible ordinary HWND and disposable
// settings directory; it does not use a stock shell or any user's windows.
func TestOwnWindowMemoryNativeRestore(t *testing.T) {
	elevated := windows.GetCurrentProcessToken().IsElevated()
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	class, _ := windows.UTF16PtrFromString("STATIC")
	title, _ := windows.UTF16PtrFromString("WinGo disposable geometry test")
	hwnd, _, e := pCreate.Call(0, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(title)), 0x00CF0000, 100, 100, 800, 600, 0, 0, 0, 0)
	if hwnd == 0 {
		t.Fatalf("create hidden window: %v", e)
	}
	defer pDestroyWindow.Call(hwnd)
	s := model.New(t.TempDir())
	s.NativeMode = true
	s.Surface = model.SurfaceWindow
	s.Window = "Files"
	dir := t.TempDir()
	h := &host{state: s, hwnd: hwnd, configPath: filepath.Join(dir, "settings.json")}
	monitor := windowMonitorDevice(hwnd)
	info, err := monitorArea(hwnd)
	if err != nil || monitor == "" {
		t.Fatalf("monitor: %v", err)
	}
	work := asBounds(info.Work)
	dpi := ownWindowMemoryDPI(hwnd)
	path := filepath.Join(dir, "windows", "files.json")
	initial := model.WindowMemory{Version: 1, Monitor: monitor, X: 32, Y: 28, W: 810, H: 610, DPI: dpi}
	if err = model.SaveWindowMemory(path, initial); err != nil {
		t.Fatal(err)
	}
	expected, ok := model.FitWindowMemory(initial, work, monitor, dpi, 690*dpi/96, 440*dpi/96)
	if !ok {
		t.Fatal("invalid runner work area")
	}
	restore := func(saved model.WindowMemory) uintptr {
		if elevated {
			h.windowMemoryPath = path
			return h.restoreOwnWindowGeometryRecord(saved)
		}
		return h.restoreOwnWindowGeometry()
	}
	if cmd := restore(initial); cmd != 5 {
		t.Fatalf("normal show mode %d", cmd)
	}
	var r rect
	if ok, _, _ := pWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&r))); ok == 0 || asBounds(r) != expected {
		t.Fatalf("native geometry got %+v, want %+v", asBounds(r), expected)
	}
	if visible, _, _ := pVisible.Call(hwnd); visible != 0 {
		t.Fatal("restore showed the hidden window")
	}
	if !elevated {
		h.saveOwnWindowGeometry()
	} else {
		if !h.windowMemory.Valid() {
			t.Fatal("native normal placement not captured")
		}
		if err = model.SaveWindowMemory(path, h.windowMemory); err != nil {
			t.Fatal(err)
		}
	}
	got, err := model.LoadWindowMemory(path)
	if err != nil || got.Maximized || got.Monitor != monitor || !got.Valid() {
		t.Fatal(got, err)
	}
	got.Maximized = true
	if err = model.SaveWindowMemory(path, got); err != nil {
		t.Fatal(err)
	}
	if cmd := restore(got); cmd != 3 {
		t.Fatalf("maximized show mode %d", cmd)
	}
	// The restore did not actually show/maximize the hidden HWND; the
	// caller will perform a single ShowWindow with the returned mode.
	if visible, _, _ := pVisible.Call(hwnd); visible != 0 {
		t.Fatal("maximized restore showed the hidden window")
	}
	s.Window = "Capture"
	h.windowMemoryPath = ""
	if cmd := h.restoreOwnWindowGeometry(); cmd != 5 || h.windowMemoryPath != "" {
		t.Fatal("capture popup entered window memory")
	}
}
