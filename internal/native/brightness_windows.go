//go:build windows

package native

import (
	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
	"time"
	"unsafe"
)

var dxva2 = windows.NewLazySystemDLL("dxva2.dll")
var (
	pMonitorFromWindow    = user32.NewProc("MonitorFromWindow")
	pMonitorCount         = dxva2.NewProc("GetNumberOfPhysicalMonitorsFromHMONITOR")
	pGetPhysicalMonitors  = dxva2.NewProc("GetPhysicalMonitorsFromHMONITOR")
	pDestroyMonitors      = dxva2.NewProc("DestroyPhysicalMonitors")
	pGetMonitorBrightness = dxva2.NewProc("GetMonitorBrightness")
	pSetMonitorBrightness = dxva2.NewProc("SetMonitorBrightness")
)

type physicalMonitor struct {
	Handle      uintptr
	Description [128]uint16
}
type brightnessResult struct {
	value                         int
	available                     bool
	written, confirmed, requested bool
	target                        int
}

func monitorBrightness(hwnd uintptr, set *int) brightnessResult {
	m, _, _ := pMonitorFromWindow.Call(hwnd, 2)
	if m == 0 {
		return brightnessResult{}
	}
	internal, known := internalMonitor(m)
	monitorsCount, _, _ := pSysMetric.Call(80)
	if internal || (!known && monitorsCount == 1) {
		if result := lcdBrightness(set); result.available {
			return result
		}
	}
	if pMonitorCount.Find() != nil {
		return brightnessResult{}
	}
	var count uint32
	if r, _, _ := pMonitorCount.Call(m, uintptr(unsafe.Pointer(&count))); r == 0 || count == 0 || count > 16 {
		return brightnessResult{}
	}
	monitors := make([]physicalMonitor, count)
	if r, _, _ := pGetPhysicalMonitors.Call(m, uintptr(count), uintptr(unsafe.Pointer(&monitors[0]))); r == 0 {
		return brightnessResult{}
	}
	defer pDestroyMonitors.Call(uintptr(count), uintptr(unsafe.Pointer(&monitors[0])))
	var low, now, high uint32
	for _, v := range monitors {
		if r, _, _ := pGetMonitorBrightness.Call(v.Handle, uintptr(unsafe.Pointer(&low)), uintptr(unsafe.Pointer(&now)), uintptr(unsafe.Pointer(&high))); r == 0 || high <= low {
			continue
		}
		before, beforeOK := model.DDCPercent(low, now, high)
		if set == nil {
			return brightnessResult{value: before, available: beforeOK, confirmed: beforeOK}
		}
		val, _ := model.DDCRaw(low, high, *set)
		if r, _, _ := pSetMonitorBrightness.Call(v.Handle, uintptr(val)); r == 0 {
			return brightnessResult{value: before, available: beforeOK, confirmed: beforeOK}
		}
		read := func() (int, bool) {
			if r, _, _ := pGetMonitorBrightness.Call(v.Handle, uintptr(unsafe.Pointer(&low)), uintptr(unsafe.Pointer(&now)), uintptr(unsafe.Pointer(&high))); r == 0 {
				return 0, false
			}
			return model.DDCPercent(low, now, high)
		}
		value, confirmed := model.BrightnessReadback(before, beforeOK, *set, read, time.Sleep)
		return brightnessResult{value: value, available: true, written: true, confirmed: confirmed}
	}
	return brightnessResult{}
}
func (h *host) requestBrightness(set *int) {
	if set != nil {
		v := max(0, min(100, *set))
		set = &v
		h.state.Devices.BrightnessChanging = true
		h.state.Devices.BrightnessTarget = v
	}
	if h.brightBusy {
		if set != nil {
			h.brightnessPending = set
		}
		return
	}
	h.brightBusy = true
	if h.brightResult == nil {
		h.brightResult = make(chan brightnessResult, 1)
	}
	ch, hwnd := h.brightResult, h.hwnd
	go func() {
		result := monitorBrightness(hwnd, set)
		if set != nil {
			result.requested = true
			result.target = *set
		}
		ch <- result
		pPostMessage.Call(hwnd, 0x8015, 0, 0)
	}()
}
func (h *host) applyBrightness() {
	select {
	case r := <-h.brightResult:
		h.brightBusy = false
		d := &h.state.Devices
		if !r.requested && r.available && d.BrightnessAvailable && r.value != d.Brightness && h.state.OverlayBrutal && h.state.IndependentDock() && h.state.Panel != "Quick" && !d.BrightnessChanging {
			h.showMediaIndicator("Brightness", r.value, false)
		}
		if r.requested {
			if r.written {
				d.BrightnessAvailable = true
				d.Brightness = r.value
				d.BrightnessUnconfirmed = !r.confirmed
				if !r.confirmed && h.brightnessPending == nil {
					h.state.Status = "Brightness accepted; device readback delayed"
				}
			} else {
				if r.available {
					d.Brightness = r.value
					d.BrightnessAvailable = true
					d.BrightnessUnconfirmed = false
				}
				if h.brightnessPending == nil {
					h.state.Status = "Could not change brightness"
				}
			}
		} else {
			if r.available {
				d.Brightness = r.value
				d.BrightnessAvailable = true
				d.BrightnessUnconfirmed = false
			} else if h.brightnessPending == nil {
				d.BrightnessAvailable = false
			}
		}
		if h.brightnessPending != nil {
			p := h.brightnessPending
			h.brightnessPending = nil
			h.requestBrightness(p)
		} else {
			d.BrightnessChanging = false
		}
	default:
	}
}
