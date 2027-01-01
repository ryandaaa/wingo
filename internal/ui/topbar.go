package ui

import (
	"math"

	"github.com/ryandaaa/wingo/internal/model"
)

func (c *canvas) topBar() {
	d := model.TopBar(c.w)
	name := c.s.Foreground
	if name == "" {
		name = "Desktop"
	}
	label := c.s.AppPresentation(name)
	caption := c.s.Now.Format("Mon, Jan 2   15:04")
	if d.Clock.W < 160 {
		caption = c.s.Now.Format("15:04")
	}
	attention := len(c.s.WindowAttention) > 0 && d.Active.W >= 82
	if attention {
		d.Active.W -= 34
	}
	d.Active.W = min(d.Active.W, math.Ceil(c.measure(label, 13, 620))+43)
	clockW := min(d.Clock.W, math.Ceil(c.measure(caption, 13, 650))+24)
	d.Clock.X += (d.Clock.W - clockW) / 2
	d.Clock.W = clockW
	c.rr(0, 0, c.w, model.TopBarHeight, 0, c.p.Chrome)
	c.paintTop = 0
	control := func(r model.Rect, a, label string) {
		if r.W <= 0 {
			return
		}
		v := c.hoverLevel(a)
		if c.s.Panel == "Start" && a == "panel:Start" || a == "panel:Quick" && c.s.Panel == "Quick" || a == "panel:Tray" && c.s.Panel == "Tray" || a == "topbar:calendar" && c.s.Panel == "Inbox" && c.s.InboxCalendar || a == "panel:Inbox" && c.s.Panel == "Inbox" && !c.s.InboxCalendar || a == "topbar:active" && c.s.Panel == "Windows" {
			v = 1
		}
		if v > 0 {
			c.rr(r.X, r.Y, r.W, r.H, r.H/2, blendColor(c.p.Chrome, c.p.Active, v))
		}
		c.hit(model.Rect{X: r.X, Y: 0, W: r.W, H: model.TopBarHeight}, a, label)
	}
	finishStart := c.beginPress(d.Start, "panel:Start")
	control(d.Start, "panel:Start", "Start")
	// Same Bloom mark as the previous dock, scaled to a 20 DIP top-bar glyph.
	c.dc.Push()
	c.dc.Translate(d.Start.X+(d.Start.W-20)/2, d.Start.Y+(d.Start.H-20)/2)
	c.dc.Scale(.49, .49)
	mark := "#185243"
	if c.s.Dark {
		mark = "#d6f977"
	}
	c.dc.SetHexColor(mark)
	c.dc.MoveTo(17, 15)
	c.dc.CubicTo(-8, 3, 19, -10, 20, 13)
	c.dc.CubicTo(28, -10, 46, 8, 25, 17)
	c.dc.CubicTo(50, 14, 39, 42, 23, 24)
	c.dc.CubicTo(37, 46, 5, 45, 17, 26)
	c.dc.CubicTo(-3, 32, -10, 9, 17, 15)
	c.dc.ClosePath()
	c.dc.Fill()
	c.dc.Pop()
	finishStart()
	if d.Active.W >= 43 {
		finish := c.beginPress(d.Active, "topbar:active")
		if name != "Desktop" {
			control(d.Active, "topbar:active", c.s.AppPresentation(name))
		}
		x := d.Active.X + 9
		if !c.nativeIcon(name, x, d.Active.Y+(d.Active.H-18)/2, 18) {
			ic := "monitor"
			if name != "Desktop" {
				ic = c.s.App(name).Icon
				if ic == "" {
					ic = "monitor"
				}
			}
			c.icon(ic, x, d.Active.Y+(d.Active.H-18)/2, 18, c.p.Ink)
		}
		visibleLabel := c.ellipsis(label, d.Active.W-43, 13, 620)
		c.fixedLabelCentered(visibleLabel, x+25+c.measure(visibleLabel, 13, 620)/2, d.Active.Y+d.Active.H/2, 13, 620, c.p.Ink)
		finish()
	}
	if attention {
		r := model.Rect{X: d.Active.Right() + 2, Y: 2, W: 30, H: 28}
		if r.Right() <= d.Clock.X-2 {
			c.rr(r.X+3, r.Y+2, r.W-6, r.H-4, 12, c.p.Active)
			c.icon("monitor", r.X+6, r.Y+5, 18, c.p.Ink)
			c.hit(r, "workspace:panel", "Windows requesting attention")
		}
	}
	if d.Clock.W > 45 {
		finish := c.beginPress(d.Clock, "topbar:calendar")
		control(d.Clock, "topbar:calendar", "Calendar")
		c.fixedLabelCentered(caption, d.Clock.X+d.Clock.W/2, d.Clock.Y+d.Clock.H/2, 13, 650, c.p.Ink)
		finish()
	}
	finishTray := c.beginPress(d.Tray, "panel:Tray")
	control(d.Tray, "panel:Tray", "System menu")
	c.icon("chevron-down", d.Tray.X+(d.Tray.W-15)/2, d.Tray.Y+6.5, 15, c.p.Ink)
	finishTray()
	finishQuick := c.beginPress(d.Quick, "panel:Quick")
	control(d.Quick, "panel:Quick", "Quick settings")
	wifi := "wifi"
	if c.s.NativeMode && !c.s.Devices.WiFiConnected {
		wifi = "wifi-off"
	}
	volume := "volume-2"
	if c.s.Devices.Muted {
		volume = "volume-x"
	}
	battery := "battery-medium"
	if c.s.Devices.Charging {
		battery = "battery-charging"
	}
	if d.FullIcons {
		for i, ic := range []string{wifi, volume, battery} {
			c.icon(ic, d.Quick.X+12+float64(i)*26, d.Quick.Y+6, 16, c.p.Ink)
		}
	} else {
		c.icon(wifi, d.Quick.X+(d.Quick.W-16)/2, d.Quick.Y+6, 16, c.p.Ink)
	}
	finishQuick()
	finishInbox := c.beginPress(d.Inbox, "panel:Inbox")
	control(d.Inbox, "panel:Inbox", "Notifications")
	c.icon("bell", d.Inbox.X+(d.Inbox.W-16)/2, d.Inbox.Y+6, 16, c.p.Ink)
	finishInbox()
}
