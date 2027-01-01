//go:build windows && amd64

package native

import (
	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
	"path/filepath"
	"runtime"
	"strings"
	"unsafe"
)

var (
	clsidShellLink       = windows.GUID{Data1: 0x00021401, Data4: [8]byte{0xc0, 0, 0, 0, 0, 0, 0, 0x46}}
	iidShellLinkW        = windows.GUID{Data1: 0x000214f9, Data4: [8]byte{0xc0, 0, 0, 0, 0, 0, 0, 0x46}}
	iidPersistFile       = windows.GUID{Data1: 0x0000010b, Data4: [8]byte{0xc0, 0, 0, 0, 0, 0, 0, 0x46}}
	iidPropertyStore     = windows.GUID{Data1: 0x886d8eeb, Data2: 0x8cf2, Data3: 0x4446, Data4: [8]byte{0x8d, 0x02, 0xcd, 0xba, 0x1d, 0xbd, 0xcf, 0x99}}
	pWindowPropertyStore = shell32.NewProc("SHGetPropertyStoreForWindow")
	pPropVariantClear    = ole32.NewProc("PropVariantClear")
)

type propertyKey struct {
	Fmtid windows.GUID
	PID   uint32
}

var appIDKey = propertyKey{windows.GUID{Data1: 0x9f4c2855, Data2: 0x9f79, Data3: 0x4b39, Data4: [8]byte{0xa8, 0xd0, 0xe1, 0xd4, 0x2d, 0xe1, 0xd5, 0xf3}}, 5}

type propVariant struct {
	VT, R1, R2, R3 uint16
	Ptr            uintptr
	Extra          uintptr
}

func readAppID(store uintptr) string { return readPropertyString(store, &appIDKey) }
func readPropertyString(store uintptr, key *propertyKey) string {
	if store == 0 {
		return ""
	}
	var p propVariant
	if failed(com(store, 5, uintptr(unsafe.Pointer(key)), uintptr(unsafe.Pointer(&p)))) {
		return ""
	}
	defer pPropVariantClear.Call(uintptr(unsafe.Pointer(&p)))
	if p.VT != 31 || p.Ptr == 0 {
		return ""
	}
	// Windows property store returns a null-terminated VT_LPWSTR.
	v := make([]uint16, 0, 128)
	for i := 0; i < 1024; i++ {
		u := *(*uint16)(unsafe.Pointer(p.Ptr + uintptr(i*2)))
		if u == 0 {
			return windows.UTF16ToString(v)
		}
		v = append(v, u)
	}
	return ""
}
func windowAUMID(hwnd uintptr) string {
	if pWindowPropertyStore.Find() != nil {
		return ""
	}
	var store uintptr
	r, _, _ := pWindowPropertyStore.Call(hwnd, uintptr(unsafe.Pointer(&iidPropertyStore)), uintptr(unsafe.Pointer(&store)))
	if failed(r) || store == 0 {
		return ""
	}
	defer com(store, 2)
	return readAppID(store)
}
func readShortcutIdentity(app model.App) model.ShortcutIdentity {
	out := model.ShortcutIdentity{Name: app.Name}
	if !strings.EqualFold(filepath.Ext(app.Path), ".lnk") {
		return out
	}
	path, err := windows.UTF16PtrFromString(app.Path)
	if err != nil {
		return out
	}
	var link uintptr
	hr, _, _ := pCoCreate.Call(uintptr(unsafe.Pointer(&clsidShellLink)), 0, 1, uintptr(unsafe.Pointer(&iidShellLinkW)), uintptr(unsafe.Pointer(&link)))
	if failed(hr) || link == 0 {
		return out
	}
	defer com(link, 2)
	var persist uintptr
	if failed(com(link, 0, uintptr(unsafe.Pointer(&iidPersistFile)), uintptr(unsafe.Pointer(&persist)))) || persist == 0 {
		return out
	}
	defer com(persist, 2)
	// STGM_READ; never call IShellLink::Resolve or execute the link.
	if failed(com(persist, 5, uintptr(unsafe.Pointer(path)), 0)) {
		return out
	}
	buf := make([]uint16, 32768)
	if !failed(com(link, 3, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), 0, 4)) {
		target := windows.UTF16ToString(buf)
		if filepath.IsAbs(target) && strings.EqualFold(filepath.Ext(target), ".exe") {
			out.Target = target
		}
	}
	var store uintptr
	if !failed(com(link, 0, uintptr(unsafe.Pointer(&iidPropertyStore)), uintptr(unsafe.Pointer(&store)))) && store != 0 {
		out.AppID = readAppID(store)
		com(store, 2)
	}
	runtime.KeepAlive(path)
	return out
}
func readShortcutIdentities(apps []model.App) []model.ShortcutIdentity {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hr, _, _ := pCoInitialize.Call(0, 2)
	if failed(hr) {
		return nil
	}
	defer pCoUninitialize.Call()
	var out []model.ShortcutIdentity
	for _, a := range apps {
		v := readShortcutIdentity(a)
		if v.Target != "" || v.AppID != "" {
			out = append(out, v)
		}
	}
	return out
}

var (
	iidRecentPersistStream = windows.GUID{Data1: 0x00000109, Data4: [8]byte{0xc0, 0, 0, 0, 0, 0, 0, 0x46}}
	pRecentMemoryStream    = windows.NewLazySystemDLL("shlwapi.dll").NewProc("SHCreateMemStream")
)

func rawRecentLinkTarget(data []byte) string {
	// The .lnk is already opened under os.Root and size-limited. Loading
	// bytes as IPersistStream avoids reopening an untrusted path via COM.
	if len(data) < 76 || len(data) > 64<<10 || pRecentMemoryStream.Find() != nil {
		return ""
	}
	if data[0] != 0x4c || data[1] != 0 || data[2] != 0 || data[3] != 0 {
		return ""
	}
	stream, _, _ := pRecentMemoryStream.Call(uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)))
	runtime.KeepAlive(data)
	if stream == 0 {
		return ""
	}
	defer com(stream, 2)
	var link uintptr
	hr, _, _ := pCoCreate.Call(uintptr(unsafe.Pointer(&clsidShellLink)), 0, 1, uintptr(unsafe.Pointer(&iidShellLinkW)), uintptr(unsafe.Pointer(&link)))
	if failed(hr) || link == 0 {
		return ""
	}
	defer com(link, 2)
	var persist uintptr
	if failed(com(link, 0, uintptr(unsafe.Pointer(&iidRecentPersistStream)), uintptr(unsafe.Pointer(&persist)))) || persist == 0 {
		return ""
	}
	defer com(persist, 2)
	if failed(com(persist, 5, stream)) {
		return ""
	}
	buf := make([]uint16, 32768)
	if failed(com(link, 3, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), 0, 4)) {
		return ""
	}
	return windows.UTF16ToString(buf)
}
