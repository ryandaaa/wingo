package model

import (
	"fmt"
	"image"
	"math"
)

const DefaultBloomAccent = "#185243"
const WallpaperAccentMode = "wallpaper"

func (s *State) EffectiveAccent() string {
	if s.AccentMode == WallpaperAccentMode {
		if validColor(s.WallpaperAccent) {
			return s.WallpaperAccent
		}
		return DefaultBloomAccent
	}
	if validColor(s.Accent) {
		return s.Accent
	}
	return DefaultBloomAccent
}
func (s *State) SetAccent(choice string) {
	if choice == "auto" {
		s.AccentMode = WallpaperAccentMode
		return
	}
	if validColor(choice) {
		s.Accent = choice
		s.AccentMode = ""
	}
}

func rgbHue(r, g, b float64) (h, s, l float64) {
	hi, lo := max(r, max(g, b)), min(r, min(g, b))
	l = (hi + lo) / 2
	d := hi - lo
	if d < .0001 {
		return 0, 0, l
	}
	s = d / (1 - math.Abs(2*l-1))
	switch hi {
	case r:
		h = (g - b) / d
	case g:
		h = (b-r)/d + 2
	default:
		h = (r-g)/d + 4
	}
	h = math.Mod(h/6+1, 1)
	return
}
func accentRGB(h, s, l float64) (r, g, b float64) {
	chroma := (1 - math.Abs(2*l-1)) * s
	x := chroma * (1 - math.Abs(math.Mod(h*6, 2)-1))
	switch int(h*6) % 6 {
	case 0:
		r, g = chroma, x
	case 1:
		r, g = x, chroma
	case 2:
		g, b = chroma, x
	case 3:
		g, b = x, chroma
	case 4:
		r, b = x, chroma
	case 5:
		r, b = chroma, x
	}
	m := l - chroma/2
	return r + m, g + m, b + m
}
func accentLum(r, g, b float64) float64 {
	lin := func(x float64) float64 {
		if x <= .04045 {
			return x / 12.92
		}
		return math.Pow((x+.055)/1.055, 2.4)
	}
	return .2126*lin(r) + .7152*lin(g) + .0722*lin(b)
}
func primaryFromHue(h, s float64) string {
	s = max(.32, min(.68, s))
	l := .34
	r, g, b := accentRGB(h, s, l)
	// Accent primary is used with white glyphs. Darken warm/high-luminance
	// seeds until a conservative contrast ratio is reached.
	for accentLum(r, g, b) > .17 && l > .18 {
		l -= .015
		r, g, b = accentRGB(h, s, l)
	}
	return fmt.Sprintf("#%02x%02x%02x", int(math.Round(r*255)), int(math.Round(g*255)), int(math.Round(b*255)))
}

// Extract a deterministic representative hue from a bounded 40x40 sample.
// Hue clusters (rather than an RGB average) avoid muddy mixed palettes.
// Strong area wins over tiny high-saturation ornaments, and neutral
// photographs intentionally select graphite rather than artificial green.
func WallpaperAccent(im image.Image) string {
	if im == nil || im.Bounds().Empty() {
		return DefaultBloomAccent
	}
	const bins = 24
	var hist [bins]float64
	var sx, sy, ss [bins]float64
	b := im.Bounds()
	n := 0
	for y := 0; y < 40; y++ {
		for x := 0; x < 40; x++ {
			px := b.Min.X + (2*x+1)*b.Dx()/80
			py := b.Min.Y + (2*y+1)*b.Dy()/80
			r, g, bl, a := im.At(min(b.Max.X-1, px), min(b.Max.Y-1, py)).RGBA()
			if a < 0xb000 {
				continue
			}
			h, s, l := rgbHue(float64(r)/float64(a), float64(g)/float64(a), float64(bl)/float64(a))
			n++
			if s < .16 || l < .11 || l > .91 {
				continue
			}
			k := min(bins-1, int(h*bins))
			weight := .65 + .35*s
			hist[k] += weight
			sx[k] += math.Cos(h*2*math.Pi) * weight
			sy[k] += math.Sin(h*2*math.Pi) * weight
			ss[k] += s * weight
		}
	}
	best := -1
	score := 0.
	for i := 0; i < bins; i++ {
		v := hist[(i+bins-1)%bins]*.8 + hist[i] + hist[(i+1)%bins]*.8
		if v > score {
			score = v
			best = i
		}
	}
	if n == 0 || best < 0 || score < float64(n)*.09 {
		return "#24272d"
	}
	var vx, vy, s, w float64
	for i := -1; i <= 1; i++ {
		k := (best + i + bins) % bins
		vx += sx[k]
		vy += sy[k]
		s += ss[k]
		w += hist[k]
	}
	if w == 0 {
		return "#24272d"
	}
	h := math.Mod(math.Atan2(vy, vx)/(2*math.Pi)+1, 1)
	return primaryFromHue(h, s/w)
}
