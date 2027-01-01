package ui

import (
	"image"
	"image/draw"
	"math"

	"github.com/ryandaaa/wingo/internal/model"
	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/math/f64"
)

// beginPress captures only the affected control before it paints. While the
// pressure tween is active, compress that painted surface around its center;
// the layout, hit area, neighboring controls and underlying pixels are stable.
// No allocation or raster pass is needed for resting controls or reduced motion.
func (c *canvas) beginPress(r model.Rect, action string) func() {
	if c.s == nil || c.im == nil || c.scale <= 0 || r.W < 8 || r.H < 8 {
		return noPress
	}
	level := c.pressLevel(action)
	if level <= .005 {
		return noPress
	}
	inset := min(1.5, min(r.W, r.H)*.025) * level * c.scale
	b := image.Rect(int(math.Floor(r.X*c.scale)), int(math.Floor(r.Y*c.scale)), int(math.Ceil(r.Right()*c.scale)), int(math.Ceil(r.Bottom()*c.scale)))
	// Do not distort half-visible items at a viewport or screen edge.
	if b.Empty() || !b.In(c.im.Bounds()) || b.Dx()*b.Dy() > 250000 {
		return noPress
	}
	before := image.NewRGBA(b)
	draw.Draw(before, b, c.im, b.Min, draw.Src)
	return func() {
		p := image.NewRGBA(b)
		draw.Draw(p, b, c.im, b.Min, draw.Src)
		draw.Draw(c.im, b, before, b.Min, draw.Src)
		cx := float64(b.Min.X+b.Max.X) / 2
		cy := float64(b.Min.Y+b.Max.Y) / 2
		sx := 1 - 2*inset/float64(b.Dx())
		sy := 1 - 2*inset/float64(b.Dy())
		// Fractional-pixel scale avoids a visible one-pixel jump at 100% DPI.
		xdraw.BiLinear.Transform(c.im, f64.Aff3{sx, 0, cx * (1 - sx), 0, sy, cy * (1 - sy)}, p, b, draw.Src, nil)
	}
}

func noPress() {}
