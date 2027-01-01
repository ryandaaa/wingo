//go:build windows && amd64

package native

import (
	"github.com/ryandaaa/wingo/internal/model"
	"testing"
	"unsafe"
)

func TestReadOnlyRemovableInventoryNative(t *testing.T) {
	if unsafe.Sizeof(storageInterfaceData{}) != 32 || unsafe.Sizeof(storageDevInfoData{}) != 32 {
		t.Fatal("unexpected SetupAPI x64 ABI")
	}
	inv, e := readRemovableInventory()
	candidates, valid := model.PlanEjectCandidates(inv)
	if e != nil || !valid {
		if len(candidates) != 0 {
			t.Fatal("incomplete inventory offered removal")
		}
		t.Log("no complete removable mapping available on CI runner; removal remains disabled")
		return
	}
	for _, c := range candidates {
		for _, root := range c.Drives {
			if root == inv.SystemDrive {
				t.Fatal("Windows system volume offered as removable")
			}
		}
	}
	t.Logf("read-only mapping: %d disks, %d mounted volumes, %d eligible storage devices", len(inv.Disks), len(inv.Volumes), len(candidates))
}
