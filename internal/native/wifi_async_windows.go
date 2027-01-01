//go:build windows

package native

import (
	"github.com/ryandaaa/wingo/internal/model"
	"time"
)

var pPostMessage = user32.NewProc("PostMessageW")

type wifiResult struct {
	available, connected bool
	networks             []model.WiFiNetwork
	status               string
	full                 bool
}

func (h *host) requestWiFi(full bool) { h.requestWiFiMode(full, false) }
func (h *host) requestWiFiMode(full, scan bool) {
	if h.wifiBusy {
		if scan {
			h.wifiScanPending = true
		}
		if full {
			h.wifiFullPending = true
		}
		return
	}
	h.wifiBusy = true
	if h.wifiResult == nil {
		h.wifiResult = make(chan wifiResult, 1)
	}
	ch, hwnd := h.wifiResult, h.hwnd
	go func() {
		scanMsg := ""
		if scan {
			scanMsg = wlanRequestScan()
			if scanMsg == "" {
				time.Sleep(4 * time.Second)
			}
		}
		a, c, n, s := wlanSnapshot(full)
		if scanMsg != "" {
			s = scanMsg
		} else if scan && s == "" {
			s = "Network list refreshed"
		}
		ch <- wifiResult{a, c, n, s, full}
		pPostMessage.Call(hwnd, 0x8011, 0, 0)
	}()
}
func (h *host) applyWiFi() {
	select {
	case r := <-h.wifiResult:
		h.wifiBusy = false
		h.state.Devices.WiFiAvailable = r.available
		h.state.Devices.WiFiConnected = r.connected
		if r.full {
			h.state.Devices.WiFiNetworks = r.networks
			if !h.state.Devices.WiFiChanging {
				h.state.Devices.WiFiStatus = r.status
			}
		}
		if h.wifiScanPending {
			h.wifiScanPending = false
			h.wifiFullPending = false
			h.requestWiFiMode(true, true)
			return
		}
		if h.wifiFullPending {
			h.wifiFullPending = false
			if !r.full {
				h.requestWiFi(true)
			}
		}
	default:
	}
}
