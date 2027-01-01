//go:build windows

package native

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
	"math"
	"strings"
	"time"
	"unsafe"
)

var pMonitorScale = windows.NewLazySystemDLL("shcore.dll").NewProc("GetScaleFactorForMonitor")

func monitorTopbarPixels(m uintptr) int32 {
	var factor uint32
	if m != 0 && pMonitorScale.Find() == nil {
		hr, _, _ := pMonitorScale.Call(m, uintptr(unsafe.Pointer(&factor)))
		if !failed(hr) && factor >= 100 && factor <= 500 {
			return int32(math.Round(model.TopBarHeight * float64(factor) / 100))
		}
	}
	return 0
}
func (h *host) topBarLayoutBounds(info monitorInfo) model.Bounds {
	area := asBounds(info.Work)
	if h.state.UsesTopBar() && !h.state.TopBarManuallyHidden {
		scale := h.frame.Scale
		if scale <= 0 {
			scale = 1
		}
		area = model.ReserveTopBar(asBounds(info.Monitor), area, int32(math.Round(model.TopBarHeight*scale)))
	}
	return area
}

type topBarWorkLease struct {
	Device                           string
	Handle                           uintptr
	TopBarPixels                     int32
	Monitor, Original, Base, Desired rect
	Valid                            bool
}

func newTopBarWorkLease(device string) topBarWorkLease {
	m, e := monitorByDevice(device)
	if e != nil {
		return topBarWorkLease{}
	}
	px := monitorTopbarPixels(m.Handle)
	if px == 0 {
		return topBarWorkLease{}
	}
	bars, e := verifiedStockTrayRects()
	if e != nil {
		return topBarWorkLease{}
	}
	plan, e := model.PlanShellWorkArea(model.BrutalMonitor{Device: m.Device, Primary: m.Info.Flags&1 != 0, Bounds: asBounds(m.Info.Monitor), Work: asBounds(m.Info.Work), TopBarPixels: px}, bars)
	if e != nil {
		return topBarWorkLease{}
	}
	return leaseFromPlan(m, px, plan)
}
func leaseFromPlan(m monitorChoice, px int32, plan model.ShellWorkAreaPlan) topBarWorkLease {
	return topBarWorkLease{Device: m.Device, Handle: m.Handle, TopBarPixels: px, Monitor: m.Info.Monitor, Original: rect{plan.Original.Left, plan.Original.Top, plan.Original.Right, plan.Original.Bottom}, Base: rect{plan.Base.Left, plan.Base.Top, plan.Base.Right, plan.Base.Bottom}, Desired: rect{plan.Desired.Left, plan.Desired.Top, plan.Desired.Right, plan.Desired.Bottom}, Valid: true}
}
func (l topBarWorkLease) apply(alwaysVisible bool) bool {
	if !l.Valid || !stockShellAbsent() {
		return false
	}
	m, e := monitorByDevice(l.Device)
	if e != nil || m.Info.Monitor != l.Monitor || m.Handle != l.Handle || monitorTopbarPixels(m.Handle) != l.TopBarPixels {
		return false
	}
	target := l.Base
	if alwaysVisible {
		target = l.Desired
	}
	if m.Info.Work == target {
		return true
	}
	if m.Info.Work != l.Original && m.Info.Work != l.Monitor && m.Info.Work != l.Base && m.Info.Work != l.Desired {
		return false
	}
	r := target
	// Session-only SPI_SETWORKAREA. No UPDATEINIFILE (registry/profile write).
	ok, _, _ := pMinimizedSPI.Call(0x2f, 0, uintptr(unsafe.Pointer(&r)), 0)
	if ok != 0 {
		pPostMessage.Call(0xffff, 0x001a, 0x2f, 0)
	}
	if ok == 0 {
		return false
	}
	actual, e := monitorByDevice(l.Device)
	return e == nil && actual.Info.Monitor == l.Monitor && actual.Handle == l.Handle && monitorTopbarPixels(actual.Handle) == l.TopBarPixels && actual.Info.Work == target
}
func (l topBarWorkLease) restore() {
	if !l.Valid {
		return
	}
	m, e := monitorByDevice(l.Device)
	if e != nil || m.Info.Monitor != l.Monitor || m.Handle != l.Handle || monitorTopbarPixels(m.Handle) != l.TopBarPixels || (m.Info.Work != l.Desired && m.Info.Work != l.Base) || m.Info.Work == l.Original {
		return
	}
	r := l.Original
	if ok, _, _ := pMinimizedSPI.Call(0x2f, 0, uintptr(unsafe.Pointer(&r)), 0); ok != 0 {
		pPostMessage.Call(0xffff, 0x001a, 0x2f, 0)
	}
}

func (l topBarWorkLease) matchesInitial(m monitorChoice) bool {
	return l.Valid && strings.EqualFold(l.Device, m.Device) && l.Handle == m.Handle && l.Monitor == m.Info.Monitor && l.Original == m.Info.Work && l.TopBarPixels == m.TopBarPixels
}

// Compare the exact pre-stop snapshot across independent processes. The
// monitor handle is validated separately within each process; the digest
// covers the device, geometry, scale and all three work-area targets.
func (l topBarWorkLease) fingerprint() string {
	if !l.Valid {
		return ""
	}
	return fmt.Sprintf("%x", sha256.Sum256([]byte(fmt.Sprintf("%s\x00%v\x00%d\x00%v\x00%v\x00%v", strings.ToLower(l.Device), l.Monitor, l.TopBarPixels, l.Original, l.Base, l.Desired))))
}
func (l topBarWorkLease) matches(alwaysVisible bool) bool {
	if !l.Valid {
		return false
	}
	m, e := monitorByDevice(l.Device)
	if e != nil || m.Handle != l.Handle || m.Info.Monitor != l.Monitor || monitorTopbarPixels(m.Handle) != l.TopBarPixels {
		return false
	}
	target := l.Base
	if alwaysVisible {
		target = l.Desired
	}
	return m.Info.Work == target
}

// Explorer can recompute the work area after restarting. Observe for a
// bounded time, never force old coordinates onto a changed display.
func (l topBarWorkLease) verifyRestored() error {
	if !l.Valid {
		return errors.New("original work area unavailable")
	}
	for until := time.Now().Add(3 * time.Second); time.Now().Before(until); {
		m, e := monitorByDevice(l.Device)
		if e != nil || m.Handle != l.Handle || m.Info.Monitor != l.Monitor || monitorTopbarPixels(m.Handle) != l.TopBarPixels {
			return errors.New("display configuration changed; original work area cannot be verified")
		}
		if m.Info.Work == l.Original {
			return nil
		}
		time.Sleep(200 * time.Millisecond)
	}
	return errors.New("Windows returned but original work area was not confirmed")
}
