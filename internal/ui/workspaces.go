package ui

import (
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
)

func (c *canvas) workspacePanel() {
	s := c.s
	var maxRows, otherCount int
	for _, g := range s.Workspaces.Groups {
		if g.Current {
			maxRows = len(g.Windows)
		} else {
			otherCount++
		}
	}
	h := max(322., min(510., 225+max(92., max(float64(maxRows)*46, float64(otherCount)*74))))
	if s.WorkspaceClosing {
		h += 74
	}
	r := c.panelRect(true, 704, h)
	c.panel(r)
	x, y, w := r.X+20, r.Y+17, r.W-40
	c.trackedText("Workspaces", x, c.opticalBaseline(y+18, 22, 650), 22, 650, -.7, c.p.Ink)
	c.bloomAction(model.Rect{X: r.Right() - 144, Y: y, W: 124, H: 36}, "workspace:taskview", "Task View", "layout-grid", c.p.Soft, c.p.Ink)
	y += 48
	closeW := min(135., w*.22)
	bw := max(1, (w-3*6-closeW)/3)
	c.bloomAction(model.Rect{X: x, Y: y, W: bw, H: 38}, "workspace:previous", "Previous", "arrow-left", c.p.Paper, c.p.Ink)
	c.bloomAction(model.Rect{X: x + bw + 6, Y: y, W: bw, H: 38}, "workspace:next", "Next", "arrow-right", c.p.Paper, c.p.Ink)
	fill, ink := c.p.Active, c.p.Ink
	if s.Dark {
		fill, ink = c.p.Pop, c.p.Paper
	}
	c.bloomAction(model.Rect{X: x + 2*(bw+6), Y: y, W: bw, H: 38}, "workspace:new", "New desktop", "plus", fill, ink)
	c.bloomAction(model.Rect{X: x + 3*(bw+6), Y: y, W: closeW, H: 38}, "workspace:close-ask", "Close desktop", "x", c.p.Soft, c.p.Ink)
	y += 49
	footerY := r.Bottom() - 69
	if s.WorkspaceClosing {
		c.rr(x, y, w, 62, 17, c.p.Paper)
		c.opticalText("Close the current desktop?", x+12, y+20, 14, 620, c.p.Ink)
		c.opticalText(c.ellipsis("Windows will move its windows to another desktop.", w-194, 12, 400), x+12, y+43, 12, 400, c.p.Sub)
		c.bloomAction(model.Rect{X: x + w - 156, Y: y + 14, W: 72, H: 34}, "workspace:close-cancel", "Cancel", "", c.p.Soft, c.p.Ink)
		c.bloomAction(model.Rect{X: x + w - 79, Y: y + 14, W: 68, H: 34}, "workspace:close", "Close", "", fill, ink)
		y += 72
	}
	if s.WorkspaceLoading && len(s.Workspaces.Groups) == 0 {
		c.rr(x, y, w, max(80, footerY-y-7), 20, c.p.Paper)
		cy := y + max(40, (footerY-y-7)/2)
		c.icon("layers", x+26, cy-18, 36, c.p.Sub)
		c.opticalText("Checking open desktops", x+78, cy-10, 17, 650, c.p.Ink)
		c.opticalText(c.ellipsis("Reading Windows' workspace and window identities.", w-92, 12, 400), x+78, cy+14, 12, 400, c.p.Sub)
	} else if !s.Workspaces.Available {
		c.rr(x, y, w, max(80, footerY-y-7), 20, c.p.Paper)
		c.icon("layout-grid", x+20, y+30, 35, c.p.Sub)
		c.opticalText("Windows Task View is available", x+70, y+38, 16, 620, c.p.Ink)
		c.opticalText(c.ellipsis(s.Workspaces.Status, w-84, 12, 400), x+70, y+61, 12, 400, c.p.Sub)
	} else {
		var cur model.WorkspaceGroup
		var others []model.WorkspaceGroup
		for _, g := range s.Workspaces.Groups {
			if g.Current {
				cur = g
			} else {
				others = append(others, g)
			}
		}
		left := max(120, (w-10)*.54)
		right := w - left - 10
		if right < 100 {
			right = max(1, right)
		}
		currentLabel := "On this desktop"
		if cur.Ordinal > 0 {
			currentLabel = cur.Label()
		}
		c.opticalText(c.ellipsis(currentLabel, max(1, left-90), 14, 650), x+2, y+12, 14, 650, c.p.Ink)
		c.rightText(workspaceCount(len(cur.Windows)), x+left-3, c.opticalBaseline(y+12, 12, 400), 12, 400, c.p.Sub)
		rx := x + left + 10
		c.opticalText("Move to another", rx+2, y+12, 14, 650, c.p.Ink)
		y += 26
		area := max(1, footerY-y-8)
		c.rr(x, y, left, area, 19, c.p.Paper)
		c.rr(rx, y, right, area, 19, c.p.Paper)
		lc, rc := max(1, int((area-12)/46)), max(1, int((area-6)/74))
		maxScroll := max(0, max(len(cur.Windows)-lc, len(others)-rc))
		off := min(s.WorkspaceScroll, maxScroll)
		c.scrolls = append(c.scrolls, ScrollRegion{model.Rect{X: x, Y: y, W: w, H: area}, "@workspaces", maxScroll})
		if len(cur.Windows) == 0 {
			cx, cy := x+left/2, y+area/2
			c.rr(cx-20, cy-36, 40, 40, 13, c.p.Soft)
			c.icon("monitor", cx-13, cy-29, 26, c.p.Sub)
			c.opticalCentered("No app windows", cx, cy+20, 13, 550, c.p.Sub)
		}
		for i := off; i < len(cur.Windows) && i < off+lc; i++ {
			v := cur.Windows[i]
			q := model.Rect{X: x + 6, Y: y + 6 + float64(i-off)*46, W: left - 12, H: 42}
			if q.Bottom() > y+area-4 {
				break
			}
			finish := c.beginPress(q, "workspace:select:"+v.Ref.ActionID())
			selected := v.Ref.ActionID() == s.WorkspaceSelected
			if selected {
				c.rr(q.X, q.Y, q.W, q.H, 12, c.p.Active)
			} else if s.Hover == "workspace:select:"+v.Ref.ActionID() {
				c.rr(q.X, q.Y, q.W, q.H, 12, c.p.Soft)
			}
			c.icon("monitor", q.X+10, q.Y+11, 20, c.p.Ink)
			c.opticalText(c.ellipsis(v.Ref.Title, q.W-67, 13, 550), q.X+40, q.Y+16, 13, 550, c.p.Ink)
			c.opticalText(c.ellipsis(v.Ref.Name, q.W-67, 11, 400), q.X+40, q.Y+31, 11, 400, c.p.Sub)
			if selected {
				c.icon("check", q.Right()-26, q.Y+13, 16, c.p.Ink)
			}
			finish()
			c.hit(q, "workspace:select:"+v.Ref.ActionID(), v.Ref.Title)
		}
		if len(others) == 0 {
			cx, cy := rx+right/2, y+area/2
			c.rr(cx-20, cy-39, 40, 40, 13, c.p.Soft)
			c.icon("layers", cx-13, cy-32, 26, c.p.Sub)
			if s.Workspaces.RegistryOrdered {
				c.opticalCentered(c.ellipsis("No other desktops", right-18, 13, 550), cx, cy+15, 13, 550, c.p.Sub)
			} else {
				c.opticalCentered(c.ellipsis("No other app desktops", right-18, 13, 550), cx, cy+15, 13, 550, c.p.Sub)
				c.opticalCentered(c.ellipsis("Use Task View for empty desktops", right-18, 11, 400), cx, cy+33, 11, 400, c.p.Sub)
			}
		}
		for i := off; i < len(others) && i < off+rc; i++ {
			g := others[i]
			q := model.Rect{X: rx + 6, Y: y + 6 + float64(i-off)*74, W: right - 12, H: 68}
			if q.Bottom() > y+area-4 {
				break
			}
			finish := c.beginPress(q, "workspace:target:"+g.Key)
			bg := c.p.Chrome
			if g.Key == s.WorkspaceTarget {
				bg = c.p.Active
			} else if s.Hover == "workspace:target:"+g.Key {
				bg = c.p.Soft
			}
			c.rr(q.X, q.Y, q.W, q.H, 14, bg)
			// A compact view of actual observed apps, not an invented desktop preview.
			n := min(3, len(g.Windows))
			for j := 0; j < n; j++ {
				c.rr(q.X+9+float64(j)*12, q.Y+12+float64(j%2)*4, 25, 29, 5, c.p.Soft)
				c.icon("monitor", q.X+13+float64(j)*12, q.Y+18+float64(j%2)*4, 16, c.p.Sub)
			}
			label := g.Label()
			if g.Ordinal == 0 && len(g.Windows) > 0 {
				label = g.Windows[0].Ref.Name
			}
			if n == 0 {
				c.icon("monitor", q.X+13, q.Y+20, 24, c.p.Sub)
			}
			tx := q.X + 64
			c.opticalText(c.ellipsis(label, q.Right()-tx-22, 13, 600), tx, q.Y+23, 13, 600, c.p.Ink)
			c.opticalText(workspaceCount(len(g.Windows)), tx, q.Y+46, 12, 400, c.p.Sub)
			if s.WorkspaceTarget == g.Key {
				c.icon("check", q.Right()-22, q.Y+12, 15, c.p.Ink)
			}
			finish()
			c.hit(q, "workspace:target:"+g.Key, label)
		}
	}
	// One footer action row; don't present unimplemented desktop enumeration as complete.
	fy := r.Bottom() - 52
	c.button(model.Rect{X: x, Y: fy, W: 37, H: 35}, "workspace:refresh", "", "refresh-cw", c.p.Soft)
	label := s.WorkspaceStatus
	if s.WorkspaceLoading {
		label = "Checking open windows…"
	} else if label == "" {
		switch {
		case s.Workspaces.Partial:
			label = "Some app windows omitted"
		case s.Workspaces.RegistryOrdered:
			label = "Observed app windows"
		default:
			label = "Task View shows all desktops"
		}
	}
	c.opticalText(c.ellipsis(label, w-192, 12, 400), x+45, fy+17.5, 12, 400, c.p.Sub)
	if _, _, ok := s.Workspaces.ResolveMove(s.WorkspaceSelected, s.WorkspaceTarget); ok && !s.WorkspaceLoading {
		c.bloomAction(model.Rect{X: r.Right() - 151, Y: fy, W: 131, H: 35}, "workspace:move", "Move window", "arrow-right", fill, ink)
	} else {
		c.rr(r.Right()-151, fy, 131, 35, 17.5, c.p.Paper)
		c.opticalCentered("Move window", r.Right()-85.5, fy+17.5, 13, 550, c.p.Sub)
	}
}

func workspaceCount(n int) string {
	if n == 1 {
		return "1 window"
	}
	return fmt.Sprintf("%d windows", n)
}
