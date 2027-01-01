package ui

import (
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
	"strings"
)

func (c *canvas) device() {
	h := 200.
	if c.s.Panel == "Audio" {
		h = min(580., 211+float64(len(c.s.Devices.AudioDetails.Outputs))*36+float64(len(c.s.Devices.AudioDetails.Sessions))*49)
		if len(c.s.Devices.AudioDetails.Outputs) > 0 {
			h += 26
		}
		if len(c.s.Devices.AudioDetails.Sessions) > 0 {
			h += 26
		}
		if c.s.Devices.AudioDetails.Status != "" {
			h += 22
		}
	} else if c.s.Panel == "Edit" {
		h = 470
	} else if c.s.Panel == "Wi-Fi" {
		h = min(510., 150+float64(len(c.s.Devices.WiFiNetworks))*41)
		if len(c.s.Devices.WiFiNetworks) == 0 {
			h = max(h, 175)
		}
		if c.s.Devices.WiFiStatus != "" {
			h += 22
		}
	} else if c.s.Panel == "Battery saver" {
		h = 193
		if c.s.Devices.Power.Chosen.Valid() {
			h = 281
			if c.s.Devices.Power.Effective.Valid() && c.s.Devices.Power.Effective != c.s.Devices.Power.Chosen {
				h += 23
			}
		}
		if c.s.Devices.Power.Status != "" {
			h += 23
		}
	} else if c.s.Panel == "Accessibility" {
		h = 140
		if c.s.NativeMode {
			h = 350
			if c.s.Devices.Accessibility.Status != "" {
				h += 24
			}
		}
	} else if c.s.Panel == "VPN" {
		h = min(500., 142+float64(len(c.s.Devices.VPN.Profiles))*42)
		if c.s.Devices.VPN.Status != "" || c.s.Devices.VPN.Busy || len(c.s.Devices.VPN.Profiles) == 0 {
			h += 28
		}
	} else if c.s.Panel == "Bluetooth" {
		h = min(450., 150+float64(len(c.s.Devices.BluetoothDevices))*41)
		if len(c.s.Devices.BluetoothDevices) == 0 {
			h = max(h, 175)
		}
	}
	if (c.s.Panel == "Bluetooth" || c.s.Panel == "Wi-Fi") && c.s.Devices.Radios.Status != "" {
		h += 22
	}
	r := c.panelRect(false, 410, h)
	c.panel(r)
	x, y, w := r.X+20, r.Y+18, r.W-40
	c.button(model.Rect{X: x, Y: y, W: 35, H: 34}, "panel:Quick", "", "arrow-left", "")
	c.txt(c.s.Panel, x+47, y+25, 18, 750, c.p.Ink)
	if c.s.Panel == "Wi-Fi" || c.s.Panel == "Bluetooth" {
		target, action := c.s.Devices.Radios.WiFi, "radio:wifi"
		if c.s.Panel == "Bluetooth" {
			target, action = c.s.Devices.Radios.Bluetooth, "radio:bluetooth"
		}
		if target.Known && target.CanChange {
			c.switchControl(x+w-51, y+3, action, target.On, !c.s.Devices.Radios.Busy)
		}
	}
	if c.s.Panel == "Battery saver" && c.s.Devices.Power.CanChange && !c.s.Devices.BatterySaver {
		c.switchControl(x+w-51, y+3, "power:toggle", c.s.Devices.Power.Chosen == model.PowerEfficiency, !c.s.Devices.Power.Busy)
	}
	y += 58
	if (c.s.Panel == "Wi-Fi" || c.s.Panel == "Bluetooth") && c.s.Devices.Radios.Status != "" {
		c.txt(c.ellipsis(c.s.Devices.Radios.Status, w, 12, 400), x, y+14, 12, 400, c.p.Sub)
		y += 22
	}
	switch c.s.Panel {
	case "Accessibility":
		if c.s.NativeMode {
			c.accessibilityPanel(r, x, y, w)
		} else {
			c.txt("Reduced motion", x, y+20, 14, 620, c.p.Ink)
			c.switchAt(x+w-52, y, "motion", c.s.ReducedMotion)
		}
	case "Edit":
		names := append([]string(nil), c.s.QuickTiles...)
		for _, n := range model.AvailableQuickTiles {
			found := false
			for _, v := range names {
				if v == n {
					found = true
					break
				}
			}
			if !found {
				names = append(names, n)
			}
		}
		visible := max(1, int((r.Bottom()-y-12)/40))
		limit := max(0, len(names)-visible)
		start := min(c.s.PanelScroll, limit)
		c.scrolls = append(c.scrolls, ScrollRegion{Rect: model.Rect{X: x, Y: y, W: w, H: r.Bottom() - y - 12}, Path: "@panel", Limit: limit})
		for i, n := range names[start:] {
			if i >= visible {
				break
			}
			yy := y + float64(i)*40
			enabled := start+i < len(c.s.QuickTiles)
			icon := "circle"
			if enabled {
				icon = "check"
			}
			c.button(model.Rect{X: x, Y: yy, W: w - 84, H: 36}, "quick-toggle:"+n, n, icon, "")
			if enabled {
				c.button(model.Rect{X: x + w - 80, Y: yy, W: 38, H: 36}, "quick-move:up:"+n, "", "chevron-up", "")
				c.button(model.Rect{X: x + w - 38, Y: yy, W: 38, H: 36}, "quick-move:down:"+n, "", "chevron-down", "")
			}
		}
	case "Battery saver":
		p := c.s.Devices.Power
		status := c.batteryLabel()
		if c.s.Devices.BatterySaver {
			status += " — energy saver on"
		}
		c.txt(c.ellipsis(status, w, 13, 400), x, y+18, 13, 400, c.p.Sub)
		y += 31
		if p.Busy {
			c.txt("Reading power mode…", x, y+15, 12, 400, c.p.Sub)
			y += 22
		}
		if p.Status != "" {
			c.txt(c.ellipsis(p.Status, w, 12, 400), x, y+16, 12, 400, c.p.Sub)
			y += 22
		}
		if p.Chosen.Valid() {
			for _, m := range model.PowerModes {
				if y+34 > r.Bottom()-49 {
					break
				}
				ic := "circle"
				action := "power-mode:" + string(m)
				if p.Chosen == m {
					ic = "check"
					action = "noop"
				}
				if p.Busy || !p.CanChange {
					action = "noop"
				}
				c.button(model.Rect{X: x, Y: y, W: w, H: 34}, action, string(m), ic, "")
				y += 36
			}
			if p.Effective.Valid() && p.Effective != p.Chosen && y+21 < r.Bottom()-45 {
				c.txt("Effective: "+string(p.Effective), x, y+14, 12, 400, c.p.Sub)
			}
		} else if !p.Busy {
			c.txt("Power mode not available", x, y+16, 13, 400, c.p.Sub)
		}
		c.button(model.Rect{X: x, Y: r.Bottom() - 46, W: w, H: 35}, "system-settings:batterysaver", "Open power settings", "battery-medium", c.p.Paper)
	case "Audio":
		c.audioDetails(r, x, y, w)
	case "Wi-Fi":
		n := c.s.Devices.WiFiNetworks
		if len(n) == 0 {
			label := c.s.Devices.WiFiStatus
			if label == "" {
				if c.s.NativeMode {
					label = "No networks available"
				} else {
					label = "Wi-Fi not connected in preview"
				}
			}
			c.txt(c.ellipsis(label, w, 13, 400), x, y+20, 13, 400, c.p.Sub)
			y += 39
		} else {
			if c.s.Devices.WiFiStatus != "" {
				c.txt(c.ellipsis(c.s.Devices.WiFiStatus, w, 12, 400), x, y+13, 12, 400, c.p.Sub)
				y += 21
			}
			shown := max(1, int((r.Bottom()-y-52)/41))
			limit := max(0, len(n)-shown)
			start := min(c.s.PanelScroll, limit)
			c.scrolls = append(c.scrolls, ScrollRegion{model.Rect{X: x, Y: y, W: w, H: r.Bottom() - y - 52}, "@panel", limit})
			for _, v := range n[start:] {
				if y+41 > r.Bottom()-52 {
					break
				}
				ic := "wifi"
				if v.Connected {
					ic = "check"
				}
				c.icon(ic, x+6, y+10, 19, c.p.Ink)
				c.txt(c.ellipsis(v.Name, w-144, 14, 620), x+36, y+17, 14, 620, c.p.Ink)
				sub := fmt.Sprintf("%d%% signal", v.Quality)
				if v.Connected {
					sub = "Connected"
				} else if v.Saved {
					sub = "Saved network"
				}
				if v.Profile != "" && v.Profile != v.Name {
					sub += " (" + v.Profile + ")"
				}
				c.txt(c.ellipsis(sub, w-144, 11, 400), x+36, y+32, 11, 400, c.p.Sub)
				label, action := "Settings", "system-settings:network-wifi"
				if v.CanConnect() {
					label = "Connect"
					action = "wifi:connect:" + v.ID
				}
				if v.CanDisconnect() {
					label = "Disconnect"
					action = "wifi:disconnect:" + v.ID
				}
				if c.s.Devices.WiFiChanging {
					action = "noop"
					if c.s.Devices.WiFiTarget == v.ID {
						label = "Working…"
					} else {
						label = "Wait"
					}
				}
				c.button(model.Rect{X: x + w - 100, Y: y + 3, W: 99, H: 34}, action, label, "", c.p.Paper)
				if v.Secured {
					c.icon("lock", x+w-120, y+13, 13, c.p.Sub)
				}
				y += 41
			}
		}
		settingsAction, settingsLabel := "system-settings:network-wifi", "Open Wi-Fi settings"
		if strings.Contains(strings.ToLower(c.s.Devices.WiFiStatus), "denied") {
			settingsAction = "system-settings:privacy-location"
			settingsLabel = "Location access settings"
		}
		c.button(model.Rect{X: x, Y: r.Bottom() - 46, W: w - 48, H: 35}, settingsAction, settingsLabel, "settings", c.p.Paper)
		c.button(model.Rect{X: x + w - 42, Y: r.Bottom() - 46, W: 40, H: 35}, "wifi:refresh", "", "refresh-cw", c.p.Paper)
	case "Bluetooth":
		n := c.s.Devices.BluetoothDevices
		if len(n) == 0 {
			label := c.s.Devices.BluetoothStatus
			if label == "" {
				label = "No paired devices available"
			}
			c.txt(c.ellipsis(label, w, 13, 400), x, y+20, 13, 400, c.p.Sub)
		} else {
			shown := max(1, int((r.Bottom()-y-50)/41))
			limit := max(0, len(n)-shown)
			start := min(c.s.PanelScroll, limit)
			c.scrolls = append(c.scrolls, ScrollRegion{model.Rect{X: x, Y: y, W: w, H: r.Bottom() - y - 50}, "@panel", limit})
			for _, v := range n[start:] {
				if y+40 > r.Bottom()-50 {
					break
				}
				ic := "bluetooth"
				if v.Connected {
					ic = "check"
				}
				c.icon(ic, x+5, y+8, 19, c.p.Ink)
				c.opticalText(c.ellipsis(v.Name, w-188, 14, 400), x+36, y+20, 14, 400, c.p.Ink)
				c.hit(model.Rect{X: x, Y: y, W: w - 145, H: 40}, "system-settings:bluetooth", v.Name)
				if v.Connected {
					c.opticalText("Connected", x+w-8-c.measure("Connected", 12, 400), y+20, 12, 400, c.p.Sub)
				} else {
					c.button(model.Rect{X: x + w - 145, Y: y + 3, W: 145, H: 34}, "system-settings:bluetooth", "Connect in Settings", "", c.p.Paper)
				}
				y += 41
			}
		}
		c.button(model.Rect{X: x, Y: r.Bottom() - 46, W: w - 48, H: 35}, "system-settings:bluetooth", "Windows Bluetooth settings", "settings", c.p.Paper)
		c.button(model.Rect{X: x + w - 42, Y: r.Bottom() - 46, W: 40, H: 35}, "bluetooth:refresh", "", "refresh-cw", c.p.Paper)
	case "VPN":
		vpn := c.s.Devices.VPN
		status := vpn.Status
		if vpn.Busy {
			status = "Reading or changing VPN connection…"
		}
		if status == "" && len(vpn.Profiles) == 0 {
			status = "No Windows VPN profiles found."
		}
		if status != "" {
			c.txt(c.ellipsis(status, w, 12, 400), x, y+15, 12, 400, c.p.Sub)
			y += 23
		}
		shown := max(1, int((r.Bottom()-y-50)/42))
		limit := max(0, len(vpn.Profiles)-shown)
		start := min(c.s.PanelScroll, limit)
		c.scrolls = append(c.scrolls, ScrollRegion{model.Rect{X: x, Y: y, W: w, H: max(0, r.Bottom()-y-50)}, "@panel", limit})
		for _, p := range vpn.Profiles[start:] {
			if y+42 > r.Bottom()-50 {
				break
			}
			ic := "circle"
			if p.State == "Connected" {
				ic = "check"
			}
			c.icon(ic, x+5, y+11, 18, c.p.Ink)
			c.txt(c.ellipsis(p.Name, w-145, 13, 620), x+32, y+17, 13, 620, c.p.Ink)
			c.txt(c.ellipsis(p.State, w-145, 11, 400), x+32, y+33, 11, 400, c.p.Sub)
			action, label := "system-settings:network-vpn", "Settings"
			if p.CanConnect {
				action, label = "vpn:connect:"+p.ID, "Connect"
			}
			if p.CanDisconnect {
				action, label = "vpn:disconnect:"+p.ID, "Disconnect"
			}
			if vpn.Busy {
				action, label = "noop", "Wait"
			}
			c.button(model.Rect{X: x + w - 100, Y: y + 3, W: 100, H: 34}, action, label, "", c.p.Paper)
			y += 42
		}
		c.button(model.Rect{X: x, Y: r.Bottom() - 46, W: w - 48, H: 35}, "system-settings:network-vpn", "Open VPN settings", "settings", c.p.Paper)
		c.button(model.Rect{X: x + w - 42, Y: r.Bottom() - 46, W: 40, H: 35}, "vpn:refresh", "", "refresh-cw", c.p.Paper)
	default:
		c.icon("circle", x, y, 20, c.p.Sub)
		c.txt("Integration not available in this preview", x+33, y+16, 13, 400, c.p.Sub)
	}
}
