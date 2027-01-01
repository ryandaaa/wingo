package ui

import (
	"github.com/ryandaaa/wingo/internal/model"
	"path/filepath"
)

func (c *canvas) studio() {
	r := c.windowRect()
	c.appFrame(r, 24, c.p.Chrome)
	c.hit(r, "noop", "Studio")
	c.previewTitleHit(r)
	top := 54.
	if c.s.IndependentWindow() {
		top = 12
	}
	if !c.s.IndependentWindow() {
		c.txt("Studio", r.X+24, r.Y+33, 18, 750, c.p.Ink)
		c.previewWindowControls(r, r.Y+8)
	}
	sideW := min(192., r.W*.27)
	sidePad := 14.
	items := []struct{ label, icon, act string }{{"Appearance", "shapes", "studio:top"}, {"Wallpaper", "image", "studio:wallpaper"}}
	if c.s.NativeMode {
		items = append(items, struct{ label, icon, act string }{"Saved looks", "layers", "studio:looks"})
	}
	items = append(items, []struct{ label, icon, act string }{{"Start", "layout-grid", "panel:Start"}, {"Quick settings", "sliders-horizontal", "panel:Quick"}, {"Files", "folder-open", "app:Files"}}...)
	for i, n := range items {
		fill := ""
		if (n.act == "studio:top" && c.s.StudioPage != "Wallpaper" && c.s.StudioPage != "Looks") || (n.act == "studio:wallpaper" && c.s.StudioPage == "Wallpaper") || (n.act == "studio:looks" && c.s.StudioPage == "Looks") {
			fill = c.p.Active
		}
		c.rowButton(model.Rect{X: r.X + sidePad, Y: r.Y + top + 12 + float64(i)*43, W: sideW - 2*sidePad, H: 39}, n.act, n.label, n.icon, fill)
	}
	box := model.Rect{X: r.X + sideW, Y: r.Y + top, W: r.W - sideW - 12, H: r.H - top - 12}
	c.rr(box.X, box.Y, box.W, box.H, 26, c.p.Paper)
	if c.s.StudioPage == "Wallpaper" {
		c.studioWallpaper(box)
		return
	}
	if c.s.StudioPage == "Looks" && c.s.NativeMode {
		c.studioLooks(box)
		return
	}
	pad := min(24., box.W*.045)
	x, w := box.X+pad, box.W-2*pad
	type row struct {
		h      float64
		render func(float64)
	}
	rows := []row{
		{53, func(y float64) { c.txt("Appearance", x, y+28, 29, 750, c.p.Ink) }},
		{func() float64 {
			if w < 300 {
				return 135
			}
			return 101
		}(), func(y float64) {
			c.txt("Accent color", x, y+15, 17, 750, c.p.Ink)
			autoY, autoX := y-3, x+w-144
			presetY := y + 30
			if w < 300 {
				autoY, autoX = y+23, x
				presetY = y + 65
			}
			auto := model.Rect{X: autoX, Y: autoY, W: min(144, w), H: 32}
			fill := c.p.Soft
			if c.s.AccentMode == model.WallpaperAccentMode {
				fill = c.p.Active
			}
			c.bloomAction(auto, "accent:auto", "Auto wallpaper", "image", fill, c.p.Ink)
			presets := []struct{ name, color string }{
				{"Bloom", "#185243"}, {"Ocean", "#245d85"}, {"Iris", "#4233a0"}, {"Berry", "#853468"}, {"Ember", "#a23f1a"}, {"Graphite", "#24272d"},
			}
			step := min(64., w/float64(len(presets)))
			size := min(46., max(18., step-7))
			for i, v := range presets {
				xx := x + float64(i)*step + (step-size)/2
				q := model.Rect{X: xx, Y: presetY, W: size, H: size}
				finish := c.beginPress(q, "accent:"+v.color)
				selected := c.s.AccentMode != model.WallpaperAccentMode && v.color == c.s.Accent
				rad := size / 2
				if selected {
					rad = 10
				}
				c.rr(q.X, q.Y, q.W, q.H, rad, v.color)
				if selected {
					sz := min(20., size*.55)
					c.icon("check", q.X+(size-sz)/2, q.Y+(size-sz)/2, sz, "#fcfff9")
				}
				finish()
				c.hit(q, "accent:"+v.color, v.name)
				if step >= 43 {
					c.opticalCentered(c.ellipsis(v.name, step-4, 11, 500), q.X+size/2, q.Bottom()+11, 11, 500, c.p.Sub)
				}
			}
		}},
	}
	tonesH := 49.
	if w < 485 {
		tonesH = 76
	}
	rows = append(rows, row{tonesH, func(y float64) {
		c.txt("Taskbar color", x, y+20, 17, 750, c.p.Ink)
		groupW := 332.
		if w < 485 {
			y += 29
			groupW = min(groupW, w)
		}
		xx := x + w - groupW
		tones := []string{"Tray", "Mist", "Pine", "Stone", "Original"}
		widths := []float64{57, 57, 57, 63, 86}
		factor := (groupW - 12) / 320
		for i, t := range tones {
			cw := widths[i] * factor
			rect := model.Rect{X: xx, Y: y - 4, W: cw, H: 34}
			finish := c.beginPress(rect, "tone:"+t)
			col := c.p.Soft
			if t == c.s.Tone {
				c.rr(rect.X, rect.Y, rect.W, rect.H, 17, c.p.Active)
			} else {
				tl, tr, br, bl := 6., 6., 6., 6.
				if i == 0 {
					tl, bl = 17, 17
				}
				if i == len(tones)-1 {
					tr, br = 17, 17
				}
				c.roundCorners(rect, tl, tr, br, bl, col)
			}
			c.center(c.ellipsis(t, cw-8, 13, 400), xx+cw/2, y+13, 13, 400, c.p.Ink)
			finish()
			c.hit(rect, "tone:"+t, t)
			xx += cw + 3
		}
	}}, row{42, func(y float64) {
		c.opticalText("Dark mode", x, y+11.5, 17, 750, c.p.Ink)
		c.switchAt(x+w-51, y-3, "theme", c.s.Dark)
	}},
		row{49, func(y float64) {
			c.opticalText("Reduced motion", x, y+11.5, 17, 750, c.p.Ink)
			c.switchAt(x+w-51, y-3, "motion", c.s.ReducedMotion)
		}},
		row{29, func(y float64) { c.txt("Quick settings", x, y+17, 18, 750, c.p.Ink) }},
		row{46, func(y float64) { c.brightnessSlider(x, y, w) }}, row{49, func(y float64) { c.audioSlider(x, y, w) }},
		row{55, func(y float64) {
			btConnected := false
			for _, b := range c.s.Devices.BluetoothDevices {
				if b.Connected {
					btConnected = true
					break
				}
			}
			buttons := []struct {
				label, icon, act string
				active           bool
			}{{"Wi-Fi", "wifi", "panel:Wi-Fi", c.s.Devices.WiFiConnected || c.s.Devices.Radios.WiFi.On}, {"Bluetooth", "bluetooth", "panel:Bluetooth", btConnected || c.s.Devices.Radios.Bluetooth.On}, {"Night light", "moon", "system-settings:nightlight", false}}
			cw := (w - 8) / 3
			for i, b := range buttons {
				if !c.s.Devices.Radios.Busy {
					if b.label == "Wi-Fi" && c.s.Devices.Radios.WiFi.CanChange {
						b.act = "radio:wifi"
					}
					if b.label == "Bluetooth" && c.s.Devices.Radios.Bluetooth.CanChange {
						b.act = "radio:bluetooth"
					}
				}
				col := c.p.Soft
				icon := b.icon
				if b.active {
					col = c.p.Active
					icon = "check"
				}
				c.button(model.Rect{X: x + float64(i)*(cw+4), Y: y, W: cw, H: 40}, b.act, c.ellipsis(b.label, cw-43, 13, 400), icon, col)
			}
		}},
		row{77, func(y float64) {
			c.txt("Desktop", x, y+15, 17, 750, c.p.Ink)
			buttons := []struct{ label, action, icon string }{{"Start", "panel:Start", "layout-grid"}, {"Quick settings", "panel:Quick", "sliders-horizontal"}, {"Notifications", "panel:Inbox", "bell"}, {"Files", "app:Files", "folder-open"}}
			cw := (w - 12) / 4
			for i, b := range buttons {
				label, ic := b.label, b.icon
				if cw < 118 {
					label = ""
				} // preserve equally spaced, named icon actions in compact layout.
				r := model.Rect{X: x + float64(i)*(cw+4), Y: y + 27, W: cw, H: 37}
				c.button(r, b.action, label, ic, c.p.Soft)
				if label == "" {
					c.hit(r, b.action, b.label)
				}
			}
		}})
	// Scroll by whole control groups so no half-drawn controls can escape
	// the rounded surface or retain a hit target outside it.
	available := max(1., box.H-48)
	limit := len(rows) - 1
	total := rows[limit].h
	for limit > 0 && total+rows[limit-1].h <= available {
		limit--
		total += rows[limit].h
	}
	start := min(c.s.StudioScroll, limit)
	y := box.Y + 25
	c.scrolls = append(c.scrolls, ScrollRegion{Rect: box, Path: "@studio", Limit: limit})
	for _, row := range rows[start:] {
		if y+row.h > box.Bottom()-16 {
			break
		}
		row.render(y)
		y += row.h
	}
	if limit > 0 {
		trackH := box.H - 38
		thumb := max(22., trackH/float64(limit+1))
		pos := float64(start) / float64(limit)
		c.rr(box.Right()-8, box.Y+19+pos*(trackH-thumb), 3, thumb, 1.5, c.p.Soft)
	}
}

