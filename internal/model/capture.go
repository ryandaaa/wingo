package model

import (
	"encoding/binary"
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const MaxCapturePixels = 32_000_000

type CaptureMonitor struct {
	ID, Name      string
	Width, Height int
}
type Capture struct {
	Recording                     RecordingState
	Monitors                      []CaptureMonitor
	Mode                          string
	Overlay, Confirmed, TimerMenu bool
	Toast, Copied, Saved          bool
	ToastFraction                 float64
	Delay, Countdown              int
	Windows                       []CaptureWindow
	SelectedWindow                int
	Active                        int
	Image                         *image.RGBA
	Selection                     image.Rectangle
	Busy                          bool
	Error                         string
}

func (c *Capture) SelectedMonitor() (CaptureMonitor, bool) {
	if len(c.Monitors) == 0 || c.Active < 0 || c.Active >= len(c.Monitors) {
		return CaptureMonitor{}, false
	}
	return c.Monitors[c.Active], true
}
func (c *Capture) SetImage(im *image.RGBA) {
	c.Image = im
	c.Selection = image.Rectangle{}
	c.Busy = false
	c.Error = ""
}
func (c *Capture) Crop() *image.RGBA {
	if c.Image == nil {
		return nil
	}
	r := c.Selection.Intersect(c.Image.Bounds())
	if r.Empty() {
		return c.Image
	}
	return c.Image.SubImage(r).(*image.RGBA)
}
func FitImage(area Rect, b image.Rectangle) Rect {
	if b.Empty() || area.W <= 0 || area.H <= 0 {
		return Rect{}
	}
	scale := min(area.W/float64(b.Dx()), area.H/float64(b.Dy()))
	w, h := float64(b.Dx())*scale, float64(b.Dy())*scale
	return Rect{X: area.X + (area.W-w)/2, Y: area.Y + (area.H-h)/2, W: w, H: h}
}
func ImagePoint(r Rect, b image.Rectangle, x, y float64) image.Point {
	if r.W <= 0 || r.H <= 0 || b.Empty() {
		return b.Min
	}
	ix := b.Min.X + int(math.Round((x-r.X)/r.W*float64(b.Dx())))
	iy := b.Min.Y + int(math.Round((y-r.Y)/r.H*float64(b.Dy())))
	return image.Pt(max(b.Min.X, min(b.Max.X, ix)), max(b.Min.Y, min(b.Max.Y, iy)))
}
func CaptureSelection(a, b image.Point, bounds image.Rectangle) image.Rectangle {
	r := image.Rect(min(a.X, b.X), min(a.Y, b.Y), max(a.X, b.X), max(a.Y, b.Y)).Intersect(bounds)
	if r.Dx() < 2 || r.Dy() < 2 {
		return image.Rectangle{}
	}
	return r
}
func ValidCaptureSize(w, h int) bool {
	return w > 0 && h > 0 && w <= 20000 && h <= 20000 && int64(w)*int64(h) <= MaxCapturePixels
}
func SaveCapturePNG(im image.Image, path string) error {
	if im == nil || !ValidCaptureSize(im.Bounds().Dx(), im.Bounds().Dy()) {
		return fmt.Errorf("No valid screenshot")
	}
	if !strings.EqualFold(filepath.Ext(path), ".png") {
		return fmt.Errorf("Choose a PNG destination")
	}
	f, e := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	identity, _ := f.Stat()
	done := false
	defer func() {
		f.Close()
		if !done && identity != nil {
			if cur, e := os.Lstat(path); e == nil && os.SameFile(identity, cur) {
				os.Remove(path)
			}
		}
	}()
	if e = png.Encode(f, im); e != nil {
		return e
	}
	if e = f.Sync(); e != nil {
		return e
	}
	if e = f.Close(); e != nil {
		return e
	}
	done = true
	return nil
}

// Windows CF_DIB: 40-byte BITMAPINFOHEADER, top-down BGRA pixels. No file
// header, no source-image path and no metadata; clipboard gets only the crop.
func CaptureDIB(im image.Image) ([]byte, error) {
	if im == nil || !ValidCaptureSize(im.Bounds().Dx(), im.Bounds().Dy()) {
		return nil, fmt.Errorf("No valid screenshot")
	}
	b := im.Bounds()
	w, h := b.Dx(), b.Dy()
	bytes := make([]byte, 40+w*h*4)
	put := binary.LittleEndian
	put.PutUint32(bytes, 40)
	put.PutUint32(bytes[4:], uint32(w))
	put.PutUint32(bytes[8:], uint32(int32(-h)))
	put.PutUint16(bytes[12:], 1)
	put.PutUint16(bytes[14:], 32)
	put.PutUint32(bytes[20:], uint32(w*h*4))
	if src, ok := im.(*image.RGBA); ok {
		for y := 0; y < h; y++ {
			i := src.PixOffset(b.Min.X, b.Min.Y+y)
			o := 40 + y*w*4
			for x := 0; x < w; x++ {
				j := i + x*4
				k := o + x*4
				bytes[k] = src.Pix[j+2]
				bytes[k+1] = src.Pix[j+1]
				bytes[k+2] = src.Pix[j]
				bytes[k+3] = 255
			}
		}
	} else {
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				r, g, bl, _ := im.At(b.Min.X+x, b.Min.Y+y).RGBA()
				i := 40 + (y*w+x)*4
				bytes[i] = byte(bl >> 8)
				bytes[i+1] = byte(g >> 8)
				bytes[i+2] = byte(r >> 8)
				bytes[i+3] = 255
			}
		}
	}
	return bytes, nil
}

