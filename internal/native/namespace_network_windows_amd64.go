//go:build windows && amd64

package native

import (
	"fmt"
	"runtime"
	"strings"
	"unsafe"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
)

var bhidEnumItems = windows.GUID{Data1: 0x94f60519, Data2: 0x2850, Data3: 0x4924, Data4: [8]byte{0xaa, 0x5a, 0xd1, 0x5e, 0x84, 0x86, 0x80, 0x39}}
var iidEnumShellItems = windows.GUID{Data1: 0x70629033, Data2: 0xe363, Data3: 0x4a28, Data4: [8]byte{0xa5, 0x67, 0x0d, 0xb7, 0x80, 0x06, 0xe6, 0xd7}}

const networkParsingName = "::{F02C1A0D-BE21-4350-88B0-7367FC96EF3C}"
const sigdnDesktopAbsoluteParsing = 0x80028000

// Windows Shell's own discovery, the same namespace used by WinRust finding/lan.rs.
// Never scans IP ranges or probes shares of listed computers: a server is
// enumerated only after the user opens that server. All COM calls run on an STA
// worker, never on the UI thread, with released interfaces and bounded rows.
func enumerateNetworkNamespace(key string) model.NamespaceListing {
	v := model.NamespaceListing{}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hr, _, _ := pCoInitialize.Call(0, 2)
	if failed(hr) {
		v.Error = fmt.Sprintf("Windows Network unavailable (%08x)", uint32(hr))
		return v
	}
	defer pCoUninitialize.Call()
	path, server := networkParsingName, ""
	if strings.HasPrefix(key, model.NetworkServerPrefix) {
		s, ok := model.UNCServer(strings.TrimPrefix(key, model.NetworkServerPrefix))
		if !ok {
			v.Error = "Invalid computer address"
			return v
		}
		path = s
		server = s
	}
	item, err := shellFileItem(path)
	if err != nil {
		v.Error = err.Error()
		return v
	}
	defer com(item, 2)
	var list uintptr
	hr = com(item, 3, 0, uintptr(unsafe.Pointer(&bhidEnumItems)), uintptr(unsafe.Pointer(&iidEnumShellItems)), uintptr(unsafe.Pointer(&list)))
	if failed(hr) || list == 0 {
		v.Error = fmt.Sprintf("Windows could not enumerate the location (%08x)", uint32(hr))
		return v
	}
	defer com(list, 2)
	var paths []string
	for i := 0; i < model.NamespaceRowLimit; i++ {
		var child uintptr
		var fetched uint32
		hr = com(list, 3, 1, uintptr(unsafe.Pointer(&child)), uintptr(unsafe.Pointer(&fetched)))
		if failed(hr) {
			if child != 0 {
				com(child, 2)
			}
			v.Error = fmt.Sprintf("Windows enumeration interrupted (%08x)", uint32(hr))
			v.Partial = len(paths) > 0
			break
		}
		if fetched == 0 || child == 0 {
			if child != 0 {
				com(child, 2)
			}
			break
		}
		name := networkDisplayName(child)
		com(child, 2)
		if name != "" {
			paths = append(paths, name)
		}
		if i == model.NamespaceRowLimit-1 {
			v.Partial = true
		}
	}
	v.Rows = model.NetworkItems(paths, server)
	return v
}
func networkDisplayName(item uintptr) string {
	var p uintptr
	hr := com(item, 5, sigdnDesktopAbsoluteParsing, uintptr(unsafe.Pointer(&p)))
	if p == 0 {
		return ""
	}
	defer pCoTaskMemFree.Call(p)
	if failed(hr) {
		return ""
	}
	// The Shell ABI returns a null-terminated CoTaskMem string. Bound the read.
	u := make([]uint16, 0, 128)
	for i := 0; i < 32768; i++ {
		ch := *(*uint16)(unsafe.Pointer(p + uintptr(i*2)))
		if ch == 0 {
			return windows.UTF16ToString(u)
		}
		u = append(u, ch)
	}
	return ""
}
