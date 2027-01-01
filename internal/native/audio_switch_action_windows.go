//go:build windows

package native

import (
	"encoding/base64"
	"strings"
)

type audioSwitchResult struct{ message string }

func (h *host) audioSwitchAction(a string) bool {
	token, ok := strings.CutPrefix(a, "audio:default:")
	if !ok {
		return false
	}
	if h.state.Devices.AudioChanging {
		return true
	}
	raw, e := base64.RawURLEncoding.DecodeString(token)
	if e != nil {
		return true
	}
	for _, d := range h.state.Devices.AudioDetails.Outputs {
		if d.ID == string(raw) {
			h.state.Devices.AudioChanging = true
			h.state.Devices.AudioTarget = d.ID
			if h.audioSwitchResults == nil {
				h.audioSwitchResults = make(chan audioSwitchResult, 1)
			}
			ch, hwnd := h.audioSwitchResults, h.hwnd
			go func() {
				if e := switchAudioOutput(d.ID); e != nil {
					ch <- audioSwitchResult{e.Error()}
				} else {
					ch <- audioSwitchResult{"Default output switched to " + d.Name}
				}
				pPostMessage.Call(hwnd, 0x8028, 0, 0)
			}()
			return true
		}
	}
	return true
}
func (h *host) finishAudioSwitch() {
	select {
	case r := <-h.audioSwitchResults:
		h.state.Devices.AudioChanging = false
		h.state.Devices.AudioTarget = ""
		h.state.Status = r.message
		h.requestAudioDetails()
		h.refreshDevice()
	default:
	}
}
