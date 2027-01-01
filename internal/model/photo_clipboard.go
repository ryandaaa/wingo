package model

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	stdDraw "image/draw"
	"image/png"
)

type PhotoClipboardData struct{ PNG, DIB []byte }

func photoCopySize(im image.Image) bool {
	return im != nil && !im.Bounds().Empty() && im.Bounds().Dx() <= 16000 && im.Bounds().Dy() <= 16000 && int64(im.Bounds().Dx())*int64(im.Bounds().Dy()) <= ClipMaxImagePixels
}

// A mutable GIF canvas is captured at the instant of the explicit copy.
// Static decoded images can be referenced by the worker unchanged.
func SnapshotPhotoFrame(im image.Image) (image.Image, error) {
	if !photoCopySize(im) {
		return nil, errors.New("Image exceeds the 12 megapixel clipboard limit")
	}
	out := image.NewNRGBA(image.Rect(0, 0, im.Bounds().Dx(), im.Bounds().Dy()))
	stdDraw.Draw(out, out.Bounds(), im, im.Bounds().Min, stdDraw.Src)
	return out, nil
}
func photoClipboardOrientation(im image.Image, rotation int, flip bool) (image.Image, error) {
	if !photoCopySize(im) {
		return nil, errors.New("Image exceeds the 12 megapixel clipboard limit")
	}
	rotation = ((rotation % 4) + 4) % 4
	if rotation == 0 && !flip {
		return im, nil
	}
	b := im.Bounds()
	w, h := b.Dx(), b.Dy()
	dw, dh := w, h
	if rotation%2 != 0 {
		dw, dh = h, w
	}
	out := image.NewNRGBA(image.Rect(0, 0, dw, dh))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			sx := x
			if flip {
				sx = w - 1 - x
			}
			xx, yy := x, y
			switch rotation {
			case 1:
				xx, yy = h-1-y, x
			case 2:
				xx, yy = w-1-x, h-1-y
			case 3:
				xx, yy = y, w-1-x
			}
			out.SetNRGBA(xx, yy, color.NRGBAModel.Convert(im.At(b.Min.X+sx, b.Min.Y+y)).(color.NRGBA))
		}
	}
	return out, nil
}

type boundedPhotoPNG struct{ bytes.Buffer }

func (b *boundedPhotoPNG) Write(v []byte) (int, error) {
	if len(v) > ClipImageBudget-b.Len() {
		return 0, errors.New("PNG exceeds clipboard budget")
	}
	return b.Buffer.Write(v)
}

// Encode just the selected actual pixels, at native resolution and current
// orientation, without source path, EXIF or surrounding window content.
// PNG preserves alpha; the legacy DIB fallback is opaque.
func PreparePhotoClipboard(im image.Image, rotation int, flip bool) (PhotoClipboardData, error) {
	var out PhotoClipboardData
	oriented, e := photoClipboardOrientation(im, rotation, flip)
	if e != nil {
		return out, e
	}
	var buf boundedPhotoPNG
	if e = (&png.Encoder{CompressionLevel: png.BestSpeed}).Encode(&buf, oriented); e != nil {
		return out, e
	}
	dib, e := CaptureDIB(oriented)
	if e != nil {
		return out, e
	}
	out.PNG, out.DIB = buf.Bytes(), dib
	return out, nil
}
