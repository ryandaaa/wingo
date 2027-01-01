//go:build windows && amd64

package native

import (
	"fmt"
	"runtime"
	"strings"
	"time"
	"unsafe"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
)

var (
	pSHGetAppsFolderItem    = shell32.NewProc("SHGetKnownFolderItem")
	pAllowPackageForeground = ole32.NewProc("CoAllowSetForegroundWindow")
	pProcessApplicationID   = kernel32.NewProc("GetApplicationUserModelId")

	iidAppsShellItem      = windows.GUID{Data1: 0x43826d1e, Data2: 0xe718, Data3: 0x42ee, Data4: [8]byte{0xbc, 0x55, 0xa1, 0xe2, 0x61, 0xc3, 0x7b, 0xfe}}
	bhidAppsEnumItems     = windows.GUID{Data1: 0x94f60519, Data2: 0x2850, Data3: 0x4924, Data4: [8]byte{0xaa, 0x5a, 0xd1, 0x5e, 0x84, 0x86, 0x80, 0x39}}
	iidAppsEnumShellItems = windows.GUID{Data1: 0x70629033, Data2: 0xe363, Data3: 0x4a28, Data4: [8]byte{0xa5, 0x67, 0x0d, 0xb7, 0x80, 0x06, 0xe6, 0xd7}}
	clsidPackageActivator = windows.GUID{Data1: 0x45ba127d, Data2: 0x10a8, Data3: 0x46ea, Data4: [8]byte{0x8a, 0xb7, 0x56, 0xea, 0x90, 0x78, 0x94, 0x3c}}
	iidPackageActivator   = windows.GUID{Data1: 0x2e941141, Data2: 0x7f97, Data3: 0x4756, Data4: [8]byte{0xba, 0x1d, 0x9d, 0xec, 0xde, 0x89, 0x4a, 0x3d}}
)

// IShellItem::GetDisplayName returns a COM-owned PWSTR. Release promptly
// and place an explicit bound on strings obtained from shell extensions.
func appsItemDisplayName(item uintptr, kind uintptr) string {
	var p uintptr
	if failed(com(item, 5, kind, uintptr(unsafe.Pointer(&p)))) || p == 0 {
		return ""
	}
	defer pCoTaskMemFree.Call(p)
	var buf [1024]uint16
	for i := range buf {
		u := *(*uint16)(unsafe.Pointer(p + uintptr(i)*2))
		if u == 0 {
			return windows.UTF16ToString(buf[:i])
		}
		buf[i] = u
	}
	return ""
}

// Real shell AppsFolder enumeration. No shortcut execution, no shell
// parsing of user input, and no COM references leave this worker's STA.
func listPackagedApps() []model.App {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hr, _, _ := pCoInitialize.Call(0, 2)
	if failed(hr) {
		return nil
	}
	defer pCoUninitialize.Call()
	if pSHGetAppsFolderItem.Find() != nil {
		return nil
	}
	var folder uintptr
	hr, _, _ = pSHGetAppsFolderItem.Call(uintptr(unsafe.Pointer(windows.FOLDERID_AppsFolder)), 0, 0, uintptr(unsafe.Pointer(&iidAppsShellItem)), uintptr(unsafe.Pointer(&folder)))
	if failed(hr) || folder == 0 {
		return nil
	}
	defer com(folder, 2)
	var enumerator uintptr
	if failed(com(folder, 3, 0, uintptr(unsafe.Pointer(&bhidAppsEnumItems)), uintptr(unsafe.Pointer(&iidAppsEnumShellItems)), uintptr(unsafe.Pointer(&enumerator)))) || enumerator == 0 {
		return nil
	}
	defer com(enumerator, 2)
	seen := map[string]bool{}
	var out []model.App
	deadline := time.Now().Add(3 * time.Second)
	for i := 0; i < 2048 && len(out) < 512 && time.Now().Before(deadline); i++ {
		var item uintptr
		var fetched uint32
		hr := com(enumerator, 3, 1, uintptr(unsafe.Pointer(&item)), uintptr(unsafe.Pointer(&fetched)))
		if failed(hr) || fetched != 1 || item == 0 {
			if item != 0 {
				com(item, 2)
			}
			break
		}
		id := appsItemDisplayName(item, 0x80018001) // SIGDN_PARENTRELATIVEPARSING
		name := ""
		if model.ValidPackageAUMID(id) && !seen[strings.ToLower(id)] {
			name = strings.TrimSpace(appsItemDisplayName(item, 0)) // SIGDN_NORMALDISPLAY
		}
		com(item, 2)
		if name == "" {
			continue
		}
		seen[strings.ToLower(id)] = true
		out = append(out, model.App{Name: name, AUMID: id, Icon: "monitor", Color: "#a7dcc0"})
	}
	return out
}

// This fallback is only for a live process with the same creation time,
// when a packaged application's window lacks a property-store AppID.
func processPackageAUMID(id model.WindowIdentity) string {
	if id.PID == 0 || id.ProcessStarted == 0 || pProcessApplicationID.Find() != nil {
		return ""
	}
	proc, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, id.PID)
	if err != nil {
		return ""
	}
	defer windows.CloseHandle(proc)
	var creation, exit, kernel, user windows.Filetime
	if windows.GetProcessTimes(proc, &creation, &exit, &kernel, &user) != nil ||
		uint64(creation.HighDateTime)<<32|uint64(creation.LowDateTime) != id.ProcessStarted {
		return ""
	}
	var buf [256]uint16
	n := uint32(len(buf))
	r, _, _ := pProcessApplicationID.Call(uintptr(proc), uintptr(unsafe.Pointer(&n)), uintptr(unsafe.Pointer(&buf[0])))
	if r != 0 || n == 0 || n > uint32(len(buf)) {
		return ""
	}
	name := windows.UTF16ToString(buf[:n])
	if !model.ValidPackageAUMID(name) {
		return ""
	}
	return name
}

func activateInstalledPackage(id string) error {
	if !model.ValidPackageAUMID(id) {
		return fmt.Errorf("Invalid installed application identity")
	}
	if windows.GetCurrentProcessToken().IsElevated() {
		return fmt.Errorf("Open WinGo as a normal Windows user to launch packaged apps")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hr, _, _ := pCoInitialize.Call(0, 2)
	if failed(hr) {
		return fmt.Errorf("Windows activation unavailable (0x%08X)", uint32(hr))
	}
	defer pCoUninitialize.Call()
	var manager uintptr
	hr, _, _ = pCoCreate.Call(uintptr(unsafe.Pointer(&clsidPackageActivator)), 0, 23, uintptr(unsafe.Pointer(&iidPackageActivator)), uintptr(unsafe.Pointer(&manager)))
	if failed(hr) || manager == 0 {
		return fmt.Errorf("Windows activation unavailable (0x%08X)", uint32(hr))
	}
	defer com(manager, 2)
	if pAllowPackageForeground.Find() == nil {
		pAllowPackageForeground.Call(manager, 0)
	}
	p, err := windows.UTF16PtrFromString(id)
	if err != nil {
		return err
	}
	var pid uint32
	// IApplicationActivationManager::ActivateApplication; no args and no
	// fallback to a shell command or arbitrary URI. Report exact HRESULT.
	hr = com(manager, 3, uintptr(unsafe.Pointer(p)), 0, 2, uintptr(unsafe.Pointer(&pid))) // AO_NOERRORUI
	runtime.KeepAlive(p)
	if failed(hr) {
		return fmt.Errorf("Windows could not activate this app (0x%08X)", uint32(hr))
	}
	return nil
}
