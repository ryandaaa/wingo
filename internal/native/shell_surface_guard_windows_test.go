//go:build windows

package native

import (
	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
	"os"
	"os/exec"
	"testing"
	"time"
)

// No shell window, registry change, process termination, or physical device
// operation. Manual-reset events exercise the exact bounded all-handle wait.
func TestNativeShellSurfaceExitBarrier(t *testing.T) {
	_, a, e := newOverlayEvent()
	if e != nil {
		t.Fatal(e)
	}
	defer windows.CloseHandle(a)
	_, b, e := newOverlayEvent()
	if e != nil {
		t.Fatal(e)
	}
	defer windows.CloseHandle(b)
	handles := []windows.Handle{a, b}
	if !allShellSurfacesAlive(handles) {
		t.Fatal("fresh handles not live")
	}
	if e = waitShellSurfacesGone(handles, 0); e == nil {
		t.Fatal("accepted unclosed surfaces")
	}
	if e = windows.SetEvent(a); e != nil {
		t.Fatal(e)
	}
	if allShellSurfacesAlive(handles) {
		t.Fatal("missing surface not detected")
	}
	if e = waitShellSurfacesGone(handles, 20); e == nil {
		t.Fatal("accepted one lingering surface")
	}
	if e = windows.SetEvent(b); e != nil {
		t.Fatal(e)
	}
	if e = waitShellSurfacesGone(handles, 100); e != nil {
		t.Fatal(e)
	}
	if e = waitShellSurfacesGone([]windows.Handle{a, a}, 0); e == nil {
		t.Fatal("accepted duplicate handles")
	}
}

// The disposable child observes a private event and exits itself. The
// production verifier only opens synchronize and limited-information rights.
func TestShellSurfaceDisposableChild(t *testing.T) {
	name := os.Getenv("WINGO_SURFACE_TEST_CHILD")
	if name == "" {
		return
	}
	if !validOverlayEvent(name) {
		t.Fatal("unexpected fixture signal")
	}
	h, e := openBrutalEvent(name, windows.SYNCHRONIZE)
	if e != nil {
		t.Fatal(e)
	}
	defer windows.CloseHandle(h)
	status, e := windows.WaitForSingleObject(h, 8000)
	if e != nil || status != windows.WAIT_OBJECT_0 {
		t.Fatalf("child fixture timeout: %v %v", status, e)
	}
}
func TestNativeShellSurfaceVerifiesDisposableChild(t *testing.T) {
	if windows.GetCurrentProcessToken().IsElevated() {
		t.Skip("The production surface verifier intentionally rejects elevated sessions")
	}
	exe, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	name, event, e := newOverlayEvent()
	if e != nil {
		t.Fatal(e)
	}
	defer windows.CloseHandle(event)
	cmd := exec.Command(exe, "-test.run=^TestShellSurfaceDisposableChild$")
	cmd.Env = append(os.Environ(), "WINGO_SURFACE_TEST_CHILD="+name)
	if e = cmd.Start(); e != nil {
		t.Fatal(e)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	defer func() {
		_ = windows.SetEvent(event)
		select {
		case e := <-done:
			if e != nil {
				t.Errorf("fixture exit: %v", e)
			}
		case <-time.After(9 * time.Second):
			t.Error("fixture exit timed out")
		}
	}()
	parent := windows.GetCurrentProcessId()
	parentID := processWindowIdentity(parent)
	pid := uint32(cmd.Process.Pid)
	childID := processWindowIdentity(pid)
	ref := model.SurfaceProcessRef{Role: "dock", PID: pid, Started: childID.Started}
	h, e := openShellSurface(ref, parent, parentID.Started)
	if e != nil {
		t.Fatal(e)
	}
	defer windows.CloseHandle(h)
	if !shellSurfaceAlive(h) {
		t.Fatal("fixture was not running")
	}
	wrong := ref
	wrong.Started++
	if h, e := openShellSurface(wrong, parent, parentID.Started); e == nil {
		windows.CloseHandle(h)
		t.Fatal("accepted recycled creation identity")
	}
	if h, e := openShellSurface(ref, parent+1, parentID.Started); e == nil {
		windows.CloseHandle(h)
		t.Fatal("accepted unrelated parent identity")
	}
	if e = windows.SetEvent(event); e != nil {
		t.Fatal(e)
	}
	status, e := windows.WaitForSingleObject(h, 5000)
	if e != nil || status != windows.WAIT_OBJECT_0 {
		t.Fatalf("fixture exit not observed: %v %v", status, e)
	}
	if shellSurfaceAlive(h) {
		t.Fatal("exited process was considered alive")
	}
}

func TestNativeAllDisplaySurfaceBarrier(t *testing.T) {
	var handles []windows.Handle
	defer func() {
		for _, h := range handles {
			windows.CloseHandle(h)
		}
	}()
	for i := 0; i < 4; i++ {
		_, h, e := newOverlayEvent()
		if e != nil {
			t.Fatal(e)
		}
		handles = append(handles, h)
	}
	if !allShellSurfacesAlive(handles) {
		t.Fatal("fresh surface fleet not live")
	}
	for _, h := range handles[:3] {
		if e := windows.SetEvent(h); e != nil {
			t.Fatal(e)
		}
	}
	if waitShellSurfacesGone(handles, 10) == nil {
		t.Fatal("partial multi surface exit accepted")
	}
	if e := windows.SetEvent(handles[3]); e != nil {
		t.Fatal(e)
	}
	if e := waitShellSurfacesGone(handles, 100); e != nil {
		t.Fatal(e)
	}
	if waitShellSurfacesGone([]windows.Handle{handles[0], handles[1], handles[2], handles[2]}, 0) == nil {
		t.Fatal("duplicate multi-surface accepted")
	}
}
