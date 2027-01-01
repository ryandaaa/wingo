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

func TestTaskRoleVerifiedProcessAndWindow(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	ph := windows.CurrentProcess()
	own := taskImagePath(ph)
	if own == "" {
		t.Fatal("could not query own executable")
	}
	var create, exit, k, u windows.Filetime
	if e := windows.GetProcessTimes(ph, &create, &exit, &k, &u); e != nil {
		t.Fatal(e)
	}
	p := model.Process{Name: filepath.Base(own), PID: windows.GetCurrentProcessId(), Created: ticks(create)}
	class, _ := windows.UTF16PtrFromString("STATIC")
	fixture := func(name string) uintptr {
		title, _ := windows.UTF16PtrFromString(name)
		hwnd, _, e := pCreate.Call(0, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(title)), 0x00CF0000, 0, 0, 100, 100, 0, 0, 0, 0)
		if hwnd == 0 {
			t.Fatalf("create invisible test window: %v", e)
		}

		return hwnd
	}
	a := fixture("notes.")
	defer pDestroyWindow.Call(a)
	b := fixture("calculator.")
	defer pDestroyWindow.Call(b)
	if got := verifiedTaskRole(ph, p, own, []taskWindowObservation{{a}}); got != "Notes" {
		t.Fatalf("role %q", got)
	}
	if got := verifiedTaskRole(ph, p, own, []taskWindowObservation{{a}, {b}}); got != "" {
		t.Fatalf("ambiguous role %q", got)
	}
	if got := verifiedTaskRole(ph, p, filepath.Join(t.TempDir(), p.Name), []taskWindowObservation{{a}}); got != "" {
		t.Fatalf("wrong executable %q", got)
	}
	p.Created++
	if got := verifiedTaskRole(ph, p, own, []taskWindowObservation{{a}}); got != "" {
		t.Fatalf("recycled identity %q", got)
	}
}
