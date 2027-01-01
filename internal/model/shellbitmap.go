package model

import (
	"errors"
	"image"
)

// ShellBitmap converts a bounded, top-down BGRA thumbnail into Go's
// premultiplied RGBA. HBITMAP does not describe alpha encoding. Match the
// upstream whole-image test: evidence of RGB > partial alpha indicates
// straight alpha; otherwise preserve premultiplied pixels. GDI bitmaps with
// no alpha have their RGB rendered opaque, as in the Windows plain copy.
// These dimensions are the bitmap preview's dimensions, never the file's.
func ShellBitmap(pixels []byte, width, height int) (*image.RGBA, error) {
	if width < 1 || height < 1 || width > thumbnailEdge || height > thumbnailEdge || len(pixels) != width*height*4 {
		return nil, errors.New("invalid cached thumbnail dimensions")
	}
	hasAlpha, straight := false, false
	for i := 0; i < len(pixels); i += 4 {
		a := pixels[i+3]
		if a != 0 {
			hasAlpha = true
		}
		if a > 0 && a < 255 && (pixels[i] > a || pixels[i+1] > a || pixels[i+2] > a) {
			straight = true
		}
	}
	r := image.NewRGBA(image.Rect(0, 0, width, height))
	for i := 0; i < len(pixels); i += 4 {
		b, g, c, a := pixels[i], pixels[i+1], pixels[i+2], pixels[i+3]
		if !hasAlpha {
			a = 255
		} else if a == 0 {
			b, g, c = 0, 0, 0
		} else if straight {
			b = uint8((uint16(b)*uint16(a) + 127) / 255)
			g = uint8((uint16(g)*uint16(a) + 127) / 255)
			c = uint8((uint16(c)*uint16(a) + 127) / 255)
		}
		r.Pix[i], r.Pix[i+1], r.Pix[i+2], r.Pix[i+3] = c, g, b, a
	}
	return r, nil
}
