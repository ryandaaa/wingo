//go:build windows

package native

import (
	"github.com/ryandaaa/wingo/internal/model"
	"time"
)

type mediaPending struct {
	action   string
	expected model.MediaSession
}

func (h *host) requestMedia(action string) {
	expected := h.state.Devices.Media
	if action != "" && (!expected.Can(action) || expected.Busy) {
		return
	}
	if h.mediaBusy {
		if action != "" && h.mediaQueued == nil {
			// A slow read must not erase a user's click. Queue one exact
			// command, then revalidate the currently reported media target.
			h.mediaQueued = &mediaPending{action, expected}
			h.state.Devices.Media.Busy = true
			h.state.Devices.Media.Status = "Waiting for player"
		}
		return
	}
	h.startMedia(action, expected)
}
func (h *host) startMedia(action string, expected model.MediaSession) {
	h.mediaBusy = true
	if action != "" {
		h.state.Devices.Media.Busy = true
		h.state.Devices.Media.Status = "Updating player"
	} else if !expected.Active && expected.Status == "" {
		h.state.Devices.Media.Status = "Reading media session…"
	}
	if h.mediaResults == nil {
		h.mediaResults = make(chan model.MediaSession, 1)
	}
	ch, hwnd := h.mediaResults, h.hwnd
	go func() { ch <- readOrChangeMedia(action, expected); pPostMessage.Call(hwnd, 0x802c, 0, 0) }()
}
func (h *host) finishMedia() {
	select {
	case r := <-h.mediaResults:
		h.mediaBusy = false
		h.state.Devices.Media = r
		h.mediaLastRead = time.Now()
		queued := h.mediaQueued
		h.mediaQueued = nil
		if queued != nil {
			if r.MatchesCommand(queued.expected, queued.action) {
				h.startMedia(queued.action, queued.expected)
			} else {
				h.state.Devices.Media.Status = "Media session changed; try again"
			}
		}
	default:
	}
}
