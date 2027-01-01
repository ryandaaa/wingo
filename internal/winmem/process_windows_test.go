//go:build windows && amd64

package winmem

import (
	"golang.org/x/sys/windows"
	"testing"
	"unsafe"
)

func TestMemoryCountersABIAndFallback(t *testing.T) {
	if unsafe.Sizeof(countersEX{}) != 80 || unsafe.Sizeof(countersEX2{}) != 96 || unsafe.Offsetof(countersEX2{}.PrivateWorkingSet) != 80 {
		t.Fatal("unexpected x64 PROCESS_MEMORY_COUNTERS ABI")
	}
	ex2 := func(ptr unsafe.Pointer, size uintptr) bool {
		if size != 96 {
			return false
		}
		c := (*countersEX2)(ptr)
		c.WorkingSet = 100
		c.PrivateUsage = 150
		c.PrivateWorkingSet = 60
		return true
	}
	if s := readWith(ex2); !s.CommitAndWorkingSetKnown || !s.PrivateWorkingSetKnown || s.WorkingSet != 100 || s.PrivateCommit != 150 || s.PrivateWorkingSet != 60 {
		t.Fatal(s)
	}
	for _, tc := range []struct {
		name    string
		size    uint32
		private uintptr
	}{{"unsupported-field", 96, ^uintptr(0)}, {"old-structure", 80, 0}, {"invalid-subset", 96, 101}} {
		t.Run(tc.name, func(t *testing.T) {
			s := readWith(func(ptr unsafe.Pointer, size uintptr) bool {
				if size != 96 {
					return false
				}
				c := (*countersEX2)(ptr)
				c.Size = tc.size
				c.WorkingSet = 100
				c.PrivateUsage = 150
				c.PrivateWorkingSet = tc.private
				return true
			})
			if !s.CommitAndWorkingSetKnown || s.PrivateWorkingSetKnown {
				t.Fatal("unknown private working set misrepresented", s)
			}
		})
	}
	s := readWith(func(ptr unsafe.Pointer, size uintptr) bool {
		if size != 80 {
			return false
		}
		c := (*countersEX)(ptr)
		c.WorkingSet = 100
		c.PrivateUsage = 150
		return true
	})
	if !s.CommitAndWorkingSetKnown || s.PrivateWorkingSetKnown || s.WorkingSet != 100 {
		t.Fatal("fallback", s)
	}
	if s := readWith(func(unsafe.Pointer, uintptr) bool { return false }); s.CommitAndWorkingSetKnown || s.PrivateWorkingSetKnown {
		t.Fatal("denial represented as known", s)
	}
	// A real zero private resident value is valid when the extended field
	// was actually supplied by the API.
	s = readWith(func(ptr unsafe.Pointer, size uintptr) bool {
		if size != 96 {
			return false
		}
		c := (*countersEX2)(ptr)
		c.WorkingSet = 50
		c.PrivateUsage = 100
		c.PrivateWorkingSet = 0
		return true
	})
	if !s.PrivateWorkingSetKnown || s.PrivateWorkingSet != 0 {
		t.Fatal("real zero discarded", s)
	}
}
func TestReadOwnProcessMemoryNative(t *testing.T) {
	h, e := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, windows.GetCurrentProcessId())
	if e != nil {
		t.Fatal(e)
	}
	defer windows.CloseHandle(h)
	s := ReadProcess(h)
	if !s.CommitAndWorkingSetKnown || s.WorkingSet == 0 || s.PrivateCommit == 0 {
		t.Fatalf("own process memory counters unavailable: %+v", s)
	}
	if s.PrivateWorkingSetKnown && s.PrivateWorkingSet > s.WorkingSet {
		t.Fatal("private resident cannot exceed full resident", s)
	}
	t.Logf("documented private working set available: %v", s.PrivateWorkingSetKnown)
}