// An image-led page: no stacked placeholder cards, no decorative title icon.
func (c *canvas) studioWallpaper(box model.Rect) {
	pad := min(30., box.W*.06, box.H*.06)
	x, w := box.X+pad, box.W-2*pad
	y := box.Y + pad
	c.txt("Wallpaper", x, y+25, 29, 750, c.p.Ink)
	y += 45
	wide := w >= 540
	footerH := 100.
	if wide {
		footerH = 68
	}
	previewH := min(w*9./16., max(44., box.Bottom()-pad-y-footerH))
	preview := model.Rect{X: x, Y: y, W: w, H: previewH}
	source := c.e.wall
	name := "Bloom"
	if c.s.WallpaperPath != "" && c.s.WallpaperImage != nil && c.s.WallpaperLoadedPath == c.s.WallpaperPath {
		source = c.s.WallpaperImage
		name = filepath.Base(c.s.WallpaperPath)
	}
	c.photoThumb(source, preview, 20)
	if c.s.Dark {
		c.rr(preview.X, preview.Y, preview.W, preview.H, 20, "#00000080")
	}
	y = preview.Bottom() + 14
	choose := min(154., w*.53)
	restore := min(130., w-choose-8)
	actionsW := choose
	if c.s.WallpaperPath != "" || c.s.WallpaperLoading {
		actionsW += restore + 8
	}
	status := "Changes only the WinGo desktop"
	if c.s.WallpaperLoading {
		status = "Reading the selected image…"
		if c.s.WallpaperPendingName != "" {
			status = "Decoding " + c.s.WallpaperPendingName
		}
	}
	if c.s.WallpaperStatus != "" && !c.s.WallpaperLoading {
		status = c.s.WallpaperStatus
	}
	titleW := w
	actionX, actionY := x, y+43
	if wide {
		titleW = w - actionsW - 20
		actionX, actionY = x+w-actionsW, y+3
	}
	c.opticalText(c.ellipsis(name, titleW, 18, 650), x, y+11, 18, 650, c.p.Ink)
	c.opticalText(c.ellipsis(status, titleW, 12, 400), x, y+31, 12, 400, c.p.Sub)
	chooseAct := "wallpaper:choose"
	chooseLabel := "Choose image"
	if c.s.WallpaperLoading {
		chooseAct = "noop"
		chooseLabel = "Reading image"
	}
	c.bloomAction(model.Rect{X: actionX, Y: actionY, W: choose, H: 40}, chooseAct, chooseLabel, "image-plus", c.p.Active, c.p.Ink)
	if c.s.WallpaperLoading {
		c.bloomAction(model.Rect{X: actionX + choose + 8, Y: actionY, W: restore, H: 40}, "wallpaper:cancel", "Cancel", "", c.p.Soft, c.p.Ink)
	} else if c.s.WallpaperPath != "" {
		c.bloomAction(model.Rect{X: actionX + choose + 8, Y: actionY, W: restore, H: 40}, "wallpaper:reset", "Use Bloom", "", c.p.Soft, c.p.Ink)
	}
}
