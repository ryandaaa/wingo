package ui

import (
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
)

func (c *canvas) tilingPanel() {
	r := c.panelRect(true, 610, 510)
	c.panel(r)
	s := c.s
	cfg := s.TilingConfig.Clean()
	if cfg.Ratio == 20 && s.TilingConfig.Ratio == 0 {
		cfg = model.TileConfigDefault()
	}
	x, y, w := r.X+19, r.Y+16, r.W-38
	c.trackedText("Automatic tiling", x, c.opticalBaseline(y+19, 21, 640), 21, 640, -.65, c.p.Ink)
	label := "Start tiling"
	icon := "layout-grid"
	if s.TilingActive {
		label, icon = "Stop & restore", "arrow-left"
	}
	fill, ink := c.p.Active, c.p.Ink
	if s.Dark {
		fill, ink = c.p.Pop, c.p.Paper
	}
	c.bloomAction(model.Rect{X: r.Right() - 177, Y: y + 1, W: 158, H: 36}, "tile:toggle", label, icon, fill, ink)
	y += 49
	cw := (w - 8) / 2
	for i, v := range []struct{ mode, desc, action string }{{"Dwindle", "Balanced splits", "tile:dwindle"}, {"Master", "Main + stack", "tile:master"}} {
		q := model.Rect{X: x + float64(i)*(cw+8), Y: y, W: cw, H: 111}
		finish := c.beginPress(q, v.action)
		fill := c.p.Paper
		if cfg.Mode == v.mode {
			fill = c.p.Soft
		}
		c.rr(q.X, q.Y, q.W, q.H, 20, fill)
		// Draw the real layout algorithm's miniature, not hardcoded decorative cards.
		inner := model.Rect{X: q.X + 12, Y: q.Y + 11, W: min(114., q.W*.43), H: 89}
		c.rr(inner.X, inner.Y, inner.W, inner.H, 14, c.p.Chrome)
		sample := []model.TileWindow{{ID: 1}, {ID: 2}, {ID: 3}, {ID: 4}, {ID: 5}}
		out, _ := model.TileLayout(model.Bounds{Left: 0, Top: 0, Right: 1000, Bottom: 700}, sample, model.TileConfig{Mode: v.mode, Gap: 30, Ratio: cfg.Ratio})
		for n, p := range out {
			a := p.Bounds
			col := c.p.Sub
			if n == 0 {
				col = c.p.Active
				if s.Dark {
					col = c.p.Pop
				}
			} else if cfg.Mode == v.mode {
				col = c.p.Pop
				if s.Dark {
					col = blendColor(c.p.Sub, c.p.Chrome, .35)
				}
			}
			sx, sy := inner.W/1000, inner.H/700
			c.rr(inner.X+float64(a.Left)*sx, inner.Y+float64(a.Top)*sy, float64(a.Width())*sx, float64(a.Height())*sy, 5, col)
		}
		tx := inner.Right() + 11
		c.opticalText(v.mode, tx, q.Y+40, 16, 630, c.p.Ink)
		c.opticalText(c.ellipsis(v.desc, q.Right()-tx-10, 12, 400), tx, q.Y+64, 12, 400, c.p.Sub)
		if cfg.Mode == v.mode {
			c.icon("check", q.Right()-29, q.Y+13, 16, c.p.Ink)
		}
		finish()
		c.hit(q, v.action, v.mode)
	}
	y += 121
	for i, v := range []struct{ label, value, down, up string }{{"Gap", fmt.Sprintf("%d px", cfg.Gap), "tile:gap-minus", "tile:gap-plus"}, {"Main split", fmt.Sprintf("%d%%", cfg.Ratio), "tile:ratio-minus", "tile:ratio-plus"}} {
		q := model.Rect{X: x + float64(i)*(cw+8), Y: y, W: cw, H: 43}
		c.rr(q.X, q.Y, q.W, q.H, 14, c.p.Paper)
		c.opticalText(v.label, q.X+12, q.Y+21.5, 13, 550, c.p.Ink)
		c.button(model.Rect{X: q.Right() - 115, Y: q.Y + 5, W: 32, H: 33}, v.down, "", "minus", c.p.Soft)
		c.opticalCentered(v.value, q.Right()-60, q.Y+21.5, 13, 550, c.p.Ink)
		c.button(model.Rect{X: q.Right() - 38, Y: q.Y + 5, W: 32, H: 33}, v.up, "", "plus", c.p.Soft)
	}
	y += 54
	c.opticalText("Windows on this display", x+2, y+12, 14, 630, c.p.Ink)
	c.rightText(fmt.Sprintf("%d windows", len(s.TilingWindows)), r.Right()-22, c.opticalBaseline(y+12, 12, 400), 12, 400, c.p.Sub)
	y += 27
	footer := r.Bottom() - 55
	visible := max(1, int((footer-y)/43))
	limit := max(0, len(s.TilingWindows)-visible)
	start := min(s.TilingScroll, limit)
	c.scrolls = append(c.scrolls, ScrollRegion{model.Rect{X: x, Y: y, W: w, H: max(1, footer-y)}, "@tiling", limit})
	if len(s.TilingWindows) == 0 {
		c.icon("monitor", x+10, y+9, 24, c.p.Sub)
		c.opticalText("No resizable windows on this monitor", x+47, y+22, 13, 400, c.p.Sub)
	}
	for i := start; i < min(len(s.TilingWindows), start+visible); i++ {
		v := s.TilingWindows[i]
		yy := y + float64(i-start)*43
		c.rr(x, yy, w, 40, 12, c.p.Paper)
		c.icon("monitor", x+12, yy+10.5, 19, c.p.Sub)
		c.opticalText(c.ellipsis(v.Name, w-186, 13, 500), x+41, yy+20, 13, 500, c.p.Ink)
		if !v.Floating {
			c.button(model.Rect{X: x + w - 127, Y: yy + 4, W: 32, H: 32}, "tile:promote:"+v.Action, "", "arrow-up", c.p.Soft)
		}
		fill := c.p.Soft
		label := "Tile"
		if v.Floating {
			label = "Floating"
			fill = c.p.Chrome
		}
		c.bloomAction(model.Rect{X: x + w - 90, Y: yy + 4, W: 84, H: 32}, "tile:float:"+v.Action, label, map[bool]string{true: "square", false: "check"}[v.Floating], fill, c.p.Ink)
	}
	status := s.TilingStatus
	if status == "" {
		status = "Original positions saved for this session"
	}
	c.opticalText(c.ellipsis(status, w-130, 12, 400), x, r.Bottom()-28, 12, 400, c.p.Sub)
	if s.TilingActive {
		c.bloomAction(model.Rect{X: r.Right() - 136, Y: r.Bottom() - 44, W: 117, H: 32}, "tile:arrange", "Arrange now", "refresh-cw", c.p.Soft, c.p.Ink)
	} else if s.TilingStatus != "" {
		c.bloomAction(model.Rect{X: r.Right() - 136, Y: r.Bottom() - 44, W: 117, H: 32}, "tile:restore", "Recover", "arrow-left", c.p.Soft, c.p.Ink)
	}
}
