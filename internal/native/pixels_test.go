package native

import (
	"bytes"
	"image"
	"image/color"
	"testing"
)

func TestPremultipliedLayerPixels(t *testing.T) {
	im := image.NewRGBA(image.Rect(0, 0, 2, 1))
	im.SetRGBA(0, 0, color.RGBA{R: 50, G: 20, B: 10, A: 100})
	im.SetRGBA(1, 0, color.RGBA{})
	b := make([]byte, 8)
	copyPremultipliedBGRA(im, b)
	if !bytes.Equal(b, []byte{10, 20, 50, 100, 0, 0, 0, 0}) {
		t.Fatal(b)
	}
}

func TestLayerBandClearsPreviousPanel(t *testing.T) {
	im := image.NewRGBA(image.Rect(0, 0, 4, 5))
	im.SetRGBA(0, 1, color.RGBA{R: 5, A: 10})
	buf := make([]byte, 4*5*4)
	copyPremultipliedBGRA(im, buf)
	im.SetRGBA(0, 1, color.RGBA{})
	im.SetRGBA(0, 4, color.RGBA{R: 8, A: 10})
	// Previous panel started at row one; new dock begins at row four.
	copyPremultipliedBGRAFrom(im, buf, min(1, 4))
	if buf[4*4+3] != 0 || buf[4*4*4+3] != 10 {
		t.Fatal(buf)
	}
}

func TestPresentationPixelsMatchPreviousWithStride(t *testing.T) {
	// Subimages have a nonzero origin and larger row stride. The converter
	// must fill exactly the packed destination, preserve alpha for docks,
	// skip unchanged top rows and avoid touching the caller's trailing bytes.
	parent := image.NewRGBA(image.Rect(0, 0, 15, 11))
	for i := range parent.Pix {
		parent.Pix[i] = byte((i*73 + 19) % 256)
	}
	for _, im := range []*image.RGBA{parent, parent.SubImage(image.Rect(3, 2, 10, 9)).(*image.RGBA), parent.SubImage(image.Rect(9, 3, 10, 9)).(*image.RGBA)} {
		length := im.Bounds().Dx() * im.Bounds().Dy() * 4
		for _, top := range []int{-2, 0, 2, 12} {
			a, b := bytes.Repeat([]byte{0x77}, length+12), bytes.Repeat([]byte{0x77}, length+12)
			copyBGRALegacy(im, a, top, false)
			copyPremultipliedBGRAFrom(im, b, top)
			if !bytes.Equal(a, b) {
				t.Fatalf("layer mismatch %v top %d", im.Bounds(), top)
			}
		}
		expected := make([]byte, length)
		copyBGRALegacy(im, expected, 0, true)
		backing := bytes.Repeat([]byte{0x77}, length+12)
		out := bgra(im, backing)
		if !bytes.Equal(expected, out) || &out[0] != &backing[0] || !bytes.Equal(backing[length:], bytes.Repeat([]byte{0x77}, 12)) {
			t.Fatalf("opaque mismatch %v", im.Bounds())
		}
		if first := bgra(im, nil); !bytes.Equal(first, expected) {
			t.Fatalf("fresh buffer %v", im.Bounds())
		}
	}
}
