package model

import (
	"image"
	"image/color"
	"testing"
)

func TestWinF11OnlyOnPhysicalWinChord(t *testing.T) {
	var c TemporaryShellChord
	mask := ShellChordStart | ShellChordTopBar
	ck := func(v uint32, down bool, want bool, a ShellChordAction) {
		t.Helper()
		eat, got := c.ObserveActions(v, down, false, mask)
		if eat != want || got != a {
			t.Fatal(v, down, eat, got)
		}
	}
	ck(0x7a, true, false, 0)
	ck(0x7a, false, false, 0)
	ck(0x5b, true, false, 0)
	ck(0x7a, true, true, ShellChordTopBar)
	ck(0x7a, true, true, 0)
	ck(0x7a, false, true, 0)
	ck(0x5b, false, false, 0)
	ck(0x5b, true, false, 0)
	ck(0x5b, false, false, ShellChordStart)
}
func TestFrozenCaptureCopyKeepsExactRegion(t *testing.T) {
	im := image.NewRGBA(image.Rect(0, 0, 8, 8))
	im.SetRGBA(4, 5, color.RGBA{31, 71, 91, 255})
	cropped := CopyCapturePixels(im.SubImage(image.Rect(3, 4, 6, 7)).(*image.RGBA))
	if cropped.Bounds() != image.Rect(0, 0, 3, 3) || cropped.RGBAAt(1, 1) != (color.RGBA{31, 71, 91, 255}) {
		t.Fatal("wrong crop")
	}
	im.SetRGBA(4, 5, color.RGBA{})
	if cropped.RGBAAt(1, 1).A != 255 {
		t.Fatal("shared mutable reference")
	}
}
