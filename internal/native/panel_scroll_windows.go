//go:build windows

package native

import (
	"github.com/ryandaaa/wingo/internal/model"
	"time"
)

type panelScrollDrag struct {
	Active       bool
	Panel        string
	Track, Thumb model.Rect
	Offset       float64
	Limit        int
}

func (h *host) beginPanelScrollbar(x, y float64) bool {
	action := h.frame.HitAt(x, y)
	if action != "panel-scroll:track" && action != "panel-scroll:thumb" {
		return false
	}
	if !h.state.IsSearchPanel() {
		return false
	}
	d := panelScrollDrag{Active: true, Panel: h.state.Panel}
	for _, hit := range h.frame.Hits {
		switch hit.Action {
		case "panel-scroll:track":
			d.Track = hit.Rect
		case "panel-scroll:thumb":
			d.Thumb = hit.Rect
		}
	}
	for _, r := range h.frame.Scrolls {
		if r.Path == "@panel" || r.Path == "@all-apps" {
			d.Limit = r.Limit
			break
		}
	}
	if d.Track.H <= d.Thumb.H || d.Limit <= 0 {
		return false
	}
	d.Offset = d.Thumb.H / 2
	if action == "panel-scroll:thumb" {
		d.Offset = y/h.frame.Scale - d.Thumb.Y
	}
	h.cancelPixelScroll()
	h.panelScrollDrag = d
	pCapture.Call(h.hwnd)
	h.updatePanelScrollbar(y)
	return true
}
func (h *host) updatePanelScrollbar(y float64) bool {
	d := h.panelScrollDrag
	if !d.Active {
		return false
	}
	if h.state.Panel != d.Panel {
		h.cancelPanelScrollbar()
		pReleaseCapture.Call()
		return true
	}
	h.state.PanelScroll = model.PanelScrollbarIndex(d.Track, d.Thumb, y/h.frame.Scale, d.Offset, d.Limit)
	h.showPanelScrollIndicator()
	h.redraw(h.hwnd)
	return true
}
func (h *host) endPanelScrollbar(y float64) bool {
	if !h.panelScrollDrag.Active {
		return false
	}
	h.updatePanelScrollbar(y)
	h.panelScrollDrag = panelScrollDrag{}
	pReleaseCapture.Call()
	h.showPanelScrollIndicator()
	h.redraw(h.hwnd)
	return true
}
func (h *host) cancelPanelScrollbar() {
	if h.panelScrollDrag.Active {
		h.panelScrollDrag = panelScrollDrag{}
		h.showPanelScrollIndicator()
	}
}
func (h *host) showPanelScrollIndicator() {
	if !h.state.IsSearchPanel() {
		return
	}
	h.state.PanelScrollIndicator = true
	h.panelScrollUntil = time.Now().Add(700 * time.Millisecond)
	pSetTimer.Call(h.hwnd, 25, 100, 0)
}
func (h *host) tickPanelScrollIndicator() {
	if h.panelScrollDrag.Active || time.Now().Before(h.panelScrollUntil) {
		return
	}
	pKillTimer.Call(h.hwnd, 25)
	if h.state.PanelScrollIndicator {
		h.state.PanelScrollIndicator = false
		h.redraw(h.hwnd)
	}
}
