//go:build windows

package native

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"unsafe"

	"github.com/ryandaaa/wingo/internal/model"
)

func TestDiskAllocationABI(t *testing.T) {
	if unsafe.Sizeof(diskFileStandard{}) != 24 || unsafe.Sizeof(diskCompression{}) != 16 || unsafe.Sizeof(diskFileID{}) != 24 {
		t.Fatal("incorrect Windows SDK structure size")
	}
}
func TestDiskAllocationLocalWindows(t *testing.T) {
	root := t.TempDir()
	p := filepath.Join(root, "first.bin")
	if e := os.WriteFile(p, make([]byte, 8193), 0600); e != nil {
		t.Fatal(e)
	}
	if e := os.Link(p, filepath.Join(root, "second.bin")); e != nil {
		t.Skipf("hardlinks unavailable: %v", e)
	}
	r := model.DiskUsageMeasured(context.Background(), root, 100, measureDiskAllocation, nil)
	if r.Err != "" || r.UnknownAllocation != 0 || r.SharedLinks != 1 || r.LogicalBytes != 16386 || r.Bytes < 8193 || r.Files != 2 {
		t.Fatal(r)
	}
}
