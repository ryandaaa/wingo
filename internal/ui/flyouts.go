package ui

import "github.com/ryandaaa/wingo/internal/model"

func (c *canvas) panelRect(center bool, w, h float64) model.Rect {
	w = max(1, min(w, c.w-24))
	if c.s.UsesTopBar() {
		top := 12.
		if c.s.TopBarVisible() {
			top = model.TopBarHeight + 8
		}
		h = max(1, min(h, c.h-top-12))
		x := c.w - w - 12
		if center {
			x = (c.w - w) / 2
		}
		if c.s.IsSearchPanel() {
			x = 12
		}
		if c.s.Panel == "Inbox" && c.s.InboxCalendar {
			x = (c.w - w) / 2
		}
		if c.s.Panel == "Windows" || c.s.Panel == "App actions" {
			x = 12
		}
		return model.Rect{X: x, Y: top, W: w, H: h}
	}
	bottom := 72.
	if c.s.IndependentWindow() || c.s.IndependentDock() {
		bottom = 12
	}
	bottom = min(bottom, max(0, c.h-60))
	h = max(1, min(h, c.h-bottom-18))
	x := c.w - w - 18
	if center {
		x = (c.w - w) / 2
	}
	return model.Rect{X: x, Y: c.h - h - bottom, W: w, H: h}
}
func (c *canvas) panel(r model.Rect) {
	c.rr(r.X, r.Y, r.W, r.H, 30, c.p.Chrome)
	c.hit(r, "noop", "Panel")
}
func (c *canvas) flyout() {
	switch c.s.Panel {
	case "Batch rename":
		c.batchRenamePanel()
	case "Start", "Search", "All apps", "Recent":
		c.start()
	case "Snap":
		c.snapPanel()
	case "Emoji":
		c.emojiPanel()
	case "App actions":
		c.jumpPanel()
	case "Workspaces":
		c.workspacePanel()
	case "Tiling":
		c.tilingPanel()
	case "Run":
		c.runPanel()
	case "Shortcuts":
		c.shortcutsPanel()
	case "Window switcher":
		c.windowSwitcher()
	case "Windows":
		c.windowGroup()
	case "Quick":
		c.quick()
	case "Inbox":
		c.inbox()
	case "Tray", "Overflow":
		c.tray()
	case "Power":
		r := c.panelRect(true, 230, 98)
		c.panel(r)
		c.button(model.Rect{X: r.X + 12, Y: r.Y + 12, W: r.W - 24, H: 40}, "system-settings:powersleep", "Power settings", "power", c.p.Paper)
		c.txt("Windows remains in control.", r.X+14, r.Y+76, 12, 400, c.p.Sub)
	case "Weather":
		r := c.panelRect(false, 300, 100)
		r.X = 18
		c.panel(r)
		c.txt("Weather", r.X+24, r.Y+38, 20, 750, c.p.Ink)
		c.txt("No weather service connected.", r.X+24, r.Y+65, 14, 400, c.p.Sub)
	case "Wi-Fi", "Bluetooth", "Audio", "Battery saver", "VPN", "Accessibility", "Edit":
		c.device()
	}
}
