package model

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	"time"
)

const gifMaxFrames = 240
const gifMaxFramePixels int64 = 24_000_000
const gifMaxCanvasPixels int64 = 4_000_000

// Preflight scans GIF blocks before DecodeAll, bounding compressed size,
// logical canvas, each image rectangle, and aggregate decoded frame pixels.
func gifPreflight(data []byte) (int, error) {
	if len(data) < 13 || len(data) > 64<<20 || !(bytes.Equal(data[:6], []byte("GIF87a")) || bytes.Equal(data[:6], []byte("GIF89a"))) {
		return 0, errors.New("Invalid GIF or image exceeds animation byte limit")
	}
	w, h := int(binary.LittleEndian.Uint16(data[6:8])), int(binary.LittleEndian.Uint16(data[8:10]))
	if w < 1 || h < 1 || int64(w)*int64(h) > gifMaxCanvasPixels {
		return 0, errors.New("Animation canvas exceeds 4 megapixels")
	}
	off := 13
	if data[10]&0x80 != 0 {
		off += 3 * (1 << ((data[10] & 7) + 1))
	}
	skipBlocks := func() bool {
		for off < len(data) {
			n := int(data[off])
			off++
			if n == 0 {
				return true
			}
			if n > len(data)-off {
				return false
			}
			off += n
		}
		return false
	}
	frames := 0
	var pixels int64
	for off < len(data) {
		b := data[off]
		off++
		switch b {
		case 0x3b:
			if frames < 1 {
				return 0, errors.New("GIF has no image frames")
			}
			return frames, nil
		case 0x21:
			if off >= len(data) {
				return 0, errors.New("Truncated GIF extension")
			}
			off++ // extension label
			if !skipBlocks() {
				return 0, errors.New("Invalid GIF extension")
			}
		case 0x2c:
			if off+9 > len(data) {
				return 0, errors.New("Truncated GIF frame")
			}
			x, y := int(binary.LittleEndian.Uint16(data[off:off+2])), int(binary.LittleEndian.Uint16(data[off+2:off+4]))
			fw, fh := int(binary.LittleEndian.Uint16(data[off+4:off+6])), int(binary.LittleEndian.Uint16(data[off+6:off+8]))
			if fw <= 0 || fh <= 0 || x+fw > w || y+fh > h {
				return 0, errors.New("GIF frame outside logical canvas")
			}
			frames++
			pixels += int64(fw) * int64(fh)
			if frames > gifMaxFrames || pixels > gifMaxFramePixels {
				return 0, errors.New("Animation exceeds the 240-frame or decoded pixel limit")
			}
			packed := data[off+8]
			off += 9
			if packed&0x80 != 0 {
				off += 3 * (1 << ((packed & 7) + 1))
			}
			if off >= len(data) {
				return 0, errors.New("Truncated GIF frame data")
			}
			off++ // LZW code size
			if !skipBlocks() {
				return 0, errors.New("Truncated GIF image blocks")
			}
		default:
			return 0, errors.New("Unsupported GIF block")
		}
	}
	return 0, errors.New("GIF trailer is missing")
}

type GIFPlayback struct {
	data             *gif.GIF
	canvas, previous *image.RGBA
	bg               color.Color
	Frame, loops     int
	Finished         bool
}

func DecodeBoundedGIF(data []byte) (*GIFPlayback, error) {
	count, e := gifPreflight(data)
	if e != nil {
		return nil, e
	}
	g, e := gif.DecodeAll(bytes.NewReader(data))
	if e != nil || len(g.Image) != count || len(g.Delay) != count {
		return nil, errors.New("GIF frames could not be decoded")
	}
	bounds := image.Rect(0, 0, g.Config.Width, g.Config.Height)
	if bounds.Empty() || int64(bounds.Dx())*int64(bounds.Dy()) > gifMaxCanvasPixels {
		return nil, errors.New("Invalid GIF canvas")
	}
	bg := color.Color(color.Transparent)
	if palette, ok := g.Config.ColorModel.(color.Palette); ok && int(g.BackgroundIndex) < len(palette) {
		bg = palette[g.BackgroundIndex]
	}
	// Transparent GIFs are composited over the viewer background rather
	// than an arbitrary opaque palette color.
	transparent := false
	for _, frame := range g.Image {
		if frame.Bounds().Empty() || !frame.Bounds().In(bounds) {
			return nil, errors.New("GIF frame outside canvas")
		}
		for _, col := range frame.Palette {
			if _, _, _, a := col.RGBA(); a == 0 {
				transparent = true
				break
			}
		}
	}
	if transparent {
		bg = color.Transparent
	}
	p := &GIFPlayback{data: g, canvas: image.NewRGBA(bounds), bg: bg}
	p.Reset()
	return p, nil
}
func (p *GIFPlayback) Count() int {
	if p == nil || p.data == nil {
		return 0
	}
	return len(p.data.Image)
}
func (p *GIFPlayback) Image() image.Image {
	if p == nil {
		return nil
	}
	return p.canvas
}
func (p *GIFPlayback) Delay() time.Duration {
	if p == nil || p.Count() < 1 {
		return 100 * time.Millisecond
	}
	// Bound CPU use for pathological zero/1ms animation timing.
	return time.Duration(max(4, min(6000, p.data.Delay[p.Frame]))) * 10 * time.Millisecond
}
func (p *GIFPlayback) disposal(i int) byte {
	if i < len(p.data.Disposal) {
		return p.data.Disposal[i]
	}
	return gif.DisposalNone
}
func (p *GIFPlayback) drawFrame(i int) {
	if p.disposal(i) == gif.DisposalPrevious {
		if p.previous == nil {
			p.previous = image.NewRGBA(p.canvas.Bounds())
		}
		draw.Draw(p.previous, p.previous.Bounds(), p.canvas, image.Point{}, draw.Src)
	}
	f := p.data.Image[i]
	draw.Draw(p.canvas, f.Bounds(), f, f.Bounds().Min, draw.Over)
	p.Frame = i
}
func (p *GIFPlayback) Reset() {
	if p.Count() == 0 {
		return
	}
	draw.Draw(p.canvas, p.canvas.Bounds(), image.NewUniform(p.bg), image.Point{}, draw.Src)
	p.Frame, p.loops, p.Finished = 0, 0, false
	p.drawFrame(0)
}
func (p *GIFPlayback) Advance() bool {
	if p.Count() < 2 || p.Finished {
		return false
	}
	next := p.Frame + 1
	if next >= p.Count() {
		repeat := p.data.LoopCount == 0 || (p.data.LoopCount > 0 && p.loops < p.data.LoopCount)
		if !repeat {
			p.Finished = true
			return false
		}
		p.loops++
		draw.Draw(p.canvas, p.canvas.Bounds(), image.NewUniform(p.bg), image.Point{}, draw.Src)
		p.drawFrame(0)
		return true
	}
	switch p.disposal(p.Frame) {
	case gif.DisposalBackground:
		draw.Draw(p.canvas, p.data.Image[p.Frame].Bounds(), image.NewUniform(p.bg), image.Point{}, draw.Src)
	case gif.DisposalPrevious:
		if p.previous != nil {
			draw.Draw(p.canvas, p.canvas.Bounds(), p.previous, image.Point{}, draw.Src)
		}
	}
	p.drawFrame(next)
	return true
}
