package raster

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"testing"
)

// Original upstream span formula serves as the equivalence oracle.
func legacySpan(im *image.RGBA, op draw.Op, c color.Color, s Span) {
	b := im.Bounds()
	if s.Y < b.Min.Y || s.Y >= b.Max.Y {
		return
	}
	x0, x1 := s.X0, s.X1
	if x0 < b.Min.X {
		x0 = b.Min.X
	}
	if x1 > b.Max.X {
		x1 = b.Max.X
	}
	if x0 >= x1 {
		return
	}
	cr, cg, cb, ca := c.RGBA()
	const m = 1<<16 - 1
	for x := x0; x < x1; x++ {
		i := im.PixOffset(x, s.Y)
		ma := s.Alpha
		if op == draw.Over {
			a := (m - ca*ma/m) * 0x101
			im.Pix[i] = uint8((uint32(im.Pix[i])*a + cr*ma) / m >> 8)
			im.Pix[i+1] = uint8((uint32(im.Pix[i+1])*a + cg*ma) / m >> 8)
			im.Pix[i+2] = uint8((uint32(im.Pix[i+2])*a + cb*ma) / m >> 8)
			im.Pix[i+3] = uint8((uint32(im.Pix[i+3])*a + ca*ma) / m >> 8)
		} else {
			im.Pix[i] = uint8(cr * ma / m >> 8)
			im.Pix[i+1] = uint8(cg * ma / m >> 8)
			im.Pix[i+2] = uint8(cb * ma / m >> 8)
			im.Pix[i+3] = uint8(ca * ma / m >> 8)
		}
	}
}
func TestOpaqueFastSpanExact(t *testing.T) {
	for _, op := range []draw.Op{draw.Over, draw.Src} {
		for _, c := range []color.Color{color.RGBA{19, 133, 242, 255}, color.RGBA{0, 0, 0, 255}, color.RGBA{255, 255, 255, 255}, color.RGBA{17, 30, 60, 120}, color.NRGBA64{100, 53315, 40122, 65535}} {
			for _, alpha := range []uint32{0, 1, 127, 32768, 65534, 65535} {
				for _, width := range []int{1, 2, 3, 4, 7, 16, 65, 511, 1920} {
					a, b := image.NewRGBA(image.Rect(-5, -2, 1930, 4)), image.NewRGBA(image.Rect(-5, -2, 1930, 4))
					for i := range a.Pix {
						a.Pix[i] = byte(i*79 + 37)
						b.Pix[i] = a.Pix[i]
					}
					av := a.SubImage(image.Rect(2, 0, 1924, 3)).(*image.RGBA)
					bv := b.SubImage(image.Rect(2, 0, 1924, 3)).(*image.RGBA)
					p := NewRGBAPainter(av)
					p.Op = op
					p.SetColor(c)
					spans := []Span{{-1, 0, width, alpha}, {0, 1, 1 + width, alpha}, {1, 2, 2 + width, alpha}, {2, 1921, 1930, alpha}, {3, 0, width, alpha}}
					p.Paint(spans, true)
					for _, s := range spans {
						legacySpan(bv, op, c, s)
					}
					if !bytes.Equal(a.Pix, b.Pix) {
						t.Fatalf("mismatch op=%v color=%v alpha=%d width=%d", op, c, alpha, width)
					}
				}
			}
		}
	}
}
