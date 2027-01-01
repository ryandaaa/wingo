package ui

import (
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
)

func (c *canvas) jumpPanel() {
	s := c.s
	total := 0
	for _, g := range s.JumpList.Groups {
		total += len(g.Items)*39 + 31
	}
	h := max(230., min(570., 121+float64(total)))
	r := c.panelRect(true, 490, h)
	c.panel(r)
	x, y, w := r.X+17, r.Y+17, r.W-34
	// One clean title, without an ornamental app tile or repeated subtitle.
	c.opticalText(c.ellipsis(s.JumpApp+" actions", w-60, 19, 650), x+3, y+18, 19, 650, c.p.Ink)
	c.button(model.Rect{X: r.Right() - 55, Y: y, W: 36, H: 36}, "jump:refresh", "", "refresh-cw", c.p.Soft)
	y += 49
	footer := r.Bottom() - 42
	if s.JumpLoading || len(s.JumpList.Groups) == 0 {
		cy := (y + footer) / 2
		c.rr(x, y, w, max(1, footer-y-6), 17, c.p.Paper)
		c.icon("layers", x+19, cy-17, 34, c.p.Sub)
		label := "No custom actions"
		desc := s.JumpList.Status
		if s.JumpLoading {
			label = "Finding app actions"
			desc = "Reading the Windows jump list for this app."
		}
		if desc == "" {
			desc = "This app has not exposed its custom actions."
		}
		c.opticalText(label, x+66, cy-10, 15, 630, c.p.Ink)
		c.opticalText(c.ellipsis(desc, w-78, 12, 400), x+66, cy+13, 12, 400, c.p.Sub)
	} else {
		type row struct {
			header string
			item   model.JumpAction
		}
		var rows []row
		for _, g := range s.JumpList.Groups {
			rows = append(rows, row{header: g.Title})
			for _, a := range g.Items {
				rows = append(rows, row{item: a})
			}
		}
		visible := max(1, int((footer-y)/39))
		if float64(total) <= footer-y {
			visible = len(rows)
		}
		limit := max(0, len(rows)-visible)
		off := min(s.JumpScroll, limit)
		c.scrolls = append(c.scrolls, ScrollRegion{Rect: model.Rect{X: x, Y: y, W: w, H: max(1, footer-y)}, Path: "@jump", Limit: limit})
		for _, v := range rows[off:min(len(rows), off+visible)] {
			if v.header != "" {
				c.opticalText(c.ellipsis(v.header, w-16, 13, 650), x+6, y+19, 13, 650, c.p.Sub)
				y += 31
				continue
			}
			q := model.Rect{X: x, Y: y, W: w, H: 36}
			a := "jump:run:" + v.item.ID
			finish := c.beginPress(q, a)
			fill := c.p.Paper
			if s.Hover == a {
				fill = c.p.Active
			}
			c.rr(q.X, q.Y, q.W, q.H, 11, fill)
			c.icon("external-link", q.X+12, q.Y+9, 18, c.p.Sub)
			c.opticalText(c.ellipsis(v.item.Title, q.W-55, 14, 500), q.X+41, q.Y+18, 14, 500, c.p.Ink)
			finish()
			c.hit(q, a, v.item.Title)
			y += 39
		}
	}
	label := s.JumpList.Status
	if label == "" {
		n := 0
		for _, g := range s.JumpList.Groups {
			n += len(g.Items)
		}
		label = fmt.Sprintf("%d local app actions", n)
		if s.JumpList.Partial {
			label += " (bounded scan)"
		}
	}
	if len(s.JumpList.Groups) > 0 || s.JumpList.Partial {
		c.opticalText(c.ellipsis(label, w-12, 12, 400), x+5, r.Bottom()-21, 12, 400, c.p.Sub)
	}
}
