//go:build windows

package native

import (
	"fmt"
	"runtime"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
	"sort"
	"strings"
	"syscall"
	"unsafe"
)

var pEnumDisplayMonitors = user32.NewProc("EnumDisplayMonitors")

type monitorChoice struct {
	Handle       uintptr
	Info         monitorInfo
	Device       string
	TopBarPixels int32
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
		*ctx = append(*ctx, monitorChoice{Handle: m, Info: info.Info, Device: windows.UTF16ToString(info.Device[:])})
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

// Enumerate exact monitor identity, bounds and scale using two independent
// count reads. No settings or desktop state is changed by this preflight.
func readBrutalDisplayTopology(requireWork bool) ([]monitorChoice, []model.BrutalMonitor, error) {
	count, _, _ := pSysMetric.Call(80)
	if count < 1 || count > 4 {
		return nil, nil, fmt.Errorf("unsupported active monitor count")
	}
	monitors := listMonitors()
	specs := make([]model.BrutalMonitor, 0, len(monitors))
	for i, m := range monitors {
		if m.Handle == 0 {
			return nil, nil, fmt.Errorf("monitor handle unavailable")
		}
		px := monitorTopbarPixels(m.Handle)
		monitors[i].TopBarPixels = px
		specs = append(specs, model.BrutalMonitor{Device: m.Device, Primary: m.Info.Flags&1 != 0, Bounds: asBounds(m.Info.Monitor), Work: asBounds(m.Info.Work), TopBarPixels: px})
	}
	again, _, _ := pSysMetric.Call(80)
	if again != count {
		return nil, nil, fmt.Errorf("monitor count changed during preflight")
	}
	plan, e := model.PlanBrutalMonitorTopology(specs, int(count), requireWork)
	if e != nil {
		return nil, nil, e
	}
	return monitors, plan, nil
}

// Temporary Brutal still supports exactly one primary display. The wider
// topology planner is foundation only; no uncovered display is allowed.
func brutalDisplaySnapshot(expected string) (monitorChoice, bool) {
	monitors, plan, e := readBrutalDisplayTopology(true)
	if e != nil || len(plan) != 1 || !plan[0].Primary || expected != "" && !strings.EqualFold(expected, plan[0].Device) {
		return monitorChoice{}, false
	}
	return monitors[0], true
}
func sameBrutalDisplay(initial monitorChoice) bool {
	return sameBrutalDisplays([]monitorChoice{initial})
}
func sameBrutalDisplays(initial []monitorChoice) bool {
	monitors, plan, e := readBrutalDisplayTopology(false)
	if e != nil || len(plan) != len(initial) || len(initial) < 1 {
		return false
	}
	specs := make([]model.BrutalMonitor, 0, len(initial))
	for _, prior := range initial {
		found := false
		for _, live := range monitors {
			if strings.EqualFold(live.Device, prior.Device) && live.Handle == prior.Handle {
				found = true
				break
			}
		}
		if !found {
			return false
		}
		specs = append(specs, model.BrutalMonitor{Device: prior.Device, Primary: prior.Info.Flags&1 != 0, Bounds: asBounds(prior.Info.Monitor), Work: asBounds(prior.Info.Work), TopBarPixels: prior.TopBarPixels})
	}
	return model.SameBrutalMonitorTopology(specs, plan)
}

// CheckBrutalDisplayTopology only reads display/stock shell geometry.
// The process-local DPI awareness avoids virtualized coordinates; it is not
// a Windows display setting or an install operation.
func CheckBrutalDisplayTopology() error {
	if pDPIAwareness.Find() == nil {
		pDPIAwareness.Call(^uintptr(3))
	}
	monitors, plan, e := readBrutalDisplayTopology(true)
	var report strings.Builder
	report.WriteString("Read-only display check. No shell or work-area changes.\r\n\r\n")
	if e != nil {
		fmt.Fprintf(&report, "Not ready: %v", e)
	} else {
		fmt.Fprintf(&report, "Active displays: %d\r\n", len(plan))
		for _, m := range plan {
			role := "Secondary"
			if m.Primary {
				role = "Primary"
			}
			fmt.Fprintf(&report, "\r\n%s %dx%d (%s)\r\nTop bar: %d physical pixels\r\nWork area: %d, %d to %d, %d\r\n", role, m.Bounds.Right-m.Bounds.Left, m.Bounds.Bottom-m.Bounds.Top, m.Device, m.TopBarPixels, m.Work.Left, m.Work.Top, m.Work.Right, m.Work.Bottom)
		}
		if len(plan) != 1 {
			report.WriteString("\r\nUse normal All Displays Overlay. All-display Guarded Brutal is separate and experimental; its physical multi-display recovery is unverified.")
		} else if _, _, e := requireStockExplorer(); e != nil {
			report.WriteString("\r\nStock Explorer not verified. Current geometry only; run this check from restored Windows before trying Brutal.")
		} else if lease := newTopBarWorkLease(plan[0].Device); !lease.matchesInitial(monitors[0]) {
			report.WriteString("\r\nNot ready: original work area changed or could not be verified.")
		} else {
			fmt.Fprintf(&report, "\r\nPlanned temporary work area: %d, %d to %d, %d\r\nDisplay preflight ready. This does not certify physical shell recovery.", lease.Desired.L, lease.Desired.T, lease.Desired.R, lease.Desired.B)
		}
	}
	title, _ := windows.UTF16PtrFromString("WinGo display check")
	body, e := windows.UTF16PtrFromString(report.String())
	if e != nil {
		return e
	}
	brutalMessageBox.Call(0, uintptr(unsafe.Pointer(body)), uintptr(unsafe.Pointer(title)), 0x40)
	runtime.KeepAlive(title)
	runtime.KeepAlive(body)
	return nil
}
