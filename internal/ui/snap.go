package ui

import (
	"github.com/ryandaaa/wingo/internal/model"
)

func (c *canvas) snapPanel() {
	r := c.panelRect(true, 552, 392)
	c.panel(r)
	c.opticalText("Arrange window", r.X+20, r.Y+37, 18, 650, c.p.Ink)
	// Target identity belongs below the toolbar, not in a stacked title.
	c.opticalText(c.ellipsis(c.s.SnapTitle, r.W-40, 13, 500), r.X+20, r.Y+66, 13, 500, c.p.Sub)
	if c.s.IndependentDock() {
		c.bloomAction(model.Rect{X: r.Right() - 190, Y: r.Y + 19, W: 172, H: 36}, "tile:panel", "Automatic tiling", "layout-grid", c.p.Paper, c.p.Ink)
	}
	x, y := r.X+18, r.Y+84
	gap := 8.
	kw := (r.W - 36 - 3*gap) / 4
	kh := min(82., (r.H-129-2*gap)/3)
	for i, v := range model.SnapChoices {
		xx, yy := x+float64(i%4)*(kw+gap), y+float64(i/4)*(kh+gap)
		tile := model.Rect{X: xx, Y: yy, W: kw, H: kh}
		finish := c.beginPress(tile, "snap:apply:"+v.ID)
		colored := c.p.Paper
		if c.s.Hover == "snap:apply:"+v.ID {
			colored = c.p.Soft
		}
		c.rr(tile.X, tile.Y, tile.W, tile.H, 14, colored)
		mw, mh := min(tile.W-26, 64.), max(14., tile.H-36)
		bx, by := tile.X+(tile.W-mw)/2, tile.Y+8
		c.rr(bx, by, mw, mh, 6, c.p.Soft)
		c.rr(bx+mw*v.X+2, by+mh*v.Y+2, max(1, mw*v.W-4), max(1, mh*v.H-4), 4, c.p.Active)
		c.center(c.ellipsis(v.Label, tile.W-7, 11, 400), xx+kw/2, yy+kh-10, 11, 400, c.p.Ink)
		finish()
		c.hit(tile, "snap:apply:"+v.ID, v.Label)
	}
	if c.s.SnapUndo {
		c.button(model.Rect{X: r.X + 18, Y: r.Bottom() - 35, W: 172, H: 28}, "snap:undo", "Undo last move", "arrow-left", c.p.Paper)
	}
	if c.s.IndependentDock() {
		label := "Drag snap off"
		if c.s.DragSnapEnabled {
			label = "Drag snap on"
		}
		c.bloomAction(model.Rect{X: r.Right() - 225, Y: r.Bottom() - 37, W: 132, H: 30}, "tile:drag-snap", label, "monitor", c.p.Soft, c.p.Ink)
	}
	c.button(model.Rect{X: r.Right() - 83, Y: r.Bottom() - 35, W: 66, H: 28}, "panel:Snap", "Close", "", "")
}
func snapChoose(w model.WindowRef) string { return "snap:choose:" + w.ActionID() }

func (c *canvas) drawDragSnapPreview() {
	r := c.s.DragSnapPreview
	r.X += 7
	r.Y += 7
	r.W -= 14
	r.H -= 14
	if r.W <= 0 || r.H <= 0 {
		return
	}
	c.dc.SetRGBA(.55, .72, .62, .25)
	if c.s.Dark {
		c.dc.SetRGBA(.72, .67, .82, .26)
	}
	c.dc.DrawRoundedRectangle(r.X, r.Y, r.W, r.H, 16)
	c.dc.Fill()
	c.dc.SetRGBA(.78, .94, .86, .8)
	if c.s.Dark {
		c.dc.SetRGBA(.82, .78, .97, .8)
	}
	c.dc.SetLineWidth(2)
	c.dc.DrawRoundedRectangle(r.X, r.Y, r.W, r.H, 16)
	c.dc.Stroke()
	c.paintTop = min(c.paintTop, r.Y-2)
}
