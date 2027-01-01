package native

import (
	"image"
	"testing"
)

// This retains the exact previous presenter loop solely as a measured baseline.
func copyBGRALegacy(im *image.RGBA, dst []byte, top int, opaque bool) {
	if opaque {
		for y := 0; y < im.Bounds().Dy(); y++ {
			for x := 0; x < im.Bounds().Dx(); x++ {
				i := y*im.Stride + x*4
				j := (y*im.Bounds().Dx() + x) * 4
				dst[j], dst[j+1], dst[j+2], dst[j+3] = im.Pix[i+2], im.Pix[i+1], im.Pix[i], 255
			}
		}
		return
	}
	for y := max(0, min(top, im.Bounds().Dy())); y < im.Bounds().Dy(); y++ {
		for x := 0; x < im.Bounds().Dx(); x++ {
			i := y*im.Stride + x*4
			j := (y*im.Bounds().Dx() + x) * 4
			dst[j], dst[j+1], dst[j+2], dst[j+3] = im.Pix[i+2], im.Pix[i+1], im.Pix[i], im.Pix[i+3]
		}
	}
}

func BenchmarkPresentationPixels(b *testing.B) {
	im := image.NewRGBA(image.Rect(0, 0, 1920, 1080))
	dst := make([]byte, len(im.Pix))
	for _, mode := range []struct {
		name   string
		top    int
		opaque bool
	}{
		{"opaque-full", 0, true},
		{"alpha-full", 0, false},
		{"alpha-dock-band", 970, false},
	} {
		b.Run(mode.name+"/legacy", func(b *testing.B) {
			b.SetBytes(int64((1080 - mode.top) * 1920 * 4))
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				copyBGRALegacy(im, dst, mode.top, mode.opaque)
			}
		})
		b.Run(mode.name+"/current", func(b *testing.B) {
			b.SetBytes(int64((1080 - mode.top) * 1920 * 4))
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				if mode.opaque {
					dst = bgra(im, dst)
				} else {
					copyPremultipliedBGRAFrom(im, dst, mode.top)
				}
			}
		})
	}
}
