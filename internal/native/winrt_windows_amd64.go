//go:build windows && amd64

package native

import (
	"context"
	"fmt"
	"runtime"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// WinRT ABI utility functions. The caller owns every returned interface, and
// must use it on the initialized OS thread. No scripts or managed runtime.
var combase = windows.NewLazySystemDLL("combase.dll")
var (
	roInit          = combase.NewProc("RoInitialize")
	roUninit        = combase.NewProc("RoUninitialize")
	roFactory       = combase.NewProc("RoGetActivationFactory")
	winCreateString = combase.NewProc("WindowsCreateString")
	winDeleteString = combase.NewProc("WindowsDeleteString")
	winStringBuffer = combase.NewProc("WindowsGetStringRawBuffer")
)
var iidAsyncInfo = windows.GUID{Data1: 0x36, Data4: [8]byte{0xc0, 0, 0, 0, 0, 0, 0, 0x46}}

func winrtStart() (func(), error) {
	runtime.LockOSThread()
	if roInit.Find() != nil {
		runtime.UnlockOSThread()
		return nil, fmt.Errorf("WinRT unavailable")
	}
	r, _, _ := roInit.Call(1) // RO_INIT_MULTITHREADED
	if failed(r) {
		runtime.UnlockOSThread()
		return nil, fmt.Errorf("WinRT initialization failed (%08x)", uint32(r))
	}
	return func() { roUninit.Call(); runtime.UnlockOSThread() }, nil
}
func winrtFactory(class string, iid *windows.GUID) (uintptr, error) {
	name, err := windows.UTF16FromString(class)
	if err != nil {
		return 0, err
	}
	var hs, factory uintptr
	r, _, _ := winCreateString.Call(uintptr(unsafe.Pointer(&name[0])), uintptr(len(name)-1), uintptr(unsafe.Pointer(&hs)))
	runtime.KeepAlive(name)
	if failed(r) {
		return 0, fmt.Errorf("WinRT string failed (%08x)", uint32(r))
	}
	defer winDeleteString.Call(hs)
	r, _, _ = roFactory.Call(hs, uintptr(unsafe.Pointer(iid)), uintptr(unsafe.Pointer(&factory)))
	runtime.KeepAlive(iid)
	if failed(r) || factory == 0 {
		return 0, fmt.Errorf("WinRT activation failed (%08x)", uint32(r))
	}
	return factory, nil
}
func winrtString(obj uintptr, slot int) string {
	var hs uintptr
	if failed(com(obj, slot, uintptr(unsafe.Pointer(&hs)))) || hs == 0 {
		return ""
	}
	defer winDeleteString.Call(hs)
	var length uint32
	ptr, _, _ := winStringBuffer.Call(hs, uintptr(unsafe.Pointer(&length)))
	if ptr == 0 || length > 32768 {
		return ""
	}
	return windows.UTF16ToString(unsafe.Slice((*uint16)(unsafe.Pointer(ptr)), int(length)))
}

// IAsyncOperation<T>.GetResults is vtable index 8. Poll IAsyncInfo only on
// the worker thread; never block the window message pump. Cancel on timeout.
// This returns an HRESULT-derived error rather than treating an operation's
// successful completion as proof that its semantic result is true/allowed.
func winrtAwait(op uintptr, out unsafe.Pointer, timeout time.Duration) error {
	return winrtAwaitContext(context.Background(), op, out, timeout)
}
func winrtAwaitContext(ctx context.Context, op uintptr, out unsafe.Pointer, timeout time.Duration) error {
	if op == 0 {
		return fmt.Errorf("WinRT operation unavailable")
	}
	defer com(op, 2)
	var info uintptr
	if failed(com(op, 0, uintptr(unsafe.Pointer(&iidAsyncInfo)), uintptr(unsafe.Pointer(&info)))) || info == 0 {
		return fmt.Errorf("WinRT async status unavailable")
	}
	defer com(info, 2)
	deadline := time.Now().Add(timeout)
	for {
		var status uint32
		r := com(info, 7, uintptr(unsafe.Pointer(&status)))
		if failed(r) {
			return fmt.Errorf("WinRT operation status failed (%08x)", uint32(r))
		}
		switch status {
		case 1:
			r = com(op, 8, uintptr(out))
			runtime.KeepAlive(out)
			com(info, 10)
			if failed(r) {
				return fmt.Errorf("WinRT operation result failed (%08x)", uint32(r))
			}
			return nil
		case 2, 3:
			var hr uint32
			com(info, 8, uintptr(unsafe.Pointer(&hr)))
			com(info, 10)
			return fmt.Errorf("WinRT operation ended (%08x)", hr)
		}
		if ctx.Err() != nil {
			com(info, 9)
			return ctx.Err()
		}
		if time.Now().After(deadline) {
			com(info, 9)
			return fmt.Errorf("WinRT operation timed out")
		}
		time.Sleep(40 * time.Millisecond)
	}
}
