//go:build windows

package native

import "time"

// Read cached WLAN networks and known Bluetooth devices when the panel
// opens, not only on a click into its subpanel. No active discovery.
func (h *host) syncQuickConnectivity(periodic bool) {
	if h.smoke != nil || !h.state.NativeMode || h.hwnd == 0 {
		return
	}
	p := h.state.Panel
	if p != "Quick" && p != "Bluetooth" && p != "Wi-Fi" {
		h.connectivityPanel = ""
		return
	}
	changed := p != h.connectivityPanel
	if !changed && (!periodic || time.Since(h.connectivityLast) < 4*time.Second) {
		return
	}
	h.connectivityPanel = p
	h.connectivityLast = time.Now()
	if p == "Quick" || p == "Wi-Fi" {
		h.requestWiFi(true)
	}
	if p == "Quick" || p == "Bluetooth" {
		h.requestBluetooth()
	}
}
