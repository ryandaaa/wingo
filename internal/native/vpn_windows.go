//go:build windows

package native

import (
	"crypto/sha256"
	"fmt"
	"runtime"
	"sort"
	"strings"
	"time"
	"unsafe"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
)

var rasDLL = windows.NewLazySystemDLL("rasapi32.dll")
var (
	rasEnumEntries     = rasDLL.NewProc("RasEnumEntriesW")
	rasEnumConnections = rasDLL.NewProc("RasEnumConnectionsW")
	rasGetProperties   = rasDLL.NewProc("RasGetEntryPropertiesW")
	rasGetStatus       = rasDLL.NewProc("RasGetConnectStatusW")
	rasHangUp          = rasDLL.NewProc("RasHangUpW")
	rasDialog          = windows.NewLazySystemDLL("rasdlg.dll").NewProc("RasDialDlgW")
)

const rasBufferTooSmall = 603
const rasConnected = 0x2000

type vpnEntry struct {
	model.VPNProfile
	book   string
	id     windows.GUID
	handle uintptr
}
type vpnResult struct {
	details model.VPNDetails
	entries []vpnEntry
}

func rasList[T any](proc *windows.LazyProc, entries bool) ([]T, error) {
	if proc.Find() != nil {
		return nil, fmt.Errorf("Windows RAS is unavailable")
	}
	var zero T
	size := uint32(unsafe.Sizeof(zero))
	for count := uint32(1); count <= 256; {
		buf := make([]T, count)
		*(*uint32)(unsafe.Pointer(&buf[0])) = size
		bytes, n := size*count, uint32(0)
		var rc uintptr
		if entries {
			rc, _, _ = proc.Call(0, 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&bytes)), uintptr(unsafe.Pointer(&n)))
		} else {
			rc, _, _ = proc.Call(uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&bytes)), uintptr(unsafe.Pointer(&n)))
		}
		runtime.KeepAlive(buf)
		if rc == rasBufferTooSmall && bytes > size*count {
			count = (bytes + size - 1) / size
			continue
		}
		if rc != 0 {
			return nil, fmt.Errorf("Windows RAS error %d", rc)
		}
		if n > count {
			return nil, fmt.Errorf("Invalid RAS response")
		}
		return buf[:n], nil
	}
	return nil, fmt.Errorf("Too many RAS profiles")
}
func rasVPNProperty(name, book string) (windows.GUID, bool) {
	if rasGetProperties.Find() != nil {
		return windows.GUID{}, false
	}
	n, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return windows.GUID{}, false
	}
	var b *uint16
	if book != "" {
		b, err = windows.UTF16PtrFromString(book)
		if err != nil {
			return windows.GUID{}, false
		}
	}
	size := uint32(unsafe.Sizeof(rasEntryProperties{}))
	for capBytes := size; capBytes <= 65536; {
		buf := make([]uint32, (capBytes+3)/4)
		buf[0] = size
		cb := uint32(len(buf) * 4)
		rc, _, _ := rasGetProperties.Call(uintptr(unsafe.Pointer(b)), uintptr(unsafe.Pointer(n)), uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&cb)), 0, 0)
		runtime.KeepAlive(n)
		runtime.KeepAlive(b)
		if rc == rasBufferTooSmall && cb > capBytes {
			clear(buf)
			capBytes = cb
			continue
		}
		if rc != 0 {
			clear(buf)
			return windows.GUID{}, false
		}
		p := (*rasEntryProperties)(unsafe.Pointer(&buf[0]))
		id, ok := p.ID, p.Type == 2 // RASET_Vpn; exclude dial-up entries.
		clear(buf)
		return id, ok
	}
	return windows.GUID{}, false
}
func vpnStatus(handle uintptr) (string, bool) {
	if rasGetStatus.Find() != nil {
		return "Status unavailable", false
	}
	st := rasStatus{Size: uint32(unsafe.Sizeof(rasStatus{}))}
	r, _, _ := rasGetStatus.Call(handle, uintptr(unsafe.Pointer(&st)))
	if r != 0 {
		return "Status unavailable", false
	}
	if st.State == rasConnected && st.Error == 0 {
		return "Connected", true
	}
	return "Connecting or disconnecting", false
}
func vpnSnapshot() vpnResult {
	profiles, err := rasList[rasEntryName](rasEnumEntries, true)
	if err != nil {
		return vpnResult{details: model.VPNDetails{Status: err.Error()}}
	}
	connections, err := rasList[rasConnection](rasEnumConnections, false)
	statusOK := err == nil
	result := vpnResult{}
	if err != nil {
		result.details.Status = "Connection status unavailable."
	}
	seen := map[string]bool{}
	for _, p := range profiles {
		name, book := windows.UTF16ToString(p.Name[:]), windows.UTF16ToString(p.Book[:])
		if name == "" {
			continue
		}
		id, isVPN := rasVPNProperty(name, book)
		if !isVPN {
			continue
		}
		key := fmt.Sprintf("%x", sha256.Sum256([]byte(strings.ToLower(book)+"\x00"+strings.ToLower(name))))
		if seen[key] {
			continue
		}
		seen[key] = true
		entry := vpnEntry{VPNProfile: model.VPNProfile{ID: key, Name: name, State: "Not connected", CanConnect: statusOK}, book: book, id: id}
		if !statusOK {
			entry.State = "Status unavailable"
		}
		matches := 0
		for _, con := range connections {
			if !strings.EqualFold(windows.UTF16ToString(con.DeviceType[:]), "vpn") {
				continue
			}
			sameID := id != (windows.GUID{}) && id == con.ID
			sameName := strings.EqualFold(name, windows.UTF16ToString(con.Name[:])) && strings.EqualFold(book, windows.UTF16ToString(con.Book[:]))
			if !sameID && !sameName {
				continue
			}
			matches++
			entry.State, entry.CanDisconnect = vpnStatus(con.Handle.value())
			entry.CanConnect = false
			entry.handle = con.Handle.value()
		}
		if matches > 1 {
			entry.State = "Multiple connections"
			entry.CanDisconnect = false
			entry.handle = 0
		}
		result.entries = append(result.entries, entry)
	}
	sort.SliceStable(result.entries, func(i, j int) bool {
		return strings.ToLower(result.entries[i].Name) < strings.ToLower(result.entries[j].Name)
	})
	for _, e := range result.entries {
		result.details.Profiles = append(result.details.Profiles, e.VPNProfile)
	}
	if len(result.entries) == 0 && result.details.Status == "" {
		result.details.Status = "No Windows VPN profiles found."
	}
	return result
}
func (h *host) requestVPN(id, action string) {
	if h.state.Devices.VPN.Busy {
		return
	}
	h.state.Devices.VPN.Busy = true
	h.state.Devices.VPN.Status = ""
	if h.vpnResult == nil {
		h.vpnResult = make(chan vpnResult, 1)
	}
	ch, hwnd := h.vpnResult, h.hwnd
	go func() {
		res := vpnSnapshot()
		if id != "" {
			status := "VPN profile no longer available."
			for _, e := range res.entries {
				if e.ID != id {
					continue
				}
				status = "Connection state changed; refresh and try again."
				switch {
				case action == "connect" && e.CanConnect:
					// The Windows dialog handles authentication, including MFA.
					// WinGo never reads, copies or logs credentials.
					if rasDialog.Find() != nil {
						status = "Open Windows VPN settings to connect."
						break
					}
					name, _ := windows.UTF16PtrFromString(e.Name)
					var book *uint16
					if e.book != "" {
						book, _ = windows.UTF16PtrFromString(e.book)
					}
					d := rasDialDialog{Size: uint32(unsafe.Sizeof(rasDialDialog{}))}
					r, _, _ := rasDialog.Call(uintptr(unsafe.Pointer(book)), uintptr(unsafe.Pointer(name)), 0, uintptr(unsafe.Pointer(&d)))
					runtime.KeepAlive(name)
					runtime.KeepAlive(book)
					status = ""
					if r == 0 && d.Error != 0 {
						status = fmt.Sprintf("Windows VPN error %d.", d.Error)
					}
				case action == "disconnect" && e.CanDisconnect && e.handle != 0:
					if rasHangUp.Find() != nil {
						status = "Open Windows VPN settings to disconnect."
						break
					}
					r, _, _ := rasHangUp.Call(e.handle)
					if r != 0 {
						status = fmt.Sprintf("Windows VPN error %d.", r)
						break
					}
					status = "Disconnecting…"
					// Do not claim the connection ended until observed.
					for i := 0; i < 10; i++ {
						time.Sleep(200 * time.Millisecond)
						state, known := vpnStatus(e.handle)
						if state != "Connected" && !known {
							break
						}
					}
					status = ""
				}
				break
			}
			res = vpnSnapshot()
			if status != "" {
				res.details.Status = status
			}
		}
		ch <- res
		pPostMessage.Call(hwnd, 0x802a, 0, 0)
	}()
}
func (h *host) finishVPN() {
	select {
	case r := <-h.vpnResult:
		h.state.Devices.VPN = r.details
	default:
	}
}
