package model

import (
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestCaptureCropExport(t *testing.T) {
	im := image.NewRGBA(image.Rect(0, 0, 400, 200))
	im.SetRGBA(10, 20, color.RGBA{10, 20, 30, 255})
	c := Capture{}
	c.SetImage(im)
	r := FitImage(Rect{W: 200, H: 200}, im.Bounds())
	if r.X != 0 || r.Y != 50 || r.W != 200 || r.H != 100 {
		t.Fatal(r)
	}
	a := ImagePoint(r, im.Bounds(), 5, 60)
	b := ImagePoint(r, im.Bounds(), 50, 100)
	c.Selection = CaptureSelection(b, a, im.Bounds())
	crop := c.Crop()
	if crop.Bounds() != image.Rect(10, 20, 100, 100) {
		t.Fatal(crop.Bounds())
	}
	data, e := CaptureDIB(crop)
	if e != nil || binary.LittleEndian.Uint32(data[4:]) != 90 || int32(binary.LittleEndian.Uint32(data[8:])) != -80 || data[40] != 30 || data[41] != 20 || data[42] != 10 {
		t.Fatal(e)
	}
	p := filepath.Join(t.TempDir(), "capture.png")
	if e = SaveCapturePNG(crop, p); e != nil {
		t.Fatal(e)
	}
	f, _ := os.Open(p)
	decoded, e := png.Decode(f)
	f.Close()
	if e != nil || decoded.Bounds().Dx() != 90 {
		t.Fatal(e)
	}
	if e = SaveCapturePNG(im, p); e == nil {
		t.Fatal("overwrite")
	}
	if ValidCaptureSize(999999, 999999) {
		t.Fatal("unbounded capture")
	}
}

func TestCaptureResizeAndWindowSelection(t *testing.T) {
	bounds := image.Rect(0, 0, 800, 600)
	old := image.Rect(200, 150, 600, 450)
	if got := ResizeCaptureSelection(old, bounds, "nw", image.Pt(620, 460), old.Min); got != image.Rect(600, 450, 620, 460) {
		t.Fatal(got)
	}
	if got := ResizeCaptureSelection(old, bounds, "move", image.Pt(-300, -300), image.Pt(400, 300)); got != image.Rect(0, 0, 400, 300) {
		t.Fatal(got)
	}
	c := Capture{Windows: []CaptureWindow{{Rect: image.Rect(20, 20, 250, 250), Title: "First"}, {Rect: bounds, Title: "Second"}}}
	if !c.WindowAt(image.Pt(100, 100)) || c.SelectedWindow != 0 {
		t.Fatal(c)
	}
}
