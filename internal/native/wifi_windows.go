//go:build windows

package native

import (
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
	"strings"
	"unsafe"
)

var wlanapi = windows.NewLazySystemDLL("wlanapi.dll")
var (
	pWlanOpen      = wlanapi.NewProc("WlanOpenHandle")
	pWlanClose     = wlanapi.NewProc("WlanCloseHandle")
	pWlanFree      = wlanapi.NewProc("WlanFreeMemory")
	pWlanEnum      = wlanapi.NewProc("WlanEnumInterfaces")
	pWlanAvailable = wlanapi.NewProc("WlanGetAvailableNetworkList")
)

type wlanIF struct {
	GUID        windows.GUID
	Description [256]uint16
	State       uint32
}
type wlanSSID struct {
	Len   uint32
	Bytes [32]byte
}
type wlanNetwork struct {
	Profile                                                   [256]uint16
	SSID                                                      wlanSSID
	BSSType, BSSIDs, Connectable, Reason, PhyCount            uint32
	Phys                                                      [8]uint32
	MorePhy, Quality, Security, Auth, Cipher, Flags, Reserved uint32
}

func wlanSnapshot(networks bool) (bool, bool, []model.WiFiNetwork, string) {
	if pWlanOpen.Find() != nil {
		return false, false, nil, "WLAN service unavailable"
	}
	var version uint32
	var handle uintptr
	if r, _, _ := pWlanOpen.Call(2, 0, uintptr(unsafe.Pointer(&version)), uintptr(unsafe.Pointer(&handle))); r != 0 || handle == 0 {
		return false, false, nil, fmt.Sprintf("WLAN unavailable (%d)", r)
	}
	defer pWlanClose.Call(handle, 0)
	var list uintptr
	if r, _, _ := pWlanEnum.Call(handle, 0, uintptr(unsafe.Pointer(&list))); r != 0 || list == 0 {
		return false, false, nil, fmt.Sprintf("Cannot read Wi-Fi adapters (%d)", r)
	}
	defer pWlanFree.Call(list)
	count := min(*(*uint32)(unsafe.Pointer(list)), 64)
	if count == 0 {
		return false, false, nil, "No Wi-Fi adapters"
	}
	interfaces := unsafe.Slice((*wlanIF)(unsafe.Pointer(list+8)), int(count))
	connected := false
	for _, a := range interfaces {
		if a.State == 1 {
			connected = true
		}
	}
	if !networks {
		return true, connected, nil, ""
	}
	var rows []model.WiFiNetwork
	status := ""
	for _, a := range interfaces {
		var nl uintptr
		r, _, _ := pWlanAvailable.Call(handle, uintptr(unsafe.Pointer(&a.GUID)), 0, 0, uintptr(unsafe.Pointer(&nl)))
		if r != 0 || nl == 0 {
			if r == 5 {
				status = "Windows denied access to nearby networks."
			} else {
				status = fmt.Sprintf("Cannot read networks (%d)", r)
			}
			continue
		}
		n := min(*(*uint32)(unsafe.Pointer(nl)), 1024)
		arr := unsafe.Slice((*wlanNetwork)(unsafe.Pointer(nl+8)), int(n))
		for _, v := range arr {
			if v.SSID.Len == 0 || v.SSID.Len > 32 {
				continue
			}
			name := strings.ToValidUTF8(string(v.SSID.Bytes[:v.SSID.Len]), "�")
			profile := windows.UTF16ToString(v.Profile[:])
			raw := string(v.SSID.Bytes[:v.SSID.Len])
			adapter := a.GUID.String()
			rows = append(rows, model.WiFiNetwork{Name: name, ID: model.WiFiIdentity(adapter, profile, raw, v.BSSType, v.Auth, v.Cipher), Adapter: adapter, AdapterName: windows.UTF16ToString(a.Description[:]), Profile: profile, RawSSID: raw, BSS: v.BSSType, Connectable: v.Connectable != 0, Quality: min(v.Quality, 100), Connected: v.Flags&1 != 0, Secured: v.Security != 0, Saved: v.Flags&2 != 0 && profile != ""})
		}
		pWlanFree.Call(nl)
	}
	return true, connected, model.NormalizeWiFi(rows), status
}

// Explicit Refresh only. Request scanning without profile or location
// workarounds. Drivers complete asynchronously; the caller waits briefly then
// reads the available-list API without claiming a scan-complete notification.
func wlanRequestScan() string {
	if pWlanOpen.Find() != nil {
		return "WLAN service unavailable"
	}
	var ver uint32
	var handle uintptr
	if rc, _, _ := pWlanOpen.Call(2, 0, uintptr(unsafe.Pointer(&ver)), uintptr(unsafe.Pointer(&handle))); rc != 0 || handle == 0 {
		return fmt.Sprintf("WLAN unavailable (%d)", rc)
	}
	defer pWlanClose.Call(handle, 0)
	var list uintptr
	if rc, _, _ := pWlanEnum.Call(handle, 0, uintptr(unsafe.Pointer(&list))); rc != 0 || list == 0 {
		return fmt.Sprintf("Cannot read Wi-Fi adapters (%d)", rc)
	}
	defer pWlanFree.Call(list)
	count := min(*(*uint32)(unsafe.Pointer(list)), 64)
	if count == 0 {
		return "No Wi-Fi adapters"
	}
	scan := wlanapi.NewProc("WlanScan")
	success := false
	var last uintptr
	for _, a := range unsafe.Slice((*wlanIF)(unsafe.Pointer(list+8)), int(count)) {
		rc, _, _ := scan.Call(handle, uintptr(unsafe.Pointer(&a.GUID)), 0, 0, 0)
		last = rc
		if rc == 0 {
			success = true
		}
	}
	if !success {
		if last == 5 {
			return "Windows denied nearby network access. Check location settings."
		}
		return fmt.Sprintf("Wi-Fi scan unavailable (%d)", last)
	}
	return ""
}
