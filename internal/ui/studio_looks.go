package ui

import (
	"github.com/ryandaaa/wingo/internal/model"
	"strconv"
)

func (c *canvas) studioLooks(box model.Rect) {
	pad := min(24., box.W*.045)
	x, w := box.X+pad, box.W-2*pad
	y := box.Y + 24
	c.txt("Saved looks", x, y+26, 29, 750, c.p.Ink)
	c.txt(c.ellipsis("Save combinations of accent, light or dark mode, and taskbar color.", w, 13, 400), x, y+50, 13, 400, c.p.Sub)
	y += 68
	type item struct {
		slot, label string
		look        *model.AppearanceLook
	}
	items := []item{}
	for i, v := range c.s.AppearanceLooks.Slots {
		n := strconv.Itoa(i + 1)
		items = append(items, item{n, "Look " + n, v})
	}
	items = append(items, item{"previous", "Previous look", c.s.AppearanceLooks.Previous})
	if c.s.LooksUnavailable {
		c.txt(c.ellipsis(c.s.LooksStatus, w, 14, 500), x, y+22, 14, 500, c.p.Sub)
		return
	}
	// The compact rows remain fully visible or scroll as whole units.
	pitch := 70.
	if w < 395 {
		pitch = 96
	}
	visible := min(len(items), int((box.Bottom()-y-44)/pitch))
	if visible < 1 {
		c.txt("Enlarge the window to view saved looks.", x, y+20, 13, 400, c.p.Sub)
		return
	}
	limit := len(items) - visible
	start := max(0, min(c.s.StudioScroll, limit))
	c.scrolls = append(c.scrolls, ScrollRegion{box, "@studio", limit})
	current := model.LookFromPreferences(c.s.Preferences())
	for _, it := range items[start : start+visible] {
		c.rr(x, y, w, pitch-7, 18, c.p.Chrome)
		labelX := x + 16
		info := "Empty slot"
		if it.slot == "previous" {
			info = "No earlier look"
		}
		if it.look != nil {
			accent := it.look.Accent
			if it.look.AccentMode == model.WallpaperAccentMode {
				accent = c.p.Soft
			}
			c.rr(x+14, y+12, 30, 30, 10, accent)
			if it.look.AccentMode == model.WallpaperAccentMode {
				c.icon("image", x+20, y+18, 18, c.p.Ink)
			}
			labelX = x + 56
			info = "Light"
			if it.look.Dark {
				info = "Dark"
			}
			if it.look.AccentMode == model.WallpaperAccentMode {
				info += ", Auto wallpaper, " + it.look.Tone
			} else {
				info += ", " + it.look.Tone
			}
		}
		controlsX := x + w - 16
		btnY := y + 14
		if pitch > 70 {
			btnY = y + 53
		}
		labelW := w - (labelX - x) - 12
		if pitch == 70 {
			labelW -= 174
		}
		c.txt(c.ellipsis(it.label, max(40, labelW), 16, 650), labelX, y+21, 16, 650, c.p.Ink)
		c.txt(c.ellipsis(info, max(40, labelW), 12, 400), labelX, y+41, 12, 400, c.p.Sub)
		token := model.LookToken(it.look)
		if it.look != nil {
			r := model.Rect{X: controlsX - 78, Y: btnY, W: 78, H: 34}
			if *it.look == current {
				c.rr(r.X, r.Y, r.W, r.H, 17, c.p.Active)
				c.center("Current", r.X+r.W/2, r.Y+20, 13, 500, c.p.Ink)
			} else {
				c.button(r, "looks:apply:"+it.slot+":"+token, "Apply", "", c.p.Soft)
			}
			controlsX -= 86
		}
		if it.slot != "previous" {
			text := "Save current"
			bw := 108.
			if it.look != nil {
				text = "Replace"
				bw = 86
			}
			c.button(model.Rect{X: controlsX - bw, Y: btnY, W: bw, H: 34}, "looks:save:"+it.slot+":"+token, text, "", c.p.Soft)
		}
		y += pitch
	}
	if c.s.LooksStatus != "" {
		c.txt(c.ellipsis(c.s.LooksStatus, w, 13, 500), x, box.Bottom()-16, 13, 500, c.p.Sub)
	}
	if limit > 0 {
		trackH := box.H - 38
		thumb := max(22., trackH/float64(limit+1))
		pos := float64(start) / float64(limit)
		c.rr(box.Right()-8, box.Y+19+pos*(trackH-thumb), 3, thumb, 1.5, c.p.Soft)
	}
}
