//go:build windows && amd64

package native

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"unsafe"

	"github.com/ryandaaa/wingo/internal/model"
)

// Windows-only: construct a native IDataObject for two generated local files
// and verify its actual CF_HDROP contents. Never call SHDoDragDrop in this
// automated test, never access user files or move/delete source content.
func TestNativeFileDragDataCFHDROP(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hr, _, _ := pOleInitDrop.Call(0)
	if failed(hr) {
		t.Fatalf("OLE init: 0x%x", uint32(hr))
	}
	defer pOleUninitDrop.Call()
	parent := t.TempDir()
	paths := []string{filepath.Join(parent, "alpha.txt"), filepath.Join(parent, "βeta.txt")}
	var entries []model.Entry
	for _, p := range paths {
		if e := os.WriteFile(p, []byte("drag fixture"), 0600); e != nil {
			t.Fatal(e)
		}
		info, e := os.Stat(p)
		if e != nil {
			t.Fatal(e)
		}
		entries = append(entries, model.Entry{Path: p, InfoKnown: true, Size: info.Size(), Modified: info.ModTime()})
	}
	data, cleanup, e := createFileDragData(parent, entries)
	if e != nil {
		t.Fatal(e)
	}
	defer cleanup()
	f := dropFormatHDROP()
	var medium dropMedium
	if hr := com(data, 3, uintptr(unsafe.Pointer(&f)), uintptr(unsafe.Pointer(&medium))); failed(hr) {
		t.Fatalf("GetData: 0x%x", uint32(hr))
	}
	defer pReleaseDropMedium.Call(uintptr(unsafe.Pointer(&medium)))
	if medium.Tymed != 1 || medium.Handle == 0 {
		t.Fatal("invalid native data medium")
	}
	got, e := readDrop(medium.Handle)
	if e != nil || len(got) != len(paths) {
		t.Fatal(got, e)
	}
	for _, want := range paths {
		found := false
		for _, p := range got {
			if strings.EqualFold(filepath.Clean(p), filepath.Clean(want)) {
				found = true
			}
		}
		if !found {
			t.Fatal("missing dragged file", want, got)
		}
		content, e := os.ReadFile(want)
		if e != nil || string(content) != "drag fixture" {
			t.Fatal("source file changed", want, e)
		}
	}
}
