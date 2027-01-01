//go:build windows

package native

import (
	"fmt"
	"strings"
	"unsafe"
)

// This is the Windows status read already used by the quick settings. Low
// battery notices reuse the existing timed toast only in the verified
// temporary shell mode. No power setting or threshold in Windows is changed.
func (h *host) refreshBatteryStatus() {
	var p powerStatus
	ok, _, _ := pGetPower.Call(uintptr(unsafe.Pointer(&p)))
	d := &h.state.Devices
	d.BatterySaver = p.SystemStatus == 1
	d.Battery = int(p.Percent)
	d.Charging = p.AC == 1
	d.Available = ok != 0 && p.Percent <= 100 && p.BatteryFlag&128 == 0
	if h.smoke != nil || !h.state.IndependentDock() || !h.state.OverlayBrutal {
		return
	}
	active := h.state.BrutalActive && stockShellAbsent()
	if d.Available && p.AC == 1 && (strings.HasPrefix(h.state.Status, "Battery low:") || strings.HasPrefix(h.state.Status, "Battery critical:")) {
		h.state.Status = ""
	}
	canShow := h.state.Status == "" || p.Percent <= 10 && !h.statusToastPersistent()
	if h.layerHidden {
		canShow = false
	}
	level := h.batteryNotice.Observe(int(p.Percent), int(p.AC), d.Available, active, canShow)
	if level == 15 {
		h.state.Status = fmt.Sprintf("Battery low: %d%%. Connect your charger.", p.Percent)
	} else if level == 10 {
		h.state.Status = fmt.Sprintf("Battery critical: %d%%. Connect your charger.", p.Percent)
	}
}
