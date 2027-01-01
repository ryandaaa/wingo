package ui

import (
	"github.com/ryandaaa/wingo/internal/model"
	"image"
	"image/color"
	"image/draw"
	"testing"
)

func TestTopBarClickableAtAbsoluteTopEdge(t *testing.T) {
	s := model.New(t.TempDir())
	s.Surface = model.SurfaceDock
	s.OverlayBrutal = true
	s.BrutalActive = true
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	for _, scale := range []float64{1, 1.25, 1.5} {
		f := e.Render(s, int(1366*scale), int(768*scale), scale)
		for _, hit := range f.Hits {
			if f.HitAt((hit.Rect.X+hit.Rect.W/2)*scale, 0) != hit.Action {
				t.Fatal("miss at top edge", hit, scale)
			}
		}
	}
}
func TestCaptureRasterReuseAndFrozenSelection(t *testing.T) {
	s := model.New(t.TempDir())
	s.Surface = model.SurfaceWindow
	s.Window = "Capture"
	s.Capture.Overlay = true
	s.Capture.Mode = "Region"
	im := image.NewRGBA(image.Rect(0, 0, 960, 540))
	draw.Draw(im, im.Bounds(), image.NewUniform(color.RGBA{220, 180, 120, 255}), image.Point{}, draw.Src)
	s.Capture.SetImage(im)
	s.Capture.Selection = image.Rect(400, 180, 600, 360)
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	f := e.Render(s, 960, 540, 1)
	original := e.captureRaster
	if f.Image.RGBAAt(500, 250) != (color.RGBA{220, 180, 120, 255}) {
		t.Fatal("selection not frozen original", f.Image.RGBAAt(500, 250))
	}
	if f.Image.RGBAAt(200, 200).R >= 220 {
		t.Fatal("outside not dimmed")
	}
	s.Capture.Selection = image.Rect(150, 150, 300, 300)
	f = e.RenderReusable(s, 960, 540, 1, f.Image)
	if original != e.captureRaster || f.Image.RGBAAt(200, 200).R != 220 || f.Image.RGBAAt(500, 250).R >= 220 {
		t.Fatal("cache not reused correctly")
	}
	s.Capture.Overlay = false
	e.RenderReusable(s, 960, 540, 1, f.Image)
	if e.captureRaster != nil || e.captureDimRaster != nil {
		t.Fatal("large cache retained after overlay")
	}
}
func BenchmarkCaptureDrag1080p(b *testing.B) {
	s := model.New(b.TempDir())
	s.Surface = model.SurfaceWindow
	s.Window = "Capture"
	s.Capture.Overlay = true
	s.Capture.Mode = "Region"
	s.Capture.SetImage(image.NewRGBA(image.Rect(0, 0, 1920, 1080)))
	e, err := New()
	if err != nil {
		b.Fatal(err)
	}
	defer e.Close()
	f := e.Render(s, 1920, 1080, 1)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		x := 100 + i%800
		s.Capture.Selection = image.Rect(x, 200, x+320, 560)
		f = e.RenderReusable(s, 1920, 1080, 1, f.Image)
	}
}
