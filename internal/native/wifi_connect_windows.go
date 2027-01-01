//go:build windows

package native

import (
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
	"runtime"
	"strings"
	"time"
	"unsafe"
)

var pWlanConnect = wlanapi.NewProc("WlanConnect")
var pWlanDisconnect = wlanapi.NewProc("WlanDisconnect")
var pWlanQuery = wlanapi.NewProc("WlanQueryInterface")

type wlanConnectParams struct {
	Mode           uint32
	Profile        *uint16
	SSID           *wlanSSID
	BSSID          uintptr
	BSSType, Flags uint32
}
type wlanConnectionPrefix struct {
	State, Mode uint32
	Profile     [256]uint16
	SSID        wlanSSID
}

func wlanQueryCurrent(handle uintptr, guid *windows.GUID) (wlanConnectionPrefix, uint32) {
	var count uint32
	var ptr uintptr
	rc, _, _ := pWlanQuery.Call(handle, uintptr(unsafe.Pointer(guid)), 7, 0, uintptr(unsafe.Pointer(&count)), uintptr(unsafe.Pointer(&ptr)), 0)
	if ptr != 0 {
		defer pWlanFree.Call(ptr)
	}
	if rc != 0 || ptr == 0 || uintptr(count) < unsafe.Sizeof(wlanConnectionPrefix{}) {
		if rc == 0 {
			rc = 13
		}
		return wlanConnectionPrefix{}, uint32(rc)
	}
	return *(*wlanConnectionPrefix)(unsafe.Pointer(ptr)), 0
}
func wlanState(handle uintptr, guid *windows.GUID) (uint32, bool) {
	var count uint32
	var ptr uintptr
	rc, _, _ := pWlanQuery.Call(handle, uintptr(unsafe.Pointer(guid)), 6, 0, uintptr(unsafe.Pointer(&count)), uintptr(unsafe.Pointer(&ptr)), 0)
	if ptr != 0 {
		defer pWlanFree.Call(ptr)
	}
	if rc != 0 || ptr == 0 || count < 4 {
		return 0, false
	}
	return *(*uint32)(unsafe.Pointer(ptr)), true
}
func wlanMatches(v wlanConnectionPrefix, target model.WiFiNetwork) bool {
	if v.State != 1 || v.SSID.Len > 32 {
		return false
	}
	return windows.UTF16ToString(v.Profile[:]) == target.Profile && string(v.SSID.Bytes[:v.SSID.Len]) == target.RawSSID
}
func wlanChange(target model.WiFiNetwork, disconnect bool) string {
	// Re-read live network metadata before applying. No profile XML, credential
	// extraction, profile creation/removal, auto-connect setting, or elevation.
	_, _, rows, msg := wlanSnapshot(true)
	cur, ok := model.FindWiFi(rows, target.ID)
	if !ok {
		if msg != "" {
			return msg
		}
		return "Network is no longer available"
	}
	if disconnect && !cur.CanDisconnect() || !disconnect && !cur.CanConnect() {
		return "Network state changed; refresh and try again"
	}
	guid, e := windows.GUIDFromString(cur.Adapter)
	if e != nil {
		return "Wi-Fi adapter is unavailable"
	}
	var handle uintptr
	var ver uint32
	if rc, _, _ := pWlanOpen.Call(2, 0, uintptr(unsafe.Pointer(&ver)), uintptr(unsafe.Pointer(&handle))); rc != 0 || handle == 0 {
		return fmt.Sprintf("WLAN unavailable (%d)", rc)
	}
	defer pWlanClose.Call(handle, 0)
	if disconnect {
		actual, code := wlanQueryCurrent(handle, &guid)
		if code != 0 || !wlanMatches(actual, cur) {
			return "Could not verify the current Wi-Fi connection; use Windows settings"
		}
		if rc, _, _ := pWlanDisconnect.Call(handle, uintptr(unsafe.Pointer(&guid)), 0); rc != 0 {
			return fmt.Sprintf("Windows refused disconnect (%d)", rc)
		}
	} else {
		profile, e := windows.UTF16PtrFromString(cur.Profile)
		if e != nil {
			return "Invalid saved profile"
		}
		ssid := wlanSSID{Len: uint32(len(cur.RawSSID))}
		copy(ssid.Bytes[:], cur.RawSSID)
		p := wlanConnectParams{Mode: 0, Profile: profile, SSID: &ssid, BSSType: cur.BSS}
		rc, _, _ := pWlanConnect.Call(handle, uintptr(unsafe.Pointer(&guid)), uintptr(unsafe.Pointer(&p)), 0)
		runtime.KeepAlive(profile)
		runtime.KeepAlive(ssid)
		runtime.KeepAlive(p)
		if rc != 0 {
			return fmt.Sprintf("Windows refused connection (%d)", rc)
		}
	}
	// WlanConnect returning success means only that the request was accepted.
	// Query the selected adapter for the observed result, bounded to ten seconds.
	end := time.Now().Add(10 * time.Second)
	for time.Now().Before(end) {
		time.Sleep(400 * time.Millisecond)
		if disconnect {
			if state, ok := wlanState(handle, &guid); ok && state == 4 {
				return "Disconnected from " + cur.Name
			}
		} else {
			actual, code := wlanQueryCurrent(handle, &guid)
			if code == 0 && wlanMatches(actual, cur) {
				return "Connected to " + cur.Name
			}
			if code == 5 {
				return "Connection requested; Windows denied verification. Check Wi-Fi settings."
			}
		}
	}
	return "Windows accepted the request; final connection state not verified"
}

type wifiChangeResult struct{ status string }

func (h *host) wifiAction(a string) bool {
	op, id, ok := strings.Cut(strings.TrimPrefix(a, "wifi:"), ":")
	if !strings.HasPrefix(a, "wifi:") || !ok || (op != "connect" && op != "disconnect") {
		return false
	}
	if h.state.Devices.WiFiChanging {
		return true
	}
	n, ok := model.FindWiFi(h.state.Devices.WiFiNetworks, id)
	if !ok {
		return true
	}
	disconnect := op == "disconnect"
	if disconnect && !n.CanDisconnect() || !disconnect && !n.CanConnect() {
		return true
	}
	// Clicks on explicit Connect/Disconnect buttons are the user's action.
	h.state.Devices.WiFiChanging = true
	h.state.Devices.WiFiTarget = n.ID
	h.state.Devices.WiFiStatus = "Connecting to " + n.Name + "…"
	if disconnect {
		h.state.Devices.WiFiStatus = "Disconnecting from " + n.Name + "…"
	}
	if h.wifiChangeResults == nil {
		h.wifiChangeResults = make(chan wifiChangeResult, 1)
	}
	ch, hwnd := h.wifiChangeResults, h.hwnd
	go func() { ch <- wifiChangeResult{wlanChange(n, disconnect)}; pPostMessage.Call(hwnd, 0x8027, 0, 0) }()
	return true
}
func (h *host) finishWiFiChange() {
	select {
	case r := <-h.wifiChangeResults:
		h.state.Devices.WiFiChanging = false
		h.state.Devices.WiFiTarget = ""
		h.state.Status = r.status
		h.requestWiFi(true)
	default:
	}
}
