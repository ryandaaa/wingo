package ui

import (
	"github.com/ryandaaa/wingo/internal/model"
	"strings"
)

// Real group titles come from Win32 EnumWindows. No fabricated previews.
func (c *canvas) windowGroup() {
	group := c.s.WindowGroups[c.s.GroupName]
	if c.s.GroupPreview && c.s.IndependentDock() && len(group) > 0 {
		c.windowGroupCards(group)
		return
	}
	height := 100 + float64(min(7, len(group)))*46
	r := c.panelRect(true, 420, height)
	if c.s.IndependentDock() {
		r.X = c.s.WindowGroupPanelX(c.w, c.h, r.W)
	}
	c.panel(r)
	x, y := r.X+18, r.Y+18
	c.txt(c.ellipsis(c.s.AppPresentation(c.s.GroupName), r.W-126, 17, 750), x, y+18, 17, 750, c.p.Ink)
	if c.s.IndependentDock() && len(group) > 0 {
		c.bloomAction(model.Rect{X: r.Right() - 101, Y: y - 2, W: 83, H: 31}, "group:preview-toggle", "Preview", "", c.p.Soft, c.p.Ink)
	}
	y += 40
	if len(group) == 0 {
		c.txt("No open windows", x, y+18, 14, 400, c.p.Sub)
		return
	}
	visible := max(1, int((r.Bottom()-y-12)/44))
	limit := max(0, len(group)-visible)
	start := min(max(0, c.s.PanelScroll), limit)
	c.scrolls = append(c.scrolls, ScrollRegion{Rect: model.Rect{X: x, Y: y, W: r.W - 36, H: r.Bottom() - y}, Path: "@panel", Limit: limit})
	for i, w := range group[start:] {
		if i >= visible {
			break
		}
		yy := y + float64(i)*44
		title := w.PresentationTitle()
		if title == "" {
			title = w.Name
		}
		width := r.W - 36
		if c.s.IndependentDock() {
			if w.Token != "" {
				width -= 44
				c.button(model.Rect{X: x + width + 4, Y: yy, W: 40, H: 40}, "window-menu:"+w.ActionID(), "", "more-horizontal", c.p.Paper)
				if w.CanResize {
					width -= 44
					c.button(model.Rect{X: x + width + 4, Y: yy, W: 40, H: 40}, snapChoose(w), "", "layout-grid", c.p.Paper)
				}
			} else {
				width -= 45
				c.button(model.Rect{X: x + width + 5, Y: yy, W: 40, H: 40}, snapChoose(w), "", "layout-grid", c.p.Soft)
			}
		}
		bg := c.p.Paper
		if w.ActionID() == c.s.GroupSelection {
			bg = c.p.Active
		}
		icon := "monitor"
		if w.Minimized {
			icon = "minus"
		}
		c.rowButton(model.Rect{X: x, Y: yy, W: width, H: 40}, windowAction(w), c.ellipsis(title, width-49, 14, 400), icon, bg)
	}
}
func windowAction(w model.WindowRef) string { return "activate-window:" + w.ActionID() }

func (c *canvas) windowGroupCards(group []model.WindowRef) {
	r := c.panelRect(true, min(900., float64(min(3, len(group)))*250+36), 253)
	r.X = c.s.WindowGroupPanelX(c.w, c.h, r.W)
	c.panel(r)
	x, y, w := r.X+16, r.Y+14, r.W-32
	c.opticalText(c.ellipsis(c.s.AppPresentation(c.s.GroupName), w-104, 18, 650), x, y+17, 18, 650, c.p.Ink)
	c.bloomAction(model.Rect{X: r.Right() - 88, Y: y, W: 72, H: 33}, "group:preview-toggle", "List", "", c.p.Soft, c.p.Ink)
	y += 44
	count := max(1, min(min(3, len(group)), int((w+8)/177)))
	cw := (w - float64(count-1)*8) / float64(count)
	ch := max(1, r.Bottom()-y-15)
	off := min(max(0, c.s.PanelScroll), max(0, len(group)-count))
	c.scrolls = append(c.scrolls, ScrollRegion{Rect: model.Rect{X: x, Y: y, W: w, H: ch}, Path: "@panel", Limit: max(0, len(group)-count)})
	for i := 0; i < count; i++ {
		v := group[off+i]
		q := model.Rect{X: x + float64(i)*(cw+8), Y: y, W: cw, H: ch}
		bg := c.p.Paper
		if v.ActionID() == c.s.GroupSelection {
			bg = c.p.Soft
		}
		if c.s.Hover == windowAction(v) || c.s.Hover == "live-window:"+v.ActionID() {
			bg = c.p.Active
		}
		c.rr(q.X, q.Y, q.W, q.H, 17, bg)
		preview := model.Rect{X: q.X + 9, Y: q.Y + 9, W: q.W - 18, H: max(1, q.H-60)}
		c.rr(preview.X, preview.Y, preview.W, preview.H, 10, c.p.Chrome)
		cx, cy := preview.X+preview.W/2, preview.Y+preview.H/2
		if im := c.s.GroupPreviewFixtures[v.ActionID()]; im != nil {
			c.drawThumbnail(im, model.Rect{X: preview.X + 4, Y: preview.Y + 4, W: preview.W - 8, H: preview.H - 8})
		} else if preview.H > 38 {
			c.icon("monitor", cx-14, cy-24, 28, c.p.Sub)
			label := "Live preview"
			if c.s.GroupPreviewUnavailable[v.ActionID()] {
				label = "Preview unavailable"
			}
			c.opticalCentered(c.ellipsis(label, preview.W-12, 12, 400), cx, cy+21, 12, 400, c.p.Sub)
		}
		// Preview is a distinct clickable target so the native host can locate its
		// exact physical rectangle from the actual rendered frame.
		c.hit(preview, "live-window:"+v.ActionID(), v.PresentationTitle())
		by := q.Bottom() - 24
		tw := q.W - 83
		if !v.CanResize {
			tw += 33
		}
		c.opticalText(c.ellipsis(v.PresentationTitle(), tw, 13, 560), q.X+10, by, 13, 560, c.p.Ink)
		c.hit(model.Rect{X: q.X + 5, Y: by - 19, W: tw + 8, H: 38}, windowAction(v), v.PresentationTitle())
		c.button(model.Rect{X: q.Right() - 38, Y: by - 16, W: 30, H: 32}, "window-menu:"+v.ActionID(), "", "more-horizontal", c.p.Chrome)
		if v.CanResize {
			c.button(model.Rect{X: q.Right() - 72, Y: by - 16, W: 30, H: 32}, snapChoose(v), "", "layout-grid", c.p.Chrome)
		}
	}
}

