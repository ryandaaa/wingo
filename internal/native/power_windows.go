//go:build windows

package native

import (
	"fmt"
	"runtime"
	"unsafe"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
)

// Follow WinRust/common/src/power_mode.rs. These exports are a compatibility
// interface, not a documented public Windows API. Resolve them lazily; leave
// the system unchanged on unavailable or unknown overlay values.
var powerDLL = windows.NewLazySystemDLL("powrprof.dll")
var (
	powerActual    = powerDLL.NewProc("PowerGetActualOverlayScheme")
	powerEffective = powerDLL.NewProc("PowerGetEffectiveOverlayScheme")
	powerSet       = powerDLL.NewProc("PowerSetActiveOverlayScheme")
)

func powerGUID(mode model.PowerMode) (windows.GUID, bool) {
	switch mode {
	case model.PowerBalanced:
		return windows.GUID{}, true
	case model.PowerEfficiency:
		return windows.GUID{Data1: 0x961cc777, Data2: 0x2547, Data3: 0x4f9d, Data4: [8]byte{0x81, 0x74, 0x7d, 0x86, 0x18, 0x1b, 0x8a, 0x7a}}, true
	case model.PowerPerformance:
		return windows.GUID{Data1: 0xded574b5, Data2: 0x45a0, Data3: 0x4f42, Data4: [8]byte{0x87, 0x37, 0x46, 0x34, 0x5c, 0x09, 0xc2, 0x38}}, true
	}
	return windows.GUID{}, false
}
func powerMode(g windows.GUID) model.PowerMode {
	for _, m := range model.PowerModes {
		want, _ := powerGUID(m)
		if want == g {
			return m
		}
	}
	if g == (windows.GUID{Data1: 0x3af9b8d9, Data2: 0x7c97, Data3: 0x431d, Data4: [8]byte{0xad, 0x78, 0x34, 0xa8, 0xbf, 0xea, 0x43, 0x9f}}) {
		return model.PowerBalanced
	}
	return ""
}
func readOverlay(p *windows.LazyProc) model.PowerMode {
	if p.Find() != nil {
		return ""
	}
	var g windows.GUID
	r, _, _ := p.Call(uintptr(unsafe.Pointer(&g)))
	runtime.KeepAlive(&g)
	if r != 0 {
		return ""
	}
	return powerMode(g)
}
func powerSnapshot() model.PowerDetails {
	p := model.PowerDetails{Chosen: readOverlay(powerActual), Effective: readOverlay(powerEffective)}
	p.CanChange = p.Chosen.Valid() && powerSet.Find() == nil
	return p
}
func (h *host) requestPowerMode(target model.PowerMode) {
	if h.state.Devices.Power.Busy {
		return
	}
	if target != "" && !target.Valid() {
		return
	}
	h.state.Devices.Power.Busy = true
	h.state.Devices.Power.Status = ""
	if h.powerResult == nil {
		h.powerResult = make(chan model.PowerDetails, 1)
	}
	ch, hwnd := h.powerResult, h.hwnd
	go func() {
		state := powerSnapshot()
		if target != "" {
			if !state.CanChange {
				state.Status = "Power mode is unavailable; open Windows settings."
			} else if state.Chosen != target {
				g, _ := powerGUID(target)
				r, _, _ := powerSet.Call(uintptr(unsafe.Pointer(&g)))
				runtime.KeepAlive(&g)
				state = powerSnapshot()
				if r != 0 {
					state.Status = fmt.Sprintf("Windows refused the change (%d).", r)
				} else if state.Chosen != target {
					state.Status = "Changed mode could not be verified."
				}
			}
		}
		ch <- state
		pPostMessage.Call(hwnd, 0x8029, 0, 0)
	}()
}
func (h *host) finishPowerMode() {
	select {
	case result := <-h.powerResult:
		h.state.Devices.Power = result
	default:
	}
}
