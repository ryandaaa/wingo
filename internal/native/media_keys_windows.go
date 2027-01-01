//go:build windows

package native

import "time"

func (h *host) mediaVolumeKey(direction int) {
	value, muted, ok := h.audio.read()
	if !ok {
		h.state.Status = "Audio endpoint unavailable"
		h.redraw(h.hwnd)
		return
	}
	if direction == 0 {
		ok = h.audio.mute(!muted)
	} else {
		ok = h.audio.set(max(0, min(100, value+direction*2)))
		if ok && muted && direction > 0 {
			ok = h.audio.mute(false)
		}
	}
	if !ok {
		h.state.Status = "Could not change volume"
		h.redraw(h.hwnd)
		return
	}
	value, muted, ok = h.audio.read()
	if !ok {
		h.state.Status = "Volume readback unavailable"
		h.redraw(h.hwnd)
		return
	}
	h.state.Devices.Volume = value
	h.state.Devices.Muted = muted
	h.state.Devices.AudioAvailable = true
	h.showMediaIndicator("Volume", value, muted)
	h.redraw(h.hwnd)
}
func (h *host) showMediaIndicator(name string, value int, muted bool) {
	h.state.MediaIndicator = name
	h.state.MediaIndicatorValue = max(0, min(100, value))
	h.state.MediaIndicatorMuted = muted
	h.mediaIndicatorUntil = time.Now().Add(1400 * time.Millisecond)
	pSetTimer.Call(h.hwnd, 22, 100, 0)
}
func (h *host) tickMediaIndicator() {
	if time.Now().Before(h.mediaIndicatorUntil) {
		return
	}
	pKillTimer.Call(h.hwnd, 22)
	h.state.MediaIndicator = ""
	h.redraw(h.hwnd)
}
