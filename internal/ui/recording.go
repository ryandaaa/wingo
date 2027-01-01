package ui

import (
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
)

func (c *canvas) recordAudioChoice(q model.Rect, label, action string, on bool) {
	c.rr(q.X, q.Y, q.W, q.H, 18, c.p.Soft)
	c.opticalText(c.ellipsis(label, q.W-73, 13, 550), q.X+13, q.Y+q.H/2, 13, 550, c.p.Ink)
	c.switchAt(q.Right()-59, q.Y+(q.H-32)/2, action, on)
	c.hit(q, action, label)
}

func (c *canvas) recordSetup(area model.Rect) {
	rec := &c.s.Capture.Recording
	w := min(600., area.W-30)
	h := 184.
	x, y := area.X+(area.W-w)/2, area.Y+(area.H-h)/2
	c.rr(x, y, w, h, 23, c.p.Soft)
	c.opticalText("Screen recording", x+19, y+29, 21, 650, c.p.Ink)
	c.opticalText(c.ellipsis("Select the visible area, window or full monitor.", w-38, 13, 400), x+19, y+56, 13, 400, c.p.Sub)
	cw := (w - 44) / 2
	for i, v := range []struct {
		label, action string
		on            bool
	}{{"System sound", "capture:record-system", rec.SystemSound}, {"Microphone", "capture:record-mic", rec.Microphone}} {
		q := model.Rect{X: x + 18 + float64(i)*(cw+8), Y: y + 75, W: cw, H: 49}
		// Inset switches have actual, explicit recording consent.
		c.rr(q.X, q.Y, q.W, q.H, 16, c.p.Paper)
		c.opticalText(c.ellipsis(v.label, q.W-72, 13, 550), q.X+12, q.Y+24.5, 13, 550, c.p.Ink)
		c.switchAt(q.Right()-59, q.Y+8.5, v.action, v.on)
		c.hit(q, v.action, v.label)
	}
	c.opticalText("MP4 / H.264", x+19, y+148, 13, 550, c.p.Ink)
	c.opticalText("Up to 1080p, 30 fps", x+min(180., w*.34), y+148, 12, 400, c.p.Sub)
	c.rightText("1 hour / 2 GiB limit", x+w-19, c.opticalBaseline(y+148, 12, 400), 12, 400, c.p.Sub)
	if c.s.Capture.Error != "" {
		c.opticalCentered(c.ellipsis(c.s.Capture.Error, area.W-30, 12, 400), area.X+area.W/2, y+h+20, 12, 400, c.p.Ink)
	}
}