type CaptureWindow struct {
	Title     string
	Rect      image.Rectangle
	ID        uint64
	ProcessID uint32
	Creation  uint64
}

func (c *Capture) SetMode(mode string) {
	if mode != "Region" && mode != "Window" && mode != "Screen" {
		return
	}
	c.Mode = mode
	c.Selection = image.Rectangle{}
	c.SelectedWindow = -1
	if c.Image != nil {
		b := c.Image.Bounds()
		if mode == "Screen" {
			c.Selection = b
		} else if mode == "Region" {
			c.Selection = image.Rect(b.Min.X+int(float64(b.Dx())*.258), b.Min.Y+int(float64(b.Dy())*.190), b.Min.X+int(float64(b.Dx())*.857), b.Min.Y+int(float64(b.Dy())*.732)).Intersect(b)
		}
	}
}
func (c *Capture) WindowAt(p image.Point) bool {
	for i, w := range c.Windows {
		if p.In(w.Rect) {
			c.SelectedWindow = i
			c.Selection = w.Rect
			return true
		}
	}
	c.SelectedWindow = -1
	c.Selection = image.Rectangle{}
	return false
}

// Resize a selected region using its original opposite edge, clamp all
// changes to the actual captured monitor pixels, and permit handle reversal.
func ResizeCaptureSelection(original, bounds image.Rectangle, handle string, p, anchor image.Point) image.Rectangle {
	a, b := original.Min, original.Max
	if handle == "move" {
		dx, dy := p.X-anchor.X, p.Y-anchor.Y
		dx = max(bounds.Min.X-a.X, min(bounds.Max.X-b.X, dx))
		dy = max(bounds.Min.Y-a.Y, min(bounds.Max.Y-b.Y, dy))
		return original.Add(image.Pt(dx, dy))
	}
	if strings.Contains(handle, "w") {
		a.X = p.X
	}
	if strings.Contains(handle, "e") {
		b.X = p.X
	}
	if strings.Contains(handle, "n") {
		a.Y = p.Y
	}
	if strings.Contains(handle, "s") {
		b.Y = p.Y
	}
	return CaptureSelection(a, b, bounds)
}

// A captured image is not discarded on timeout until successfully copied
// or saved; hovering or an open save dialog pauses its dismissal.
func CaptureToastCanDismiss(confirmed, copied, saved, interacting bool, deadline, now time.Time) bool {
	return confirmed && (copied || saved) && !interacting && !deadline.IsZero() && !now.Before(deadline)
}

// Copy an already frozen region into an independent tightly packed image.
func CopyCapturePixels(src *image.RGBA) *image.RGBA {
	b := src.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	for y := 0; y < b.Dy(); y++ {
		off := src.PixOffset(b.Min.X, b.Min.Y+y)
		copy(dst.Pix[y*dst.Stride:y*dst.Stride+b.Dx()*4], src.Pix[off:off+b.Dx()*4])
	}
	return dst
}
