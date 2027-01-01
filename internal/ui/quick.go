package ui

import (
	"github.com/ryandaaa/wingo/internal/model"
)

func (c *canvas) quick() {
	rows := (len(c.s.QuickTiles) + 1) / 2
	r := c.panelRect(false, 410, 564+float64(max(0, rows-3))*73)
	c.panel(r)
	pad := 20.
	if r.W < 360 {
		pad = 13
	}
	x, y, w := r.X+pad, r.Y+18, r.W-2*pad
	clockSize := 37.
	if r.H < 350 {
		clockSize = 29
	}
	c.txt(c.s.Now.Format("15:04"), x, y+35, clockSize, 750, c.p.Ink)
	c.rightText(c.s.Now.Format("Mon, Jan 2"), r.Right()-pad, y+28, 13, 620, c.p.Ink)
	y += 52
	type tile struct {
		label, icon, action, sub string
		on, primary, details     bool
	}
	bt, btSub := model.ConnectedBluetoothLabel(c.s.Devices.BluetoothDevices)
	wifiSub := ""
	if c.s.Devices.WiFiConnected {
		wifiSub = "Connected"
		for _, v := range c.s.Devices.WiFiNetworks {
			if v.Connected {
				wifiSub = v.Name
				break
			}
		}
	}
	if !bt && c.s.Devices.Radios.Bluetooth.On {
		btSub = "On"
	}

	if wifiSub == "" && c.s.Devices.Radios.WiFi.On {
		wifiSub = "On"
	}
	wifiOn := c.s.Devices.WiFiConnected || c.s.Devices.Radios.WiFi.On
	bt = bt || c.s.Devices.Radios.Bluetooth.On
	accessOn := c.s.ReducedMotion
	if c.s.NativeMode {
		accessOn = accessOn || c.s.Devices.Accessibility.Any()
	}
	tiles := map[string]tile{
		"Wi-Fi":          {"Wi-Fi", "wifi", "panel:Wi-Fi", wifiSub, wifiOn, true, true},
		"Bluetooth":      {"Bluetooth", "bluetooth", "panel:Bluetooth", btSub, bt, false, true},
		"Airplane mode":  {"Airplane mode", "plane", "system-settings:network-airplanemode", "", false, false, false},
		"Battery saver":  {"Battery saver", "battery-medium", "panel:Battery saver", "", (c.s.Devices.BatterySaver || c.s.Devices.Power.Chosen == model.PowerEfficiency), false, true},
		"Dark mode":      {"Dark mode", "moon", "theme", "", c.s.Dark, true, false},
		"Do not disturb": {"Do not disturb", "bell-off", "system-settings:notifications", "", false, false, false},
		"Night light":    {"Night light", "sun", "system-settings:nightlight", "", false, false, false},
		"VPN":            {"VPN", "lock", "panel:VPN", "", c.s.Devices.VPN.Connected(), false, true},
		"Accessibility":  {"Accessibility", "accessibility", "panel:Accessibility", "", accessOn, false, true},
	}
	tileRow := func(row int, yy, tileH float64) {
		for j := 0; j < 2; j++ {
			i := row*2 + j
			if i >= len(c.s.QuickTiles) {
				break
			}
			t, ok := tiles[c.s.QuickTiles[i]]
			if !ok {
				continue
			}
			detailAction := t.action
			switch t.label {
			case "Wi-Fi":
				if c.s.Devices.Radios.WiFi.CanChange && !c.s.Devices.Radios.Busy {
					t.action = "radio:wifi"
				}
			case "Bluetooth":
				if c.s.Devices.Radios.Bluetooth.CanChange && !c.s.Devices.Radios.Busy {
					t.action = "radio:bluetooth"
				}
			case "Battery saver":
				if c.s.Devices.Power.CanChange && !c.s.Devices.Power.Busy && !c.s.Devices.BatterySaver {
					t.action = "power:toggle"
				}
			}
			xx := x + float64(j)*(w/2+3)
			ww := (w - 6) / 2
			rr := model.Rect{X: xx, Y: yy, W: ww, H: tileH}
			fill, ink := c.p.Paper, c.p.Ink
			hit := rr
			pressAction := t.action
			if t.details && c.pressLevel(detailAction) > c.pressLevel(pressAction) {
				pressAction = detailAction
			}
			finish := c.beginPress(rr, pressAction)
			hover := c.hoverLevel(t.action)
			if t.on {
				if t.primary {
					fill = c.p.Primary
					ink = "#fcfff9"
				} else {
					fill = c.p.Pop
					ink = "#102f28"
				}
				// Outer/inner corners keep the connected pair's asymmetric relationship.
				fill = blendColor(fill, c.p.Soft, hover*.12)
				if j == 0 {
					c.roundCorners(rr, 23, 18, 18, 23, fill)
				} else {
					c.roundCorners(rr, 18, 23, 23, 18, fill)
				}
			} else {
				c.rr(rr.X, rr.Y, rr.W, rr.H, tileH/2, blendColor(fill, c.p.Soft, hover*.42))
			}
			c.icon(t.icon, xx+15, yy+(tileH-21)/2, 21, ink)
			reserve := 48.
			if t.details {
				reserve += 22
				c.icon("chevron-right", rr.Right()-24, yy+(tileH-16)/2, 16, ink)
			}
			if t.sub != "" && tileH >= 58 {
				c.txt(c.ellipsis(t.label, ww-reserve, 14, 620), xx+45, yy+tileH/2-4, 14, 620, ink)
				c.txt(c.ellipsis(t.sub, ww-reserve, 12, 400), xx+45, yy+tileH/2+15, 12, 400, ink)
			} else {
				c.txt(c.ellipsis(t.label, ww-reserve, 14, 620), xx+45, yy+tileH/2+5, 14, 620, ink)
			}
			finish()
			if t.details && t.action != detailAction {
				c.hit(model.Rect{X: hit.X, Y: hit.Y, W: hit.W - 36, H: hit.H}, t.action, t.label)
				c.hit(model.Rect{X: hit.Right() - 36, Y: hit.Y, W: 36, H: hit.H}, detailAction, t.label+" details")
			} else {
				c.hit(hit, t.action, t.label)
			}
		}
	}
	media := func(yy, hh float64) {
		c.quickMedia(model.Rect{X: x, Y: yy, W: w, H: hh})
	}
	audio := func(yy float64) {
		c.audioSlider(x, yy, w-34)
		c.button(model.Rect{X: x + w - 32, Y: yy + 2, W: 32, H: 36}, "panel:Audio", "", "sliders-horizontal", "")
	}
	bodyBottom := r.Bottom() - 55
	normal := r.H >= 552+float64(max(0, rows-3))*73
	if normal {
		for row := 0; row < rows; row++ {
			tileRow(row, y+float64(row)*73, 68)
		}
		y += float64(rows)*73 + 9
		c.brightnessSlider(x, y, w)
		y += 64
		audio(y)
		y += 57
		if y+80 <= bodyBottom {
			media(y, 80)
		}
	} else {
		// Compact work areas scroll full rows inside the panel, never over footer.
		step := 54.
		available := max(0., bodyBottom-y)
		// A last 46-dip control can fit without consuming all 54 dip
		// of row spacing. Let an active timeline scroll to its full size.
		visible := int((available + 8) / step)
		total := rows + 3
		limit := max(0, total-max(1, visible))
		if c.s.Devices.Media.Active && c.s.Devices.Media.Timeline.Valid() && available >= 76 && available-float64(max(0, visible-1))*step < 76 {
			// Let the final seek card move up one slot so the timeline
			// is actually visible rather than permanently clipped.
			limit = min(total-1, limit+1)
		}
		start := min(c.s.PanelScroll, limit)
		if visible > 0 {
			c.scrolls = append(c.scrolls, ScrollRegion{model.Rect{X: x, Y: y, W: w, H: available}, "@panel", limit})
		}
		for i := start; i < min(total, start+visible); i++ {
			yy := y + float64(i-start)*step
			index := i
			if visible < rows+2 {
				// Short panels lead with the two frequent continuous
				// controls instead of hiding them below six toggle tiles.
				switch {
				case i == 0:
					index = rows
				case i == 1:
					index = rows + 1
				case i <= rows+1:
					index = i - 2
				}
			}
			switch {
			case index < rows:
				tileRow(index, yy, 48)
			case index == rows:
				c.brightnessSlider(x, yy, w)
			case index == rows+1:
				audio(yy)
			default:
				media(yy, min(80., bodyBottom-yy))
			}
		}
		if limit > 0 && available > 0 {
			thumb := max(22., available/float64(limit+1))
			pos := float64(start) / float64(limit)
			c.rr(r.Right()-7, y+pos*(available-thumb), 3, thumb, 1.5, c.p.Soft)
		}
	}
	c.icon("battery-medium", x, r.Bottom()-39, 19, c.p.Ink)
	c.txt(c.ellipsis(c.batteryLabel(), w-100, 12, 620), x+29, r.Bottom()-25, 12, 620, c.p.Sub)
	c.button(model.Rect{X: r.Right() - 87, Y: r.Bottom() - 46, W: 38, H: 36}, "panel:Edit", "", "pen-line", "")
	c.button(model.Rect{X: r.Right() - 47, Y: r.Bottom() - 46, W: 38, H: 36}, "system-settings:home", "", "settings", "")
}
func (c *canvas) slider(x, y, w float64, icon, label string, v float64) {
	c.icon(icon, x, y+8, 22, c.p.Ink)
	c.rr(x+40, y+10, w-48, 19, 8, c.p.Soft)
	if v > 0 {
		c.rr(x+40, y+10, (w-48)*v, 19, 8, c.p.Primary)
	}
	c.txt(label, x+45, y+46, 12, 400, c.p.Sub)
}
