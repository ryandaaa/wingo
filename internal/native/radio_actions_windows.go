//go:build windows

package native

import (
	"errors"
	"github.com/ryandaaa/wingo/internal/model"
	"time"
)

var errRadio = errors.New("WinRT radio list unavailable")

func (h *host) requestRadios(kind int32, on bool) {
	if h.state.Devices.Radios.Busy {
		return
	}
	h.state.Devices.Radios.Busy = true
	h.state.Devices.Radios.Status = ""
	if h.radioResults == nil {
		h.radioResults = make(chan model.RadioDetails, 1)
	}
	ch, hwnd := h.radioResults, h.hwnd
	go func() { ch <- readOrChangeRadios(kind, on); pPostMessage.Call(hwnd, 0x802b, 0, 0) }()
}
func (h *host) finishRadios() {
	select {
	case r := <-h.radioResults:
		h.state.Devices.Radios = r
		h.radioLastRead = time.Now()
		if h.state.Panel == "Wi-Fi" || h.state.Panel == "Quick" {
			h.requestWiFi(true)
		}
		if h.state.Panel == "Bluetooth" || h.state.Panel == "Quick" {
			h.requestBluetooth()
		}
	default:
	}
}
