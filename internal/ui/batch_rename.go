package ui

import (
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
)

func (c *canvas) batchRenamePanel() {
	r := c.panelRect(false, 500, min(620., max(310., 204.+48.*float64(len(c.s.BatchRename.Entries)))))
	c.panel(r)
	c.txt("Rename files", r.X+20, r.Y+36, 21, 700, c.p.Ink)
	c.button(model.Rect{X: r.Right() - 48, Y: r.Y + 10, W: 36, H: 36}, "batch-rename:close", "", "x", "")
	if r.H < 265 || r.W < 260 {
		c.txt(c.ellipsis("Enlarge the window to preview names", r.W-40, 13, 400), r.X+20, r.Y+68, 13, 400, c.p.Sub)
		return
	}
	c.txt("Name prefix", r.X+20, r.Y+62, 13, 600, c.p.Sub)
	input := model.Rect{X: r.X + 18, Y: r.Y + 72, W: r.W - 36, H: 42}
	c.rr(input.X, input.Y, input.W, input.H, 19, c.p.Paper)
	c.editText(c.s.BatchRename.Prefix, input.X+12, c.opticalBaseline(input.Y+input.H/2, 15, 400), input.W-24, 15, c.p.Ink, c.p.Active, c.s.Focus == "batch-rename")
	c.hit(input, "focus:batch-rename", "Name prefix")
	plan, err := c.s.BatchRename.Plan()
	top := r.Y + 130
	bottom := r.Bottom() - 72
	visible := max(0, int((bottom-top)/48))
	if err == nil && visible > 0 {
		limit := max(0, len(plan)-visible)
		start := min(c.s.PanelScroll, limit)
		c.scrolls = append(c.scrolls, ScrollRegion{model.Rect{X: r.X + 12, Y: top, W: r.W - 24, H: bottom - top}, "@panel", limit})
		for i, v := range plan[start:min(len(plan), start+visible)] {
			y := top + float64(i)*48
			c.rr(r.X+16, y, r.W-32, 45, 12, c.p.Paper)
			c.txt(c.ellipsis(v.Entry.Name, r.W-55, 12, 400), r.X+26, y+16, 12, 400, c.p.Sub)
			c.txt(c.ellipsis(v.Name, r.W-55, 15, 600), r.X+26, y+35, 15, 600, c.p.Ink)
		}
	} else if err != nil {
		c.txt(c.ellipsis(err.Error(), r.W-40, 13, 400), r.X+20, top+18, 13, 400, c.p.Sub)
	}
	c.txt("Existing files are never overwritten.", r.X+20, r.Bottom()-56, 12, 400, c.p.Sub)
	if err == nil && visible > 0 && c.s.BatchRenamePathsMatch() {
		c.button(model.Rect{X: r.X + 18, Y: r.Bottom() - 48, W: r.W - 36, H: 38}, "batch-rename:apply", fmt.Sprintf("Rename %d files", len(plan)), "check", c.p.Active)
	} else {
		c.rr(r.X+18, r.Bottom()-48, r.W-36, 38, 18, c.p.Paper)
		c.opticalCentered("Check selected files", r.X+r.W/2, r.Bottom()-24, 14, 500, c.p.Sub)
	}
}
