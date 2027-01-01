package ui

import (
	"github.com/ryandaaa/wingo/internal/model"
)

func (c *canvas) driveList(r model.Rect) {
	c.txt("Devices and drives", r.X, r.Y+22, 18, 750, c.p.Ink)
	y := r.Y + 39
	if c.s.DrivesLoading {
		c.txt("Reading drives…", r.X+10, y+30, 14, 400, c.p.Sub)
		return
	}
	if c.s.DrivesError != "" {
		c.txt(c.ellipsis(c.s.DrivesError, r.W-12, 14, 400), r.X+5, y+30, 14, 400, c.p.Sub)
		return
	}
	if len(c.s.Drives) == 0 {
		c.txt("No drives available", r.X+10, y+30, 14, 400, c.p.Sub)
		return
	}
	cols := max(1, int(r.W/240))
	w := r.W/float64(cols) - 9
	for i, d := range c.s.Drives {
		x := r.X + float64(i%cols)*(w+9)
		yy := y + float64(i/cols)*99
		if yy+87 > r.Bottom() {
			break
		}
		rr := model.Rect{X: x, Y: yy, W: w, H: 88}
		c.rr(x, yy, w, 88, 16, c.p.Chrome)
		c.icon("monitor", x+12, yy+16, 31, c.p.Ink)
		c.txt(c.ellipsis(d.Kind+" ("+d.Label+")", w-56, 14, 620), x+52, yy+24, 14, 620, c.p.Ink)
		if d.SpaceKnown {
			bw := w - 64
			c.rr(x+52, yy+35, bw, 8, 4, c.p.Soft)
			c.rr(x+52, yy+35, bw*float64(d.Capacity-d.Available)/float64(d.Capacity), 8, 4, c.p.Primary)
			c.txt(c.ellipsis(bytesLabel(d.Available)+" free of "+bytesLabel(d.Capacity), bw, 11, 400), x+52, yy+62, 11, 400, c.p.Sub)
		} else {
			c.txt("Space not measured", x+52, yy+53, 12, 400, c.p.Sub)
		}
		c.hit(rr, "external-folder:"+d.Path, d.Path)
	}
}
