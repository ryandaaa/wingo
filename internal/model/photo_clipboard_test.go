package model

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"
)

func TestPhotoClipboardExactRotationAndAlpha(t *testing.T) {
	// Non-zero bounds exercise actual source coordinates.
	im := image.NewNRGBA(image.Rect(5, 7, 7, 8))
	red := color.NRGBA{R: 255, A: 128}
	blue := color.NRGBA{B: 255, A: 255}
	im.SetNRGBA(5, 7, red)
	im.SetNRGBA(6, 7, blue)
	data, e := PreparePhotoClipboard(im, 1, true)
	if e != nil {
		t.Fatal(e)
	}
	decoded, e := png.Decode(bytes.NewReader(data.PNG))
	if e != nil || decoded.Bounds() != image.Rect(0, 0, 1, 2) {
		t.Fatalf("clipboard PNG %v %v", decoded, e)
	}
	top := color.NRGBAModel.Convert(decoded.At(0, 0)).(color.NRGBA)
	bottom := color.NRGBAModel.Convert(decoded.At(0, 1)).(color.NRGBA)
	if top != blue || bottom != red {
		t.Fatalf("orientation/alpha %v %v", top, bottom)
	}
	fallback, e := DecodeClipboardDIB(data.DIB)
	if e != nil || fallback.Bounds() != decoded.Bounds() {
		t.Fatalf("DIB fallback %v", e)
	}
	snap, e := SnapshotPhotoFrame(im)
	if e != nil {
		t.Fatal(e)
	}
	im.SetNRGBA(5, 7, color.NRGBA{})
	if got := color.NRGBAModel.Convert(snap.At(0, 0)).(color.NRGBA); got != red {
		t.Fatalf("mutable frame changed: %v", got)
	}
}
func TestPhotoClipboardBoundAndContext(t *testing.T) {
	if _, e := PreparePhotoClipboard(nil, 0, false); e == nil {
		t.Fatal("empty image copied")
	}
	// Uniform image's Bounds are huge without allocating a pixel buffer.
	if _, e := PreparePhotoClipboard(image.NewUniform(color.Black), 0, false); e == nil {
		t.Fatal("oversize image copied")
	}
	s := New(t.TempDir())
	s.Window = "Photo"
	s.Photo.Image = image.NewNRGBA(image.Rect(0, 0, 2, 2))
	s.Context("photo:canvas", 20, 20)
	if len(s.Menu.Items) != 1 || s.Menu.Items[0].Action != "photo:copy" {
		t.Fatalf("wrong menu %v", s.Menu)
	}
	s.Photo.Loading = true
	s.Context("photo:canvas", 20, 20)
	if len(s.Menu.Items) != 0 {
		t.Fatal("stale photo copy offered")
	}
}
