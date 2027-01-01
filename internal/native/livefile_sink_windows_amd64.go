//go:build windows && amd64

package native

import (
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// IFileOperationProgressSink, SDK generated ABI. COM stores only native
// allocation + integer job identity, never a Go pointer. All callback data
// observed in the Go tracker is session-local and synchronized.
var iidFileProgressSink = windows.GUID{Data1: 0x04b0f1a7, Data2: 0x9490, Data3: 0x44bc, Data4: [8]byte{0x96, 0xe1, 0x42, 0x96, 0xa3, 0x12, 0x52, 0xe2}}
var fileProgressSinks sync.Map

type fileProgressSink struct {
	Vtable uintptr
	Refs   int32
	_      uint32
	JobID  uint64
}

func sinkQuery(this, iid, out uintptr) uintptr {
	if out == 0 {
		return 0x80004003
	}
	dst := (*uintptr)(unsafe.Pointer(out))
	*dst = 0
	if iid == 0 {
		return 0x80004003
	}
	v := *(*windows.GUID)(unsafe.Pointer(iid))
	if v != iidFileProgressSink && v != iidCallbackUnknown && v != iidCallbackAgile {
		return 0x80004002
	}
	sinkAddRef(this)
	*dst = this
	return 0
}
func sinkAddRef(this uintptr) uintptr {
	s := (*fileProgressSink)(unsafe.Pointer(this))
	return uintptr(atomic.AddInt32(&s.Refs, 1))
}
func sinkRelease(this uintptr) uintptr {
	s := (*fileProgressSink)(unsafe.Pointer(this))
	n := atomic.AddInt32(&s.Refs, -1)
	if n == 0 {
		fileProgressSinks.Delete(s.JobID)
		pCallbackFree.Call(this)
	}
	return uintptr(n)
}
func lookupFileProgress(this uintptr) *liveFileProgress {
	s := (*fileProgressSink)(unsafe.Pointer(this))
	if v, ok := fileProgressSinks.Load(s.JobID); ok {
		j := v.(*liveFileProgress)
		if !j.Closed.Load() {
			return j
		}
	}
	return nil
}
func sinkCancel(this uintptr) uintptr {
	if j := lookupFileProgress(this); j != nil && j.Tracker.CancelRequested() {
		return 0x80004004
	} // E_ABORT
	return 0
}
func sinkStart(this uintptr) uintptr { return sinkCancel(this) }
func sinkFinish(this, hr uintptr) uintptr {
	if j := lookupFileProgress(this); j != nil {
		j.Tracker.FinishCallback(uint32(hr))
		j.notify(true)
	}
	return 0
}
func sinkPreRename(this, flags, source, name uintptr) uintptr     { return sinkCancel(this) }
func sinkPreMove(this, flags, source, dest, name uintptr) uintptr { return sinkCancel(this) }
func sinkPreCopy(this, flags, source, dest, name uintptr) uintptr { return sinkCancel(this) }
func sinkPreDelete(this, flags, source uintptr) uintptr {
	if j := lookupFileProgress(this); j != nil && j.RecycleOnlyPath != "" {
		path := sinkShellPath(source)
		if flags&0x80 == 0 || !strings.EqualFold(filepath.Clean(path), filepath.Clean(j.RecycleOnlyPath)) {
			return 0x80004004
		}
		id, dir, ok := liveUndoIdentity(path)
		if !ok || dir || id != j.RecycleIdentity {
			return 0x80004004
		}
	}
	return sinkCancel(this)
}
func sinkPreNew(this, flags, dest, name uintptr) uintptr { return sinkCancel(this) }

func sinkShellPath(item uintptr) string {
	if item == 0 {
		return ""
	}
	var p *uint16
	if failed(com(item, 5, 0x80058000, uintptr(unsafe.Pointer(&p)))) || p == nil {
		return ""
	} // SIGDN_FILESYSPATH
	defer pCoTaskMemFree.Call(uintptr(unsafe.Pointer(p)))
	return windows.UTF16PtrToString(p)
}
func sinkRecord(this, source, hr, newItem uintptr, delete bool) uintptr {
	if j := lookupFileProgress(this); j != nil {
		// No names, paths, HRESULTs or file data leave the memory tracker.
		materialized := delete
		if delete && j.RecycleOnlyPath != "" {
			materialized = newItem != 0
		}
		if !delete && newItem != 0 {
			materialized = j.materialized(sinkShellPath(newItem))
		}
		j.Tracker.Post(sinkShellPath(source), uint32(hr), materialized)
		j.notify(false)
		if j.Tracker.CancelRequested() {
			return 0x80004004
		}
	}
	return 0
}
func sinkPostRename(this, flags, source, name, hr, newItem uintptr) uintptr {
	return sinkRecord(this, source, hr, newItem, false)
}
func sinkPostMove(this, flags, source, dest, name, hr, newItem uintptr) uintptr {
	return sinkRecord(this, source, hr, newItem, false)
}
func sinkPostCopy(this, flags, source, dest, name, hr, newItem uintptr) uintptr {
	return sinkRecord(this, source, hr, newItem, false)
}
func sinkPostDelete(this, flags, source, hr, newItem uintptr) uintptr {
	return sinkRecord(this, source, hr, newItem, true)
}
func sinkPostNew(this, flags, dest, name, template, attr, hr, newItem uintptr) uintptr {
	if j := lookupFileProgress(this); j != nil {
		path := sinkShellPath(newItem)
		if path == "" && dest != 0 && name != 0 {
			parent := sinkShellPath(dest)
			if parent != "" {
				path = filepath.Join(parent, windows.UTF16PtrToString((*uint16)(unsafe.Pointer(name))))
			}
		}
		j.Tracker.Post(path, uint32(hr), newItem != 0 && j.materialized(path))
		j.notify(false)
		if j.Tracker.CancelRequested() {
			return 0x80004004
		}
	}
	return 0
}
func sinkProgress(this, total, done uintptr) uintptr {
	if j := lookupFileProgress(this); j != nil {
		j.Tracker.Progress(uint32(total), uint32(done))
		j.notify(false)
		if j.Tracker.CancelRequested() {
			return 0x80004004
		}
	}
	return 0
}
func sinkTimer(this uintptr) uintptr { return 0 }

var fileProgressVtable = [19]uintptr{
	syscall.NewCallback(sinkQuery), syscall.NewCallback(sinkAddRef), syscall.NewCallback(sinkRelease),
	syscall.NewCallback(sinkStart), syscall.NewCallback(sinkFinish),
	syscall.NewCallback(sinkPreRename), syscall.NewCallback(sinkPostRename),
	syscall.NewCallback(sinkPreMove), syscall.NewCallback(sinkPostMove),
	syscall.NewCallback(sinkPreCopy), syscall.NewCallback(sinkPostCopy),
	syscall.NewCallback(sinkPreDelete), syscall.NewCallback(sinkPostDelete),
	syscall.NewCallback(sinkPreNew), syscall.NewCallback(sinkPostNew),
	syscall.NewCallback(sinkProgress), syscall.NewCallback(sinkTimer), syscall.NewCallback(sinkTimer), syscall.NewCallback(sinkTimer),
}

func newFileProgressSink(j *liveFileProgress) uintptr {
	addr, _, _ := pCallbackAlloc.Call(unsafe.Sizeof(fileProgressSink{}))
	if addr == 0 {
		return 0
	}
	s := (*fileProgressSink)(unsafe.Pointer(addr))
	*s = fileProgressSink{Vtable: uintptr(unsafe.Pointer(&fileProgressVtable[0])), Refs: 1, JobID: j.ID}
	fileProgressSinks.Store(j.ID, j)
	return addr
}
func attachFileProgress(fo uintptr, j *liveFileProgress) func() {
	if j == nil {
		return func() {}
	}
	sink := newFileProgressSink(j)
	if sink == 0 {
		return func() {}
	}
	var cookie uint32
	if failed(com(fo, 3, sink, uintptr(unsafe.Pointer(&cookie)))) {
		sinkRelease(sink)
		return func() {}
	}
	j.Tracker.EnableTracking()
	j.notify(true)
	return func() {
		// Stop future callbacks before releasing caller's ownership. If
		// Unadvise fails, COM's outstanding reference still owns the native
		// allocation and all later callbacks see Closed=true after Complete.
		com(fo, 4, uintptr(cookie))
		fileProgressSinks.Delete(j.ID)
		sinkRelease(sink)
	}
}