func (c *canvas) switcherNativeIcon(w model.WindowRef, x, y, size float64) bool {
	if icon, ok := model.SwitcherIconApp(w); ok {
		if c.nativeIcon(icon.Name, x, y, size) {
			return true
		}
		installed := c.s.App(w.Name)
		if (icon.Path != "" && strings.EqualFold(installed.Path, icon.Path)) || (icon.AUMID != "" && strings.EqualFold(installed.AUMID, icon.AUMID)) {
			return c.nativeIcon(w.Name, x, y, size)
		}
		return false
	}
	return c.nativeIcon(w.Name, x, y, size)
}
func (c *canvas) windowSwitcher() {
	group := c.s.SwitcherWindows
	if len(group) == 0 {
		return
	}
	n := max(1, min(3, min(len(group), int((c.w-48)/205))))
	width := min(c.w-28, float64(n)*284+36)
	height := min(236., c.h-32)
	r := model.Rect{X: (c.w - width) / 2, Y: (c.h - height) / 2, W: width, H: height}
	c.panel(r)
	off := min(max(0, c.s.SwitcherIndex/n*n), max(0, len(group)-n))
	cw := (width - 32 - float64(n-1)*8) / float64(n)
	for i := 0; i < n && off+i < len(group); i++ {
		w := group[off+i]
		q := model.Rect{X: r.X + 16 + float64(i)*(cw+8), Y: r.Y + 16, W: cw, H: height - 32}
		bg, radius := c.p.Paper, 16.
		if off+i == c.s.SwitcherIndex {
			bg = c.p.Active
			radius = 27
		}
		c.rr(q.X, q.Y, q.W, q.H, radius, bg)
		preview := model.Rect{X: q.X + 8, Y: q.Y + 8, W: q.W - 16, H: max(1, q.H-57)}
		c.rr(preview.X, preview.Y, preview.W, preview.H, 12, c.p.Chrome)
		if im := c.s.GroupPreviewFixtures[w.ActionID()]; im != nil {
			c.drawThumbnail(im, preview)
		} else {
			if !c.switcherNativeIcon(w, preview.X+preview.W/2-17, preview.Y+preview.H/2-24, 34) {
				c.icon("monitor", preview.X+preview.W/2-14, preview.Y+preview.H/2-24, 28, c.p.Sub)
			}
			label := "Live preview"
			if c.s.GroupPreviewUnavailable[w.ActionID()] {
				label = "Preview unavailable"
			}
			c.opticalCentered(c.ellipsis(label, preview.W-12, 12, 500), preview.X+preview.W/2, preview.Y+preview.H/2+20, 12, 500, c.p.Sub)
		}
		c.hit(preview, "live-window:"+w.ActionID(), w.PresentationTitle())
		if !c.switcherNativeIcon(w, q.X+13, q.Bottom()-37, 24) {
			c.icon("monitor", q.X+13, q.Bottom()-37, 24, c.p.Ink)
		}
		c.opticalText(c.ellipsis(w.PresentationTitle(), q.W-57, 14, 620), q.X+46, q.Bottom()-25, 14, 620, c.p.Ink)
		c.hit(model.Rect{X: q.X, Y: q.Bottom() - 48, W: q.W, H: 48}, windowAction(w), w.PresentationTitle())
	}
}
