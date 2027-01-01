package ui

import (
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
)

func (c *canvas) windowsNoticeSection(x, y, w, available float64, compact ...bool) float64 {
	n := c.s.WindowsInbox
	top := y
	if !n.Enabled {
		if available >= 18 {
			caption := "Show Windows notifications here. Nothing is saved."
			if n.Busy {
				caption = "Waiting for Windows permission…"
			} else if n.Status != "" {
				caption = n.Status
			}
			c.txt(c.ellipsis(caption, w, 12, 400), x, top+15, 12, 400, c.p.Sub)
			top += 24
		}
		if available >= 61 && !n.Busy {
			bw := (w - 8) / 2
			c.button(model.Rect{X: x, Y: top, W: bw, H: 36}, "winnotice:connect", "Allow access", "bell", c.p.Active)
			c.button(model.Rect{X: x + bw + 8, Y: top, W: bw, H: 36}, "winnotice:settings", "Privacy settings", "settings", c.p.Paper)
			top += 42
		}
		return top + 6
	}
	if available >= 40 {
		if !n.Busy {
			c.button(model.Rect{X: x, Y: top, W: 110, H: 34}, "winnotice:refresh", "Refresh", "refresh-cw", c.p.Paper)
		}
		c.button(model.Rect{X: x + w - 119, Y: top, W: 119, H: 34}, "winnotice:disconnect", "Disconnect", "", c.p.Paper)
		top += 42
	}
	if top+18 < y+available && (n.Status != "" || n.Busy) {
		label := n.Status
		if n.Busy {
			label = "Reading Windows notifications…"
		}
		c.txt(c.ellipsis(label, w, 12, 400), x, top+14, 12, 400, c.p.Sub)
		top += 23
	}
	if !n.Busy && n.Loaded && len(n.Rows) == 0 && top+27 < y+available {
		caption := "No Windows notifications"
		if n.Status != "" {
			caption = "No readable notifications"
		}
		sub := "New Windows alerts appear here."
		if n.Status != "" {
			sub = ""
		}
		remaining := y + available - top
		if len(compact) > 0 && compact[0] {
			h := min(70., remaining)
			top += (remaining - h) / 2
			c.inboxEmpty(x, top, w, h, caption, sub)
			return y + available
		}
		return top + c.inboxEmpty(x, top, w, remaining, caption, sub)
	}
	if n.Partial && top+20 < y+available {
		c.txt("Showing a limited set of notifications", x, top+14, 11, 400, c.p.Sub)
		top += 20
	}
	visible := min(3, int(max(0, y+available-top+5)/69))
	if visible < 1 {
		return top
	}
	limit := max(0, len(n.Rows)-visible)
	start := min(max(c.s.PanelScroll, 0), limit)
	c.scrolls = append(c.scrolls, ScrollRegion{Rect: model.Rect{X: x, Y: top, W: w, H: float64(visible) * 69}, Path: "@panel", Limit: limit})
	for i, row := range n.Rows[start:min(len(n.Rows), start+visible)] {
		yy := top + float64(i)*69
		c.rr(x, yy, w, 64, 14, c.p.Paper)
		c.icon("bell", x+10, yy+13, 19, c.p.Sub)
		appWidth := w - 80
		if stamp := row.NoticeTime(); !stamp.IsZero() {
			label := stamp.Format("02 Jan")
			if stamp.Format("2006-01-02") == c.s.Now.Format("2006-01-02") {
				label = stamp.Format("15:04")
			}
			c.txt(label, x+w-95, yy+20, 10, 400, c.p.Sub)
			appWidth -= 66
		}
		c.txt(c.ellipsis(row.App, appWidth, 11, 400), x+39, yy+20, 11, 400, c.p.Sub)
		c.txt(c.ellipsis(row.Title, w-80, 13, 620), x+39, yy+36, 13, 620, c.p.Ink)
		c.txt(c.ellipsis(row.Body, w-80, 11, 400), x+39, yy+51, 11, 400, c.p.Sub)
		if !n.Busy {
			c.button(model.Rect{X: x + w - 34, Y: yy + 4, W: 30, H: 28}, fmt.Sprintf("winnotice:remove:%d", row.ID), "", "x", "")
		}
	}
	if limit > 0 {
		h := float64(visible) * 69
		thumb := max(20., h/float64(limit+1))
		c.rr(x+w+13, top+(h-thumb)*float64(start)/float64(limit), 3, thumb, 1.5, c.p.Sub)
	}
	return top + float64(visible)*69 + 6
}
