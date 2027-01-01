//go:build windows

package native

import (
	"github.com/ryandaaa/wingo/internal/model"
	"strings"
	"time"
)

func (h *host) syncStatusToast() {
	if h.smoke != nil || h.hwnd == 0 {
		return
	}
	if h.state.Status == "" {
		h.toastClock = model.ToastClock{}
		h.state.ToastTimed = false
		h.state.ToastFraction = 0
		if h.toastTimer {
			pKillTimer.Call(h.hwnd, 24)
			h.toastTimer = false
		}
		return
	}
	if h.toastClock.Observe(time.Now(), h.state.Status, h.statusToastPaused()) {
		h.state.Status = ""
		h.toastClock = model.ToastClock{}
		h.state.ToastTimed = false
		h.state.ToastFraction = 0
		if h.toastTimer {
			pKillTimer.Call(h.hwnd, 24)
			h.toastTimer = false
		}
		return
	}
	h.state.ToastTimed = !h.statusToastPersistent()
	h.state.ToastFraction = h.toastClock.Fraction()
	if !h.toastTimer {
		if n, _, _ := pSetTimer.Call(h.hwnd, 24, 60, 0); n != 0 {
			h.toastTimer = true
		}
	}
}
func (h *host) statusToastPaused() bool {
	return h.statusToastPersistent() || strings.HasPrefix(h.state.Hover, "toast:")
}
func (h *host) statusToastPersistent() bool {
	return h.state.Packing || h.state.FileJob.Active || h.liveFileBusy || h.importBusy || h.recycleRestoreBusy || h.ejectRequestBusy || model.PersistentStatusToast(h.state.Status)
}
func (h *host) tickStatusToast() {
	before := h.state.Status
	prior := h.state.ToastFraction
	h.syncStatusToast()
	if before != h.state.Status || (h.state.ToastTimed && prior != h.state.ToastFraction) {
		h.redraw(h.hwnd)
	}
}
