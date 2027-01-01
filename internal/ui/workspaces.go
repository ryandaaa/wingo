package ui

import (
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
)

func (c *canvas) workspacePanel() {
	s := c.s
	groups := s.Workspaces.Groups
	canManage := s.Workspaces.Available && s.Workspaces.RegistryOrdered && !s.BrutalActive && !s.WorkspaceLoading
	moving := canManage && s.WorkspaceMoveMode
	var current model.WorkspaceGroup
	for _, g := range groups {
		if g.Current {
			current = g
			break
		}
	}
	rows := max(1, min(3, (len(groups)+2)/3))
	height := 158. + float64(rows)*126
	if moving {
		height += 174
	}
	if s.WorkspaceClosing && canManage {
		height += 68
	}
	r := c.panelRect(true, 740, height)
	c.panel(r)
	x, y, w := r.X+18, r.Y+16, r.W-36
	c.opticalText("Workspaces", x, y+18, 22, 650, c.p.Ink)
	fill, ink := c.p.Active, c.p.Ink
	if s.Dark {
		fill, ink = c.p.Pop, c.p.Paper
	}
	c.button(model.Rect{X: r.Right() - 55, Y: y, W: 36, H: 36}, "workspace:refresh", "", "refresh-cw", c.p.Soft)
	if canManage && !moving {
		c.bloomAction(model.Rect{X: r.Right() - 201, Y: y, W: 138, H: 36}, "workspace:new", "New desktop", "plus", fill, ink)
	} else if !s.BrutalActive && !moving && !s.WorkspaceLoading {
		c.bloomAction(model.Rect{X: r.Right() - 195, Y: y, W: 132, H: 36}, "workspace:taskview", "Task View", "layout-grid", c.p.Soft, c.p.Ink)
	}
	y += 48
	fy := r.Bottom() - 49
	if s.BrutalActive {
		c.opticalText(c.ellipsis("Windows desktop controls require Explorer.", w-170, 12, 500), x, fy+8, 12, 500, c.p.Sub)
		c.opticalText(c.ellipsis("Your open apps are shown above.", w-170, 12, 400), x, fy+25, 12, 400, c.p.Sub)
		c.bloomAction(model.Rect{X: r.Right() - 170, Y: fy, W: 152, H: 35}, "shell:return", "Return to Windows", "arrow-left", c.p.Soft, c.p.Ink)
	} else if moving {
		c.bloomAction(model.Rect{X: x, Y: fy, W: 100, H: 35}, "workspace:cancel-move", "Cancel", "x", c.p.Soft, c.p.Ink)
		if _, _, ok := s.Workspaces.ResolveMove(s.WorkspaceSelected, s.WorkspaceTarget); ok {
			c.bloomAction(model.Rect{X: r.Right() - 162, Y: fy, W: 144, H: 35}, "workspace:move", "Move window", "arrow-right", fill, ink)
		} else {
			c.rr(r.Right()-162, fy, 144, 35, 18, c.p.Paper)
			c.opticalCentered("Move window", r.Right()-90, fy+17.5, 13, 550, c.p.Sub)
		}
	} else {
		status := s.WorkspaceStatus
		if s.WorkspaceLoading {
			status = "Checking desktops…"
		} else if status == "" && s.Workspaces.Partial {
			status = "Some windows omitted"
		} else if status == "" && !s.Workspaces.RegistryOrdered {
			status = "Desktop order unavailable"
		}
		if canManage && len(groups) > 1 {
			c.bloomAction(model.Rect{X: x, Y: fy, W: 147, H: 35}, "workspace:close-ask", "Close current", "x", c.p.Soft, c.p.Ink)
			if len(current.Windows) > 0 {
				c.bloomAction(model.Rect{X: r.Right() - 176, Y: fy, W: 158, H: 35}, "workspace:move-mode", "Move a window", "arrow-right", c.p.Soft, c.p.Ink)
			}
			c.opticalText(c.ellipsis(status, max(1, w-325), 12, 400), x+156, fy+17.5, 12, 400, c.p.Sub)
		} else {
			c.opticalText(c.ellipsis(status, w, 12, 400), x, fy+17.5, 12, 400, c.p.Sub)
		}
	}
	if s.WorkspaceClosing && canManage {
		c.rr(x, y, w, 60, 16, c.p.Paper)
		c.opticalText("Close the current desktop?", x+12, y+17, 14, 620, c.p.Ink)
		c.opticalText(c.ellipsis("Open windows move to another desktop.", w-186, 12, 400), x+12, y+38, 12, 400, c.p.Sub)
		c.bloomAction(model.Rect{X: x + w - 154, Y: y + 12, W: 71, H: 36}, "workspace:close-cancel", "Cancel", "", c.p.Soft, c.p.Ink)
		c.bloomAction(model.Rect{X: x + w - 77, Y: y + 12, W: 65, H: 36}, "workspace:close", "Close", "", fill, ink)
		y += 68
	}
	if !s.Workspaces.Available || len(groups) == 0 {
		q := model.Rect{X: x, Y: y, W: w, H: max(60, fy-y-9)}
		c.rr(q.X, q.Y, q.W, q.H, 20, c.p.Paper)
		label := "No desktop information"
		if s.WorkspaceLoading {
			label = "Checking open desktops…"
		}
		c.opticalCentered(label, q.X+q.W/2, q.Y+q.H/2, 15, 550, c.p.Sub)
		return
	}
	if moving {
		c.opticalText("1. Choose a window", x, y+11, 14, 650, c.p.Ink)
		y += 24
		area := model.Rect{X: x, Y: y, W: w, H: min(118., max(46., fy-y-132))}
		c.rr(area.X, area.Y, area.W, area.H, 17, c.p.Paper)
		capacity := max(1, int((area.H-8)/35))
		maxScroll := max(0, len(current.Windows)-capacity)
		off := min(s.WorkspaceWindowScroll, maxScroll)
		c.scrolls = append(c.scrolls, ScrollRegion{area, "@workspaces-windows", maxScroll})
		for i := off; i < len(current.Windows) && i < off+capacity; i++ {
			v := current.Windows[i].Ref
			q := model.Rect{X: x + 5, Y: y + 4 + float64(i-off)*35, W: w - 10, H: 34}
			act := "workspace:select:" + v.ActionID()
			finish := c.beginPress(q, act)
			if s.WorkspaceSelected == v.ActionID() {
				c.rr(q.X, q.Y, q.W, q.H, 12, c.p.Active)
			} else if s.Hover == act {
				c.rr(q.X, q.Y, q.W, q.H, 12, c.p.Soft)
			}
			c.icon("monitor", q.X+10, q.Y+8, 18, c.p.Ink)
			c.opticalText(c.ellipsis(v.Title, q.W-64, 13, 500), q.X+36, q.Y+17, 13, 500, c.p.Ink)
			if s.WorkspaceSelected == v.ActionID() {
				c.icon("check", q.Right()-26, q.Y+8, 18, c.p.Ink)
			}
			finish()
			c.hit(q, act, v.Title)
		}
		y = area.Bottom() + 13
		c.opticalText("2. Choose a destination", x, y+11, 14, 650, c.p.Ink)
		y += 25
	}
	cols := 3
	if w < 525 {
		cols = 2
	}
	if w < 290 {
		cols = 1
	}
	cw := (w - float64(cols-1)*9) / float64(cols)
	area := model.Rect{X: x, Y: y, W: w, H: max(1, fy-y-8)}
	cardH := min(117., max(61., area.H))
	rowCap := max(1, int((area.H+9)/(cardH+9)))
	maxScroll := max(0, (len(groups)+cols-1)/cols-rowCap)
	off := min(s.WorkspaceScroll, maxScroll) * cols
	c.scrolls = append(c.scrolls, ScrollRegion{area, "@workspaces", maxScroll})
	for i := off; i < len(groups) && i < off+rowCap*cols; i++ {
		g := groups[i]
		j := i - off
		q := model.Rect{X: x + float64(j%cols)*(cw+9), Y: y + float64(j/cols)*(cardH+9), W: cw, H: cardH}
		act := ""
		if canManage && !g.Current {
			act = "workspace:switch:" + g.Key
			if moving {
				act = "workspace:target:" + g.Key
			}
		}
		finish := func() {}
		if act != "" {
			finish = c.beginPress(q, act)
		}
		bg := c.p.Paper
		selected := g.Current || (moving && s.WorkspaceTarget == g.Key)
		if selected {
			bg = c.p.Active
		} else if act != "" && s.Hover == act {
			bg = c.p.Soft
		}
		c.rr(q.X, q.Y, q.W, q.H, 16, bg)
		label := g.Label()
		if g.Ordinal == 0 {
			if g.Current {
				label = "Current desktop"
			} else {
				label = "Other desktop"
			}
		}
		c.opticalText(c.ellipsis(label, q.W-46, 14, 650), q.X+12, q.Y+18, 14, 650, c.p.Ink)
		if g.Current || (moving && s.WorkspaceTarget == g.Key) {
			c.icon("check", q.Right()-27, q.Y+10, 17, c.p.Ink)
		}
		if q.H >= 85 {
			n := min(3, len(g.Windows))
			for k := 0; k < n; k++ {
				wx := q.X + 12 + float64(k)*23
				c.rr(wx, q.Y+36+float64(k%2)*4, 39, 29, 6, c.p.Chrome)
				c.icon("monitor", wx+11, q.Y+42+float64(k%2)*4, 17, c.p.Sub)
			}
			if n == 0 {
				c.icon("monitor", q.X+14, q.Y+40, 25, c.p.Sub)
			}
		}
		c.opticalText(workspaceCount(len(g.Windows)), q.X+12, q.Bottom()-14, 12, 500, c.p.Ink)
		finish()
		if act != "" {
			c.hit(q, act, label)
		}
	}
}

func workspaceCount(n int) string {
	if n == 1 {
		return "1 window"
	}
	return fmt.Sprintf("%d windows", n)
}
