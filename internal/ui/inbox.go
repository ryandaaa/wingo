package ui

import (
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
)

func (c *canvas) inbox() {
	notices := c.s.Inbox.Entries
	windows := c.s.NativeMode && c.s.WindowsInbox.Selected
	height := 482 + float64(min(3, len(notices)))*70
	if c.s.NativeMode {
		height += 48
	}
	if windows {
		notices = nil
		height = 580 + float64(min(3, len(c.s.WindowsInbox.Rows)))*70
	}
	first := (int(c.s.Month.Weekday()) + 6) % 7
	days := c.s.Month.AddDate(0, 1, -1).Day()
	weeks := (first + days + 6) / 7
	if c.s.InboxCalendar {
		// A dedicated calendar does not reserve space for notice cards.
		height = 208 + float64(weeks)*37
	}
	r := c.panelRect(false, 410, height)
	calendarOnly := c.s.InboxCalendar
	// The intermediate 125% laptop window can otherwise show a calendar
	// while burying one of the actual local notices, or Windows notices
	// without any route back to the calendar. Split by real content needs,
	// not solely by a hard screen-height breakpoint.
	header := 69.
	if c.s.NativeMode {
		header += 46
	}
	noticesNeeded := max(70., float64(min(3, len(notices)))*69)
	if windows {
		n := c.s.WindowsInbox
		noticesNeeded = 66
		if n.Enabled {
			noticesNeeded = 42 + max(70., float64(min(3, len(n.Rows)))*69)
			if n.Status != "" || n.Busy {
				noticesNeeded += 23
			}
			if n.Partial {
				noticesNeeded += 20
			}
		}
	}
	combinedNeeded := header + noticesNeeded + 58 + 76 + float64(weeks)*37
	// At laptop sizes keep the two views independent, including when
	// removing the dock frees just enough height for a cramped calendar.
	compact := r.H < 470 || (c.s.NativeMode && r.H < max(600., combinedNeeded))
	if compact && !calendarOnly {
		// Do not make a short list fill the entire available desktop height.
		// At small DPI-constrained sizes keep the existing 310-DIP cap.
		minHeight := 310.
		if !windows && len(notices) > 0 {
			minHeight = 222
		}
		r = c.panelRect(false, 410, min(r.H, max(minHeight, header+noticesNeeded+22)))
		c.panel(r)
		c.compactInboxNotices(r, notices, windows)
		return
	}
	c.panel(r)
	x, y := r.X+20, r.Y+20
	w := r.W - 40
	title := "Inbox"
	if calendarOnly {
		title = "Calendar"
		c.button(model.Rect{X: r.Right() - 112, Y: y, W: 92, H: 34}, "inbox-calendar", "Inbox", "inbox", c.p.Paper)
	}
	c.txt(title, x, y+24, 22, 750, c.p.Ink)
	if len(notices) > 0 && !windows && !calendarOnly {
		c.button(model.Rect{X: x + w - 82, Y: y, W: 82, H: 34}, "notice:clear", "Clear all", "", c.p.Paper)
	}
	footer := r.Bottom() - 58
	rowH := 37.
	if !calendarOnly {
		if r.H < 460 {
			rowH = 24
		}
		if r.H < 340 {
			rowH = 20
		}
	}
	calendarHeight := 76 + float64(weeks)*rowH
	top := y + 49
	if c.s.NativeMode && !calendarOnly {
		left := c.p.Paper
		right := c.p.Paper
		if windows {
			right = c.p.Active
		} else {
			left = c.p.Active
		}
		bw := (w - 6) / 2
		c.button(model.Rect{X: x, Y: top, W: bw, H: 36}, "winnotice:local", "WinGo", "", left)
		c.button(model.Rect{X: x + bw + 6, Y: top, W: bw, H: 36}, "winnotice:windows", "Windows", "", right)
		top += 46
	}
	if calendarOnly {
		// No duplicated notices on the compact calendar page.
	} else if windows {
		// On compact displays prioritize notification controls over a duplicated
		// calendar; the calendar remains reachable on the WinGo tab.
		reserve := calendarHeight
		if r.H < 540 {
			reserve = 0
		}
		top = c.windowsNoticeSection(x, top, w, max(0, footer-top-reserve))
		if reserve == 0 {
			top = footer
		}
	} else {
		available := max(0., footer-top-calendarHeight)
		if len(notices) == 0 {
			if available >= 27 {
				top += c.inboxEmpty(x, top, w, available, "Inbox is clear", "WinGo activity appears here.")
			}
		} else {
			visible := min(3, int(available/69))
			if visible > 0 {
				limit := max(0, len(notices)-visible)
				start := min(c.s.PanelScroll, limit)
				c.scrolls = append(c.scrolls, ScrollRegion{Rect: model.Rect{X: x, Y: top, W: w, H: float64(visible) * 69}, Path: "@panel", Limit: limit})
				for i, n := range notices[start:min(len(notices), start+visible)] {
					yy := top + float64(i)*69
					c.rr(x, yy, w, 64, 14, c.p.Paper)
					c.rr(x+10, yy+9, 22, 22, 7, c.p.Pink)
					c.icon(n.Icon, x+14, yy+13, 14, "#302346")
					c.txt(c.ellipsis(n.App, w-82, 11, 400), x+40, yy+20, 11, 400, c.p.Sub)
					c.txt(c.ellipsis(n.Title, w-78, 13, 620), x+40, yy+36, 13, 620, c.p.Ink)
					c.txt(c.ellipsis(n.Body, w-78, 11, 400), x+40, yy+51, 11, 400, c.p.Sub)
					c.button(model.Rect{X: x + w - 34, Y: yy + 4, W: 30, H: 28}, fmt.Sprintf("notice:%d", n.ID), "", "x", "")
				}
				top += float64(visible)*69 + 6
			} else if available >= 22 {
				c.txt(fmt.Sprintf("%d WinGo notifications", len(notices)), x, top+15, 12, 400, c.p.Sub)
				top += 22
			}
		}
	}
	// Calendar and focus remain usable even on compact work areas.
	if footer-top < calendarHeight {
		rowH = max(10., (footer-top-67)/float64(weeks))
	}
	if footer-top >= 95 {
		c.txt(c.s.Month.Format("January 2006"), x, top+17, 16, 750, c.p.Ink)
		c.button(model.Rect{X: x + w - 73, Y: top - 3, W: 33, H: 32}, "month:-1", "", "chevron-left", "")
		c.button(model.Rect{X: x + w - 35, Y: top - 3, W: 33, H: 32}, "month:1", "", "chevron-right", "")
		yy0 := top + 45
		col := w / 7
		for i, d := range []string{"Mo", "Tu", "We", "Th", "Fr", "Sa", "Su"} {
			c.fixedLabelCentered(d, x+(float64(i)+.5)*col, yy0, 11, 400, c.p.Sub)
		}
		for i := 1; i <= days; i++ {
			k := first + i - 1
			xx := x + (float64(k%7)+.5)*col
			yy := yy0 + 32 + float64(k/7)*rowH
			current := c.s.Now.Year() == c.s.Month.Year() && c.s.Now.Month() == c.s.Month.Month() && c.s.Now.Day() == i
			ink := c.p.Ink
			if current {
				hh := min(32., rowH)
				ww := min(40., col-5)
				c.rr(xx-ww/2, yy-hh/2, ww, hh, hh/2, c.p.Pop)
				ink = "#102f28"
			}
			size := 13.
			if rowH < 24 {
				size = 10
			}
			c.fixedLabelCentered(fmt.Sprint(i), xx, yy, size, 620, ink)
		}
	}
	label, action := "25 min", "Start focus"
	if left := c.s.FocusRemaining(); left > 0 {
		label = fmt.Sprintf("%d min left", left)
		action = "End focus"
	}
	c.txt(label, x, r.Bottom()-30, 14, 620, c.p.Ink)
	c.button(model.Rect{X: r.Right() - 125, Y: r.Bottom() - 52, W: 105, H: 36}, "timer", action, "", c.p.Active)
}

