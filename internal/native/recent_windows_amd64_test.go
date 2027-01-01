//go:build windows && amd64

package native

import (
	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"unsafe"
)

func TestNativeRecentReadsRawLinkFixtureInMemory(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hr, _, _ := pCoInitialize.Call(0, 2)
	if failed(hr) {
		t.Fatal("COM init failed", hr)
	}
	defer pCoUninitialize.Call()
	dir := t.TempDir()
	target := filepath.Join(dir, "recent fixture.txt")
	if err := os.WriteFile(target, []byte("synthetic"), 0600); err != nil {
		t.Fatal(err)
	}
	linkPath := filepath.Join(dir, "fixture.lnk")
	var link uintptr
	hr, _, _ = pCoCreate.Call(uintptr(unsafe.Pointer(&clsidShellLink)), 0, 1, uintptr(unsafe.Pointer(&iidShellLinkW)), uintptr(unsafe.Pointer(&link)))
	if failed(hr) || link == 0 {
		t.Fatal("ShellLink creation failed", hr)
	}
	defer com(link, 2)
	p, _ := windows.UTF16PtrFromString(target)
	if failed(com(link, 20, uintptr(unsafe.Pointer(p)))) {
		t.Fatal("SetPath failed")
	}
	var persist uintptr
	if failed(com(link, 0, uintptr(unsafe.Pointer(&iidPersistFile)), uintptr(unsafe.Pointer(&persist)))) || persist == 0 {
		t.Fatal("query persist")
	}
	defer com(persist, 2)
	l, _ := windows.UTF16PtrFromString(linkPath)
	if failed(com(persist, 6, uintptr(unsafe.Pointer(l)), 1)) {
		t.Fatal("save fixture")
	}
	runtime.KeepAlive(p)
	runtime.KeepAlive(l)
	data, err := os.ReadFile(linkPath)
	if err != nil {
		t.Fatal(err)
	}
	// No Resolve call: parsing is from a memory stream and an ordinary
	// synthetic target; no real Windows recent folder is inspected.
	if got := rawRecentLinkTarget(data); !model.SamePathSpelling(got, target) {
		t.Fatalf("raw target = %q", got)
	}
	if got := rawRecentLinkTarget([]byte("bogus")); got != "" {
		t.Fatal("invalid link accepted")
	}
}
