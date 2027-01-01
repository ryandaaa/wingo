//go:build windows

package native

import (
	"fmt"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
	"sort"
	"strings"
	"syscall"
	"unsafe"
)

var pEnumDisplayMonitors = user32.NewProc("EnumDisplayMonitors")

type monitorChoice struct {
	Handle uintptr
	Info   monitorInfo
	Device string
}

var monitorContexts callbackRegistry[[]monitorChoice]
var monitorCallback = syscall.NewCallback(func(m, dc, r, data uintptr) uintptr {
	ctx, ok := monitorContexts.get(data)
	if !ok {
		return 0
	}
	info := monitorInfoEx{}
	info.Info.Size = uint32(unsafe.Sizeof(info))
	if ok, _, _ := pMonitorInfo.Call(m, uintptr(unsafe.Pointer(&info))); ok != 0 {
		*ctx = append(*ctx, monitorChoice{m, info.Info, windows.UTF16ToString(info.Device[:])})
	}
	return 1
})

func listMonitors() []monitorChoice {
	var r []monitorChoice
	token := monitorContexts.add(&r)
	defer monitorContexts.remove(token)
	pEnumDisplayMonitors.Call(0, 0, monitorCallback, token)
	sort.SliceStable(r, func(i, j int) bool {
		a, b := r[i].Info, r[j].Info
		if a.Flags&1 != b.Flags&1 {
			return a.Flags&1 > b.Flags&1
		}
		if a.Monitor.L != b.Monitor.L {
			return a.Monitor.L < b.Monitor.L
		}
		return a.Monitor.T < b.Monitor.T
	})
	return r
}
func selectMonitor(index int) (monitorChoice, error) {
	all := listMonitors()
	if index < 0 || index >= len(all) {
		return monitorChoice{}, fmt.Errorf("monitor %d unavailable (%d active monitors)", index, len(all))
	}
	return all[index], nil
}
func monitorByDevice(device string) (monitorChoice, error) {
	for _, m := range listMonitors() {
		if device != "" && strings.EqualFold(m.Device, device) {
			return m, nil
		}
	}
	return monitorChoice{}, fmt.Errorf("selected monitor no longer available")
}
func windowMonitorDevice(hwnd uintptr) string {
	m, _, _ := pMonitorFromWindow.Call(hwnd, 2)
	if m == 0 {
		return ""
	}
	info := monitorInfoEx{}
	info.Info.Size = uint32(unsafe.Sizeof(info))
	if ok, _, _ := pMonitorInfo.Call(m, uintptr(unsafe.Pointer(&info))); ok == 0 {
		return ""
	}
	return windows.UTF16ToString(info.Device[:])
}
func (h *host) dockArea() (monitorInfo, error) {
	if h.dockMonitor.Handle != 0 {
		ex := monitorInfoEx{}
		ex.Info.Size = uint32(unsafe.Sizeof(ex))
		if ok, _, _ := pMonitorInfo.Call(h.dockMonitor.Handle, uintptr(unsafe.Pointer(&ex))); ok != 0 && strings.EqualFold(windows.UTF16ToString(ex.Device[:]), h.dockMonitor.Device) {
			info := ex.Info
			if h.state.BrutalActive || (h.state.IndependentDesktop() && h.brutalIsArmed() && stockShellAbsent()) {
				info.Work = info.Monitor
			}
			return info, nil
		}
	}
	for _, m := range listMonitors() {
		if strings.EqualFold(m.Device, h.dockMonitor.Device) {
			h.dockMonitor = m
			info := m.Info
			if h.state.BrutalActive || (h.state.IndependentDesktop() && h.brutalIsArmed() && stockShellAbsent()) {
				info.Work = info.Monitor
			}
			return info, nil
		}
	}
	return monitorInfo{}, fmt.Errorf("selected monitor is no longer connected; reopen WinGo dock")
}

// Never stop the single stock Explorer shell while active displays would
// be left uncovered. Cross-check the monitor count independently.
func brutalDisplaySnapshot(expected string) (monitorChoice, bool) {
	count, _, _ := pSysMetric.Call(80) // SM_CMONITORS
	if count != 1 {
		return monitorChoice{}, false
	}
	monitors := listMonitors()
	displays := make([]model.OverlayDisplay, 0, len(monitors))
	for _, m := range monitors {
		displays = append(displays, model.OverlayDisplay{Device: m.Device, Primary: m.Info.Flags&1 != 0})
	}
	if !model.SingleBrutalDisplay(displays, int(count), expected) {
		return monitorChoice{}, false
	}
	m := monitors[0]
	again, _, _ := pSysMetric.Call(80)
	b := m.Info.Monitor
	return m, again == 1 && m.Handle != 0 && b.R > b.L && b.B > b.T
}

func sameBrutalDisplay(initial monitorChoice) bool {
	m, ok := brutalDisplaySnapshot(initial.Device)
	return ok && m.Info.Monitor == initial.Info.Monitor
}
