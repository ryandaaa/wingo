//go:build windows && amd64

package native

import (
	"fmt"
	"golang.org/x/sys/windows"
	"runtime"
	"unsafe"
)

var clsidFolderPicker = windows.GUID{Data1: 0xdc1c5a9c, Data2: 0xe88a, Data3: 0x4dde, Data4: [8]byte{0xa5, 0xa1, 0x60, 0xf8, 0x2a, 0x20, 0xae, 0xf7}}
var iidFolderPicker = windows.GUID{Data1: 0xd57c7288, Data2: 0xd4ad, Data3: 0x4768, Data4: [8]byte{0xbe, 0x02, 0x9d, 0x96, 0x95, 0x32, 0xd9, 0x60}}

func chooseFolder(owner uintptr, initial, title string) (string, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hr, _, _ := pCoInitialize.Call(0, 2)
	if failed(hr) {
		return "", fmt.Errorf("Windows folder picker unavailable (%08x)", uint32(hr))
	}
	defer pCoUninitialize.Call()
	var dlg uintptr
	hr, _, _ = pCoCreate.Call(uintptr(unsafe.Pointer(&clsidFolderPicker)), 0, 1, uintptr(unsafe.Pointer(&iidFolderPicker)), uintptr(unsafe.Pointer(&dlg)))
	if failed(hr) || dlg == 0 {
		return "", fmt.Errorf("Windows folder picker unavailable (%08x)", uint32(hr))
	}
	defer com(dlg, 2)
	var opts uint32
	if failed(com(dlg, 10, uintptr(unsafe.Pointer(&opts)))) {
		return "", fmt.Errorf("Could not read folder picker options")
	}
	opts |= 0x20 | 0x40 | 0x800 | 8 // PICKFOLDERS | FORCEFILESYSTEM | PATHMUSTEXIST | NOCHANGEDIR
	if failed(com(dlg, 9, uintptr(opts))) {
		return "", fmt.Errorf("Could not configure folder picker")
	}
	if title != "" {
		v, _ := windows.UTF16PtrFromString(title)
		com(dlg, 17, uintptr(unsafe.Pointer(v)))
		runtime.KeepAlive(v)
	}
	if initial != "" {
		if item, e := shellFileItem(initial); e == nil {
			com(dlg, 12, item)
			com(item, 2)
		}
	}
	hr = com(dlg, 3, owner)
	if uint32(hr) == 0x800704c7 {
		return "", nil
	}
	if failed(hr) {
		return "", fmt.Errorf("Folder picker failed (%08x)", uint32(hr))
	}
	var result uintptr
	if failed(com(dlg, 20, uintptr(unsafe.Pointer(&result)))) || result == 0 {
		return "", fmt.Errorf("No folder selected")
	}
	defer com(result, 2)
	path := sinkShellPath(result)
	if path == "" {
		return "", fmt.Errorf("Choose a filesystem folder")
	}
	return path, nil
}
