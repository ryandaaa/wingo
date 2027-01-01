//go:build windows && amd64

package native

import (
	"context"
	"golang.org/x/sys/windows"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

// TypedEventHandler<UserNotificationListener, UserNotificationChangedEventArgs>
// is an IUnknown-based WinRT delegate. IID derived from Microsoft's WinRT
// parameterized interface signature with the documented UUIDv5 namespace.
// The delegate stores no Go pointers or notification content: it posts only
// a generation token to the HWND. Storage is native CoTaskMem, reference-counted.
var iidNotificationChanged = windows.GUID{Data1: 0x131cebd4, Data2: 0x37f8, Data3: 0x5675, Data4: [8]byte{0xbe, 0x90, 0x74, 0x3b, 0xed, 0x0c, 0x56, 0x0c}}
var noticeEpoch = time.Now()

type noticeDelegate struct {
	Vtable     uintptr
	Refs       int32
	Active     int32
	Hwnd       uintptr
	Generation uint64
	LastPost   int64
}

func noticeDelegateQuery(this, riid, result uintptr) uintptr {
	if result == 0 {
		return 0x80004003
	}
	out := (*uintptr)(unsafe.Pointer(result))
	*out = 0
	if riid == 0 {
		return 0x80004003
	}
	iid := *(*windows.GUID)(unsafe.Pointer(riid))
	if iid != iidCallbackUnknown && iid != iidCallbackAgile && iid != iidNotificationChanged {
		return 0x80004002
	}
	noticeDelegateAddRef(this)
	*out = this
	return 0
}
func noticeDelegateAddRef(this uintptr) uintptr {
	d := (*noticeDelegate)(unsafe.Pointer(this))
	return uintptr(atomic.AddInt32(&d.Refs, 1))
}
func noticeDelegateRelease(this uintptr) uintptr {
	d := (*noticeDelegate)(unsafe.Pointer(this))
	n := atomic.AddInt32(&d.Refs, -1)
	if n == 0 {
		pCallbackFree.Call(this)
	}
	return uintptr(n)
}
func noticeDelegateInvoke(this, sender, args uintptr) uintptr {
	d := (*noticeDelegate)(unsafe.Pointer(this))
	if atomic.LoadInt32(&d.Active) != 0 {
		now := time.Since(noticeEpoch).Nanoseconds() + int64(time.Second)
		old := atomic.LoadInt64(&d.LastPost)
		if now-old < int64(250*time.Millisecond) || !atomic.CompareAndSwapInt64(&d.LastPost, old, now) {
			return 0
		}
		// Coalesce on the UI thread, never dereference args or sender.
		pPostMessage.Call(d.Hwnd, 0x8032, uintptr(d.Generation), 0)
	}
	return 0
}

var noticeDelegateVtable = [4]uintptr{
	syscall.NewCallback(noticeDelegateQuery),
	syscall.NewCallback(noticeDelegateAddRef),
	syscall.NewCallback(noticeDelegateRelease),
	syscall.NewCallback(noticeDelegateInvoke),
}

func observeNotificationChanges(ctx context.Context, hwnd uintptr, generation uint64) {
	if ctx.Err() != nil {
		return
	}
	done, err := winrtStart()
	if err != nil {
		return
	}
	defer done()
	listener := notificationListener()
	if listener == 0 {
		return
	}
	defer com(listener, 2)
	if noticeAccess(listener) != 1 {
		return
	}
	addr, _, _ := pCallbackAlloc.Call(unsafe.Sizeof(noticeDelegate{}))
	if addr == 0 {
		return
	}
	d := (*noticeDelegate)(unsafe.Pointer(addr))
	*d = noticeDelegate{Vtable: uintptr(unsafe.Pointer(&noticeDelegateVtable[0])), Refs: 1, Active: 1, Hwnd: hwnd, Generation: generation}
	defer noticeDelegateRelease(addr)
	var token int64
	if failed(com(listener, 8, addr, uintptr(unsafe.Pointer(&token)))) {
		return
	}
	<-ctx.Done()
	atomic.StoreInt32(&d.Active, 0)
	// If unregister fails, Windows may retain a ref; it is inactive and
	// owns its native memory until its final Release.
	com(listener, 9, uintptr(token))
}
