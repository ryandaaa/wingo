//go:build windows

package native

import (
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
	"sort"
	"unsafe"
)

var bluetoothDLL = windows.NewLazySystemDLL("bthprops.cpl")
var (
	pBTFirst = bluetoothDLL.NewProc("BluetoothFindFirstDevice")
	pBTNext  = bluetoothDLL.NewProc("BluetoothFindNextDevice")
	pBTClose = bluetoothDLL.NewProc("BluetoothFindDeviceClose")
)

type btSearch struct {
	Size, Authenticated, Remembered, Unknown, Connected, Inquiry uint32
	Timeout                                                      byte
	Radio                                                        uintptr
}
type btInfo struct {
	Size                                        uint32
	Address                                     uint64
	Class, Connected, Remembered, Authenticated uint32
	LastSeen, LastUsed                          windows.Systemtime
	Name                                        [248]uint16
}
type btResult struct {
	devices []model.BluetoothDevice
	status  string
}

func bluetoothSnapshot() btResult {
	if pBTFirst.Find() != nil {
		return btResult{status: "Bluetooth API unavailable"}
	}
	// Enumerate previously known devices. Never trigger a discovery scan silently.
	params := btSearch{Size: uint32(unsafe.Sizeof(btSearch{})), Authenticated: 1, Remembered: 1, Connected: 1}
	info := btInfo{Size: uint32(unsafe.Sizeof(btInfo{}))}
	h, _, err := pBTFirst.Call(uintptr(unsafe.Pointer(&params)), uintptr(unsafe.Pointer(&info)))
	if h == 0 {
		if eno, ok := err.(windows.Errno); ok && eno == 259 {
			return btResult{status: "No paired Bluetooth devices"}
		}
		return btResult{status: fmt.Sprintf("Bluetooth device list unavailable (%v)", err)}
	}
	defer pBTClose.Call(h)
	var list []model.BluetoothDevice
	for i := 0; i < 256; i++ {
		name := windows.UTF16ToString(info.Name[:])
		if name != "" {
			list = append(list, model.BluetoothDevice{Name: name, Connected: info.Connected != 0, Paired: info.Authenticated != 0 || info.Remembered != 0})
		}
		info.Size = uint32(unsafe.Sizeof(info))
		if r, _, _ := pBTNext.Call(h, uintptr(unsafe.Pointer(&info))); r == 0 {
			break
		}
	}
	sort.SliceStable(list, func(i, j int) bool {
		if list[i].Connected != list[j].Connected {
			return list[i].Connected
		}
		return list[i].Name < list[j].Name
	})
	return btResult{devices: list}
}
func (h *host) requestBluetooth() {
	if h.btBusy {
		return
	}
	h.btBusy = true
	h.state.Devices.BluetoothStatus = "Reading paired devices…"
	if h.btResult == nil {
		h.btResult = make(chan btResult, 1)
	}
	ch, hwnd := h.btResult, h.hwnd
	go func() { ch <- bluetoothSnapshot(); pPostMessage.Call(hwnd, 0x8014, 0, 0) }()
}
func (h *host) applyBluetooth() {
	select {
	case r := <-h.btResult:
		h.btBusy = false
		h.state.Devices.BluetoothDevices = r.devices
		h.state.Devices.BluetoothStatus = r.status
	default:
	}
}