// Short panels keep notices real and reachable; the calendar/focus view
// is a separate reversible page instead of reserving space that hides
// every notification.
func (c *canvas) compactInboxNotices(r model.Rect, notices []model.Notice, windows bool) {
	x, y, w := r.X+20, r.Y+20, r.W-40
	c.opticalText("Inbox", x, y+17, 22, 750, c.p.Ink)
	calendarW := 112.
	label := "Calendar"
	if w < 300 {
		calendarW = 38
		label = ""
	}
	c.button(model.Rect{X: r.Right() - 20 - calendarW, Y: y, W: calendarW, H: 34}, "inbox-calendar", label, "calendar-days", c.p.Paper)
	if len(notices) > 0 && !windows {
		c.button(model.Rect{X: r.Right() - 20 - calendarW - 86, Y: y, W: 80, H: 34}, "notice:clear", "Clear all", "", c.p.Paper)
	}
	top := y + 49
	if c.s.NativeMode {
		left, right := c.p.Paper, c.p.Paper
		if windows {
			right = c.p.Active
		} else {
			left = c.p.Active
		}
		bw := (w - 6) / 2
		c.button(model.Rect{X: x, Y: top, W: bw, H: 36}, "winnotice:local", "WinGo", "", left)
		c.button(model.Rect{X: x + bw + 6, Y: top, W: bw, H: 36}, "winnotice:windows", "Windows", "", right)
		top += 46
	}
	available := max(0., r.Bottom()-top-18)
	if windows {
		c.windowsNoticeSection(x, top, w, available, true)
		return
	}
	if len(notices) == 0 {
		h := min(70., available)
		c.inboxEmpty(x, top+(available-h)/2, w, h, "Inbox is clear", "WinGo activity appears here.")
		return
	}
	visible := min(3, int((available+5)/69))
	if visible < 1 {
		c.opticalText(fmt.Sprintf("%d WinGo notifications", len(notices)), x, top+16, 13, 620, c.p.Ink)
		return
	}
	limit := max(0, len(notices)-visible)
	start := min(c.s.PanelScroll, limit)
	for i, n := range notices[start:min(len(notices), start+visible)] {
		yy := top + float64(i)*69
		c.rr(x, yy, w, 64, 14, c.p.Paper)
		c.rr(x+10, yy+9, 22, 22, 7, c.p.Pink)
		c.icon(n.Icon, x+14, yy+13, 14, "#302346")
		c.txt(c.ellipsis(n.App, w-82, 11, 400), x+40, yy+20, 11, 400, c.p.Sub)
		c.txt(c.ellipsis(n.Title, w-78, 13, 620), x+40, yy+36, 13, 620, c.p.Ink)
		c.txt(c.ellipsis(n.Body, w-78, 11, 400), x+40, yy+51, 11, 400, c.p.Sub)
		c.button(model.Rect{X: x + w - 34, Y: yy + 4, W: 30, H: 28}, fmt.Sprintf("notice:%d", n.ID), "", "x", "")
	}
	c.scrolls = append(c.scrolls, ScrollRegion{model.Rect{X: x, Y: top, W: w, H: available}, "@panel", limit})
	if limit > 0 {
		thumb := max(20., available/float64(limit+1))
		c.rr(r.Right()-7, top+(available-thumb)*float64(start)/float64(limit), 3, thumb, 1.5, c.p.Sub)
	}
}
func (c *canvas) tray() {
	if c.s.Panel == "Tray" {
		if c.s.LegacyTrayEnabled && c.s.NativeMode && c.s.UsesTopBar() {
			c.legacyTray()
			return
		}
		height := 64.
		if c.s.NativeMode {
			height = 136
		}
		if c.s.NativeMode && c.s.IndependentDock() {
			height = 177
		}
		r := c.panelRect(false, 240, height)
		c.panel(r)
		if c.s.NativeMode && c.s.OverlayBrutal && c.s.IndependentDock() {
			c.opticalText("Temporary shell", r.X+16, r.Y+25, 15, 650, c.p.Ink)
			status := "Preparing recovery"
			if c.s.BrutalActive {
				status = "Explorer stopped for this session"
			}
			c.opticalText(status, r.X+16, r.Y+47, 12, 400, c.p.Sub)
			q := model.Rect{X: r.X + 12, Y: r.Y + 66, W: r.W - 24, H: 39}
			c.rr(q.X, q.Y, q.W, q.H, 20, c.p.Paper)
			c.opticalText("Run command", q.X+13, q.Y+19.5, 13, 530, c.p.Ink)
			key := "Ctrl Alt R"
			if c.s.BrutalActive {
				key = "Win + R"
			}
			kw := c.measure(key, 12, 500) + 16
			c.rr(q.Right()-kw-8, q.Y+7, kw, 25, 7, c.p.Soft)
			c.fixedLabelCentered(key, q.Right()-kw/2-8, q.Y+19.5, 12, 500, c.p.Ink)
			c.hit(q, "run:panel", "Run command")
			c.bloomAction(model.Rect{X: r.X + 12, Y: r.Y + 112, W: r.W - 24, H: 42}, "shell:return", "Return to Windows", "", c.p.Active, c.p.Ink)
			return
		}
		if c.s.NativeMode {
			c.txt("WinGo Overlay", r.X+16, r.Y+33, 13, 620, c.p.Ink)
			c.txt("Windows stays running", r.X+16, r.Y+53, 12, 400, c.p.Sub)
			if c.s.IndependentDock() {
				c.button(model.Rect{X: r.X + 12, Y: r.Y + 72, W: r.W - 24, H: 38}, "shortcut:panel", "Keyboard shortcuts", "keyboard", c.p.Paper)
				c.button(model.Rect{X: r.X + 12, Y: r.Y + 118, W: r.W - 24, H: 38}, "shell:return", "Return to Windows", "x", c.p.Active)
			} else if !c.s.IndependentWindow() {
				c.button(model.Rect{X: r.X + 12, Y: r.Y + 72, W: r.W - 24, H: 38}, "shell:return", "Return to Windows", "x", c.p.Active)
			}
			return
		}
		for i, n := range []string{"Nada", "Terminal", "Settings", "Studio"} {
			x, y := r.X+(r.W-200)/2+float64(i)*52, r.Y+10
			c.appTile(c.s.App(n), x+9, y+9, 26)
			c.hit(model.Rect{X: x, Y: y, W: 44, H: 44}, "app:"+n, c.s.AppPresentation(n))
		}
		return
	}
	d, _, names := c.s.DockPresentation(c.w, c.h)
	r := c.panelRect(true, 280, min(436., float64(len(names)+1)*43+25))
	c.panel(r)
	x, y := r.X+13, r.Y+12
	if !d.Search {
		c.rowButton(model.Rect{X: x, Y: y, W: r.W - 26, H: 36}, "panel:Search", "Search", "search", "")
		y += 40
	}
	limit := max(0, len(names)-max(1, int((r.Bottom()-y)/42)))
	start := min(c.s.PanelScroll, limit)
	c.scrolls = append(c.scrolls, ScrollRegion{model.Rect{X: x, Y: y, W: r.W - 26, H: r.Bottom() - y}, "@panel", limit})
	for _, n := range names[start:] {
		if y+38 > r.Bottom()-8 {
			break
		}
		a := c.s.App(n)
		c.appTile(a, x+4, y, 32)
		c.txt(c.ellipsis(c.s.AppPresentation(n), r.W-70, 14, 400), x+44, y+21, 14, 400, c.p.Ink)
		c.hit(model.Rect{X: x, Y: y, W: r.W - 26, H: 39}, "app:"+n, c.s.AppPresentation(n))
		y += 42
	}
}

// A notification-shaped empty surface, not an isolated placeholder row.
func (c *canvas) inboxEmpty(x, y, w, available float64, title, caption string) float64 {
	if available < 27 {
		return 0
	}
	h := min(70., available)
	if h < 46 {
		c.icon("inbox", x+9, y+3, 18, c.p.Sub)
		c.txt(c.ellipsis(title, w-38, 13, 620), x+34, y+18, 13, 620, c.p.Ink)
		return h
	}
	c.rr(x, y, w, h-4, 14, c.p.Paper)
	c.icon("inbox", x+13, y+(h-4-28)/2, 28, c.p.Sub)
	if h >= 58 && caption != "" {
		c.txt(c.ellipsis(title, w-65, 14, 620), x+54, y+24, 14, 620, c.p.Ink)
		c.txt(c.ellipsis(caption, w-65, 12, 400), x+54, y+43, 12, 400, c.p.Sub)
	} else {
		c.txt(c.ellipsis(title, w-65, 14, 620), x+54, y+h/2+3, 14, 620, c.p.Ink)
	}
	return h
}