func (c *canvas) recordHUD(r model.Rect) {
	v := &c.s.Capture.Recording
	old := c.p
	c.p = utilityPalette(Palette{Chrome: "#29292e", Paper: "#202025", Ink: "#f1f0f4", Sub: "#b0aeb9", Soft: "#3a3940", Active: "#d6c2fa", Primary: "#d6c2fa", Pop: "#b8a1e9"}, c.s)
	defer func() { c.p = old }()
	c.rr(r.X, r.Y, r.W, r.H, 22, c.p.Chrome)
	c.hit(r, "noop", "Screen recording controls")
	x, y := r.X+15, r.Y+11
	title := "Recording"
	if v.Starting {
		title = "Starting recording"
	}
	if v.Paused {
		title = "Paused"
	}
	if v.Stopping {
		title = "Finalizing MP4"
	}
	accent := "#f4a1a0"
	if v.Paused || v.Stopping {
		accent = c.p.Sub
	}
	c.opticalText(title, x, y+12, 13, 620, accent)
	c.opticalText(model.RecordingTimeText(v.ElapsedMS), x, y+44, 27, 620, c.p.Ink)
	buttonW := min(90., max(70., (r.W-165)/2))
	stop := model.Rect{X: r.Right() - buttonW - 13, Y: y + 18, W: buttonW, H: 42}
	pause := model.Rect{X: stop.X - buttonW - 6, Y: stop.Y, W: buttonW, H: stop.H}
	if v.Stopping {
		c.bloomAction(stop, "noop", "Saving…", "", c.p.Soft, c.p.Sub)
	} else {
		c.bloomAction(stop, "capture:record-stop", "Stop", "square", "#f4a1a0", "#382021")
	}
	if !v.Stopping && !v.Starting {
		label, ico := "Pause", "pause"
		if v.Paused {
			label, ico = "Resume", "play"
		}
		c.bloomAction(pause, "capture:record-pause", label, ico, c.p.Soft, c.p.Ink)
	}
	status := "Silent"
	if v.SystemSound && v.Microphone {
		status = "System sound + mic"
	} else if v.SystemSound {
		status = "System sound"
	} else if v.Microphone {
		status = "Microphone"
	}
	if !v.HUDExcluded {
		status += " / Controls may appear in video"
	}
	c.opticalText(c.ellipsis(status, r.W-26, 11, 400), x, r.Bottom()-13, 11, 400, c.p.Sub)
}
func (c *canvas) recordResult(area model.Rect) {
	v := &c.s.Capture.Recording
	w := min(620., area.W-30)
	h := 171.
	x, y := area.X+(area.W-w)/2, area.Y+(area.H-h)/2
	c.rr(x, y, w, h, 21, c.p.Soft)
	title, detail, action, label := "Recording saved", v.Path, "capture:record-open", "Open MP4"
	if v.Path == "" {
		title = "Recording not saved"
		detail = v.Error
		action = ""
		label = ""
	}
	if v.Recovery != "" {
		title = "Recording retained"
		detail = v.Recovery
		action = "capture:record-recovery"
		label = "Open folder"
	}
	if v.Path != "" && v.Error != "" {
		title = "Recording saved (partial)"
	}
	c.opticalText(title, x+18, y+29, 20, 650, c.p.Ink)
	if v.Frames > 0 {
		c.opticalText(model.RecordingTimeText(v.ElapsedMS), x+18, y+62, 21, 650, c.p.Ink)
		c.opticalText(fmt.Sprintf("%d × %d", v.Width, v.Height), x+min(145., w*.30), y+62, 13, 500, c.p.Sub)
		c.rightText(fmt.Sprintf("%d frames", v.Frames), x+w-18, c.opticalBaseline(y+62, 12, 400), 12, 400, c.p.Sub)
	}
	c.rr(x+18, y+85, w-36, 43, 12, c.p.Paper)
	room := w - 60
	if action != "" {
		room -= 112
	}
	c.opticalText(c.ellipsis(detail, max(1, room), 12, 400), x+29, y+106, 12, 400, c.p.Ink)
	if action != "" {
		c.bloomAction(model.Rect{X: x + w - 126, Y: y + 90, W: 104, H: 33}, action, label, "", c.p.Active, c.p.Ink)
	}
	if v.Error != "" && detail != v.Error {
		c.opticalText(c.ellipsis(v.Error, w-36, 12, 400), x+18, y+149, 12, 400, c.p.Sub)
	}
}

func (c *canvas) recordAudioOverlay(outer, tb, selection model.Rect) float64 {
	v := &c.s.Capture.Recording
	if !v.Mode {
		return 0
	}
	w := min(410., tb.W-8)
	x, y := tb.X+(tb.W-w)/2, tb.Bottom()+10
	// Keep top and bottom resize handles clear, even when a high-DPI
	// selection begins directly under the toolbar. Move options below
	// the helper if needed; otherwise put them inside the selected area
	// with breathing room from its border.
	if selection.W > 0 && selection.Right() > x && selection.X < x+w && selection.Y >= y-12 && selection.Y <= y+57 {
		bottom := outer.Bottom() - 58
		if selection.Bottom() < bottom-12 || selection.Bottom() > bottom+57 {
			y = bottom
		} else if selection.H > 100 {
			y = selection.Y + 24
		}
	}
	c.rr(x, y, w, 45, 22, c.p.Chrome)
	cw := (w - 16) / 2
	c.recordAudioChoice(model.Rect{X: x + 5, Y: y + 4, W: cw, H: 37}, "System sound", "capture:record-system", v.SystemSound)
	c.recordAudioChoice(model.Rect{X: x + 11 + cw, Y: y + 4, W: cw, H: 37}, "Microphone", "capture:record-mic", v.Microphone)
	return y
}
