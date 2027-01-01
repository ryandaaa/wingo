package ui

import (
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
)

func (c *canvas) temporaryWindowOverview() {
	rows, capped := c.s.TemporaryWindowOverview()
	height := min(580., max(230., 134.+float64((len(rows)+1)/2)*58.))
	r := c.panelRect(true, 720, height)
	c.panel(r)
	x, y, w := r.X+18, r.Y+16, r.W-36
	c.opticalText("Open windows", x, y+17, 22, 650, c.p.Ink)
	c.button(model.Rect{X: r.Right() - 92, Y: y, W: 36, H: 34}, "workspace:refresh", "", "refresh-cw", c.p.Soft)
	c.button(model.Rect{X: r.Right() - 48, Y: y, W: 34, H: 34}, "dismiss", "", "x", "")
	y += 44
	fy := r.Bottom() - 48
	compact := w < 460
	if compact {
		fy -= 19
	}
	if r.H < 150 || w < 240 {
		return
	}
	cols := 2
	if compact {
		cols = 1
	}
	cw := (w - float64(cols-1)*8) / float64(cols)
	area := model.Rect{X: x, Y: y, W: w, H: max(1, fy-y-8)}
	rowCap := max(0, int(area.H/57))
	if rowCap > 0 {
		limit := max(0, (len(rows)+cols-1)/cols-rowCap)
		start := min(c.s.WorkspaceScroll, limit) * cols
		c.scrolls = append(c.scrolls, ScrollRegion{area, "@workspaces", limit})
		for i := start; i < len(rows) && i < start+rowCap*cols; i++ {
			v := rows[i]
			j := i - start
			q := model.Rect{X: x + float64(j%cols)*(cw+8), Y: y + float64(j/cols)*57, W: cw, H: 51}
			act := "activate-window:" + v.ActionID()
			finish := c.beginPress(q, act)
			fill := c.p.Paper
			if c.s.Hover == act {
				fill = c.p.Soft
			}
			c.rr(q.X, q.Y, q.W, q.H, 14, fill)
			c.appTile(c.s.App(v.Name), q.X+9, q.Y+9, 32)
			title := v.Title
			if title == "" {
				title = v.Name
			}
			c.opticalText(c.ellipsis(title, q.W-62, 13, 600), q.X+51, q.Y+18, 13, 600, c.p.Ink)
			sub := v.Name
			if v.Minimized {
				sub = "Minimized"
			}
			if c.s.WindowNeedsAttention(v) {
				sub = "Requesting attention"
			}
			c.opticalText(c.ellipsis(sub, q.W-62, 11, 400), q.X+51, q.Y+35, 11, 400, c.p.Sub)
			finish()
			c.hit(q, act, title)
		}
	}
	if len(rows) == 0 {
		empty := "No open application windows"
		if c.s.WorkspaceLoading {
			empty = "Checking open windows…"
		}
		c.opticalCentered(empty, x+w/2, y+max(25, area.H/2), 14, 500, c.p.Sub)
	}
	label := "Virtual desktops require Explorer."
	if capped {
		label = fmt.Sprintf("Showing %d windows. Virtual desktops require Explorer.", len(rows))
	}
	desktopLabel := "Show desktop"
	if c.s.DesktopShown {
		desktopLabel = "Restore windows"
	}
	if compact {
		c.opticalText(c.ellipsis(label, w, 11, 400), x, fy+7, 11, 400, c.p.Sub)
		half := (w - 7) / 2
		c.bloomAction(model.Rect{X: x, Y: fy + 19, W: half, H: 35}, "desktop:show", desktopLabel, "", c.p.Soft, c.p.Ink)
		c.bloomAction(model.Rect{X: x + half + 7, Y: fy + 19, W: half, H: 35}, "shell:return", "Return", "", c.p.Soft, c.p.Ink)
	} else {
		c.opticalText(c.ellipsis(label, max(1, w-290), 11, 400), x, fy+17, 11, 400, c.p.Sub)
		c.bloomAction(model.Rect{X: r.Right() - 280, Y: fy, W: 144, H: 35}, "desktop:show", desktopLabel, "monitor", c.p.Soft, c.p.Ink)
		c.bloomAction(model.Rect{X: r.Right() - 130, Y: fy, W: 112, H: 35}, "shell:return", "Return", "arrow-left", c.p.Soft, c.p.Ink)
	}
}
