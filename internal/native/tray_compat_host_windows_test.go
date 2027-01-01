//go:build windows

package native

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"runtime"
	"syscall"
	"testing"
	"unsafe"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
)

// Isolated window class only; never claims Shell_TrayWnd or sends a
// callback to a real application. Exercise exactly the production WndProc's
// bounded WM_COPYDATA parsing and UI snapshot/dispatch planning.
func TestLegacyTrayNativeCopyDataFixture(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	cls, _ := windows.UTF16PtrFromString(fmt.Sprintf("WinGoLegacyTrayFixture-%d", windows.GetCurrentProcessId()))
	instance, _, _ := pModule.Call(0)
	wc := wndClass{Size: uint32(unsafe.Sizeof(wndClass{})), Proc: syscall.NewCallback(legacyTrayHostWndProc), Instance: instance, Class: cls}
	if atom, _, e := pRegister.Call(uintptr(unsafe.Pointer(&wc))); atom == 0 {
		t.Fatal(e)
	}
	target := legacyFixtureOwner(9, 40, 2)
	host := &legacyTrayHost{adapter: legacyTrayAdapter{
		probe:    func(w uint32) (model.VerifiedTrayOwner, string, bool) { return target, "Fixture.exe", w == 9 },
		copyIcon: func(uint32) image.Image { return legacyFixtureBitmap() },
	}, clicks: make(chan legacyTrayClickRequest, 1)}
	runningLegacyTrayHost = host
	defer func() { runningLegacyTrayHost = nil }()
	hwnd, _, e := pCreate.Call(0, uintptr(unsafe.Pointer(cls)), 0, 0x80000000, 0, 0, 0, 0, 0, 0, instance, 0)
	if hwnd == 0 {
		t.Fatal(e)
	}
	defer func() { runningLegacyTrayHost = nil; pDestroyWindow.Call(hwnd) }()
	host.hwnd = hwnd
	send := user32.NewProc("SendMessageW")
	wire := adapterWire(model.TrayAdd, 9, 2, model.TrayFlagMessage|model.TrayFlagIcon)
	adapterPut(wire, 24, 0x8000)
	adapterPut(wire, 28, 77)
	copyData := legacyCopyData{Kind: 1, Size: uint32(len(wire)), Data: uintptr(unsafe.Pointer(&wire[0]))}
	ret, _, _ := send.Call(hwnd, 0x004a, 9, uintptr(unsafe.Pointer(&copyData)))
	runtime.KeepAlive(wire)
	if ret != 1 || len(host.adapter.snapshot()) != 1 {
		t.Fatal("native compatible registration failed", ret)
	}
	// Incorrect callback HWND consistency rejected without a second row.
	ret, _, _ = send.Call(hwnd, 0x004a, 10, uintptr(unsafe.Pointer(&copyData)))
	if ret != 0 || len(host.adapter.snapshot()) != 1 {
		t.Fatal("inconsistent native claim accepted")
	}
	copyData.Size = 1
	ret, _, _ = send.Call(hwnd, 0x004a, 9, uintptr(unsafe.Pointer(&copyData)))
	if ret != 0 {
		t.Fatal("short copydata accepted")
	}
	runtime.KeepAlive(wire)
}
func TestLegacyTraySnapshotValidatesBoundedBitmapAndHost(t *testing.T) {
	var buf bytes.Buffer
	if e := png.Encode(&buf, legacyFixtureBitmap()); e != nil {
		t.Fatal(e)
	}
	expected := &stockTrayHostIdentity{PID: 4, Identity: windowProcessIdentity{Started: 8}}
	s := legacyTraySnapshot{HostPID: 4, HostStarted: 8, Sequence: 1, Rows: []legacyTrayWireItem{{Key: 1, Name: "Fixture", PNG: buf.Bytes(), Interactive: true}}}
	raw, _ := json.Marshal(s)
	items, seq, e := decodeLegacyTrayView(raw, expected, 0)
	if e != nil || seq != 1 || len(items) != 1 || !items[0].Interactive {
		t.Fatal(items, seq, e)
	}
	s.HostStarted++
	raw, _ = json.Marshal(s)
	if _, _, e = decodeLegacyTrayView(raw, expected, 0); e == nil {
		t.Fatal("stale host accepted")
	}
	s.HostStarted = 8
	s.Rows = append(s.Rows, s.Rows[0])
	raw, _ = json.Marshal(s)
	if _, _, e = decodeLegacyTrayView(raw, expected, 0); e == nil {
		t.Fatal("duplicate row accepted")
	}
}

func TestLegacyTrayPipeKernelIdentityFixture(t *testing.T) {
	// Test kernel-reported local client/server PIDs on an isolated pipe;
	// no WinGo shell/registry/window changes.
	name, event, e := newOverlayEvent()
	if e != nil {
		t.Fatal(e)
	}
	defer windows.CloseHandle(event)
	p, _ := windows.UTF16PtrFromString(`\\.\pipe\WinGoTrayFixture-` + name[len(overlayEventPrefix):])
	pipe, e := windows.CreateNamedPipe(p, windows.PIPE_ACCESS_DUPLEX|windows.FILE_FLAG_FIRST_PIPE_INSTANCE, windows.PIPE_TYPE_MESSAGE|windows.PIPE_READMODE_MESSAGE|windows.PIPE_NOWAIT|windows.PIPE_REJECT_REMOTE_CLIENTS, 1, 1024, 1024, 100, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer windows.CloseHandle(pipe)
	// Connect by opening the listening pipe before the server Connect call.
	if e = windows.ConnectNamedPipe(pipe, nil); e != nil && e != windows.ERROR_PIPE_LISTENING {
		t.Fatal(e)
	}
	client, e := windows.CreateFile(p, windows.GENERIC_READ|windows.GENERIC_WRITE, 0, nil, windows.OPEN_EXISTING, 0, 0)
	if e != nil {
		t.Fatal(e)
	}
	defer windows.CloseHandle(client)
	if e = windows.ConnectNamedPipe(pipe, nil); e != nil && e != windows.ERROR_PIPE_CONNECTED {
		t.Fatal(e)
	}
	var a, b uint32
	if e = windows.GetNamedPipeClientProcessId(pipe, &a); e != nil {
		t.Fatal(e)
	}
	if e = windows.GetNamedPipeServerProcessId(client, &b); e != nil {
		t.Fatal(e)
	}
	if a != windows.GetCurrentProcessId() || b != windows.GetCurrentProcessId() {
		t.Fatal(a, b)
	}
	msg := []byte("snapshot")
	var n uint32
	if e = windows.WriteFile(client, msg, &n, nil); e != nil || n != uint32(len(msg)) {
		t.Fatal(n, e)
	}
	var buf [128]byte
	if e = windows.ReadFile(pipe, buf[:], &n, nil); e != nil || !bytes.Equal(buf[:n], msg) {
		t.Fatal(n, e)
	}
	reply := []byte("actual rows")
	if e = windows.WriteFile(pipe, reply, &n, nil); e != nil || n != uint32(len(reply)) {
		t.Fatal(n, e)
	}
	if e = windows.ReadFile(client, buf[:], &n, nil); e != nil || !bytes.Equal(buf[:n], reply) {
		t.Fatal(n, e)
	}
}
