//go:build windows

package winmem

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

var getMemoryInfo = windows.NewLazySystemDLL("kernel32.dll").NewProc("K32GetProcessMemoryInfo")

// Documented PROCESS_MEMORY_COUNTERS_EX and EX2. EX2 extends EX with
// PrivateWorkingSetSize and SharedCommitUsage (not the same as PrivateUsage).
type countersEX struct {
	Size, Faults                                                                                                                   uint32
	PeakWorkingSet, WorkingSet, QuotaPeakPaged, QuotaPaged, QuotaPeakNonPaged, QuotaNonPaged, Pagefile, PeakPagefile, PrivateUsage uintptr
}
type countersEX2 struct {
	countersEX
	PrivateWorkingSet uintptr
	SharedCommit      uint64
}
type memoryQuery func(ptr unsafe.Pointer, size uintptr) bool

func readWith(query memoryQuery) Sample {
	unknown := ^uintptr(0)
	ex2 := countersEX2{countersEX: countersEX{Size: uint32(unsafe.Sizeof(countersEX2{})), WorkingSet: unknown, PrivateUsage: unknown}, PrivateWorkingSet: unknown}
	if query(unsafe.Pointer(&ex2), unsafe.Sizeof(ex2)) &&
		ex2.Size >= uint32(unsafe.Sizeof(countersEX{})) && ex2.WorkingSet != unknown && ex2.PrivateUsage != unknown {
		s := Sample{WorkingSet: uint64(ex2.WorkingSet), PrivateCommit: uint64(ex2.PrivateUsage), CommitAndWorkingSetKnown: true}
		// An older implementation might return the ordinary counters.
		// Never interpret an untouched field as zero private resident RAM.
		if ex2.Size >= uint32(unsafe.Offsetof(ex2.PrivateWorkingSet)+unsafe.Sizeof(ex2.PrivateWorkingSet)) &&
			ex2.PrivateWorkingSet != unknown && ex2.PrivateWorkingSet <= ex2.WorkingSet {
			s.PrivateWorkingSet = uint64(ex2.PrivateWorkingSet)
			s.PrivateWorkingSetKnown = true
		}
		return s
	}
	// Supported old-Windows fallback retains commit/total working-set metrics,
	// but private working set remains unknown instead of substituting shared RAM.
	ex := countersEX{Size: uint32(unsafe.Sizeof(countersEX{})), WorkingSet: unknown, PrivateUsage: unknown}
	if query(unsafe.Pointer(&ex), unsafe.Sizeof(ex)) && ex.Size >= uint32(unsafe.Sizeof(ex)) && ex.WorkingSet != unknown && ex.PrivateUsage != unknown {
		return Sample{WorkingSet: uint64(ex.WorkingSet), PrivateCommit: uint64(ex.PrivateUsage), CommitAndWorkingSetKnown: true}
	}
	return Sample{}
}

// ReadProcess asks for metadata on an already opened process handle. It
// does not read process contents or require PROCESS_VM_READ on supported
// Windows 10/11. Access denial is returned as unknown, not zero.
func ReadProcess(h windows.Handle) Sample {
	if h == 0 || getMemoryInfo.Find() != nil {
		return Sample{}
	}
	return readWith(func(ptr unsafe.Pointer, size uintptr) bool {
		r, _, _ := getMemoryInfo.Call(uintptr(h), uintptr(ptr), size)
		return r != 0
	})
}
