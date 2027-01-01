//go:build windows

package native

import "github.com/ryandaaa/wingo/internal/model"

func (h *host) requestAudioDetails() {
	if h.audioDetailsBusy {
		return
	}
	h.audioDetailsBusy = true
	if h.audioDetailsResult == nil {
		h.audioDetailsResult = make(chan model.AudioDetails, 1)
	}
	ch, hwnd := h.audioDetailsResult, h.hwnd
	go func() { ch <- readAudioDetails(); pPostMessage.Call(hwnd, 0x8022, 0, 0) }()
}
func (h *host) finishAudioDetails() {
	select {
	case d := <-h.audioDetailsResult:
		h.audioDetailsBusy = false
		h.state.Devices.AudioDetails = d
		if h.slider.Active {
			h.setSliderPreview(h.slider.Value)
		}
	default:
	}
}
