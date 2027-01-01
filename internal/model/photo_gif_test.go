package model

import (
	"bytes"
	"image"
	"image/color"
	"image/gif"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func makeTestGIF(t *testing.T, count int, loop int) []byte {
	t.Helper()
	pal := color.Palette{color.NRGBA{0, 0, 0, 0}, color.RGBA{220, 0, 0, 255}, color.RGBA{0, 0, 220, 255}, color.RGBA{0, 220, 0, 255}}
	frames := []*image.Paletted{}
	delay := []int{}
	disp := []byte{}
	for i := 0; i < count; i++ {
		bounds := image.Rect(0, 0, 4, 4)
		col := uint8(1)
		d := byte(gif.DisposalNone)
		if i == 1 {
			bounds = image.Rect(1, 1, 2, 2)
			col = 2
			d = gif.DisposalPrevious
		}
		if i == 2 {
			bounds = image.Rect(2, 2, 3, 3)
			col = 3
		}
		im := image.NewPaletted(bounds, pal)
		for j := range im.Pix {
			im.Pix[j] = col
		}
		frames = append(frames, im)
		delay = append(delay, i+1)
		disp = append(disp, d)
	}
	var b bytes.Buffer
	e := gif.EncodeAll(&b, &gif.GIF{Image: frames, Delay: delay, Disposal: disp, LoopCount: loop, Config: image.Config{ColorModel: pal, Width: 4, Height: 4}})
	if e != nil {
		t.Fatal(e)
	}
	return b.Bytes()
}
func TestGIFAnimationDisposalLoopAndLimits(t *testing.T) {
	data := makeTestGIF(t, 3, -1)
	g, e := DecodeBoundedGIF(data)
	if e != nil {
		t.Fatal(e)
	}
	pixel := func(x, y int, want color.RGBA) {
		t.Helper()
		if got := color.RGBAModel.Convert(g.Image().At(x, y)).(color.RGBA); got != want {
			t.Fatalf("pixel %d,%d: %v != %v", x, y, got, want)
		}
	}
	if g.Count() != 3 || g.Delay() != 40*time.Millisecond {
		t.Fatal("frame count/delay")
	}
	pixel(1, 1, color.RGBA{220, 0, 0, 255})
	if !g.Advance() {
		t.Fatal("second frame")
	}
	pixel(1, 1, color.RGBA{0, 0, 220, 255})
	if !g.Advance() {
		t.Fatal("third frame")
	}
	pixel(1, 1, color.RGBA{220, 0, 0, 255})
	pixel(2, 2, color.RGBA{0, 220, 0, 255})
	if g.Advance() || !g.Finished {
		t.Fatal("finite GIF loop repeated")
	}
	g.Reset()
	if g.Finished || g.Frame != 0 {
		t.Fatal("restart failed")
	}
	if _, e = DecodeBoundedGIF(data[:len(data)-1]); e == nil {
		t.Fatal("truncated GIF accepted")
	}
	if _, e = DecodeBoundedGIF(makeTestGIF(t, 241, -1)); e == nil {
		t.Fatal("frame cap not enforced")
	}
	p := filepath.Join(t.TempDir(), "real.gif")
	if e = os.WriteFile(p, data, 0600); e != nil {
		t.Fatal(e)
	}
	r := LoadPhoto(p)
	if r.Err != nil || r.GIF == nil || r.GIF.Count() != 3 || r.Image.Bounds() != image.Rect(0, 0, 4, 4) {
		t.Fatalf("actual GIF load %+v", r.Err)
	}
	s := Photo{}
	s.Apply(r)
	if s.GIF == nil || s.GIFPlaying {
		t.Fatal("photo GIF state")
	}
}
