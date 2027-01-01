package ui

import (
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/math/f64"
	"image"
	"image/draw"
	"math"
	"path/filepath"
	"reflect"
	"strings"
	"time"
)

type artRasterKey struct {
	image               image.Image
	w, h, angle, radius int
	cover               bool
}

// Cache tiny artwork transforms once per physical size. Previously gg's
// generic transform allocated a color interface for every source pixel on
// every motion frame; the cached RGBA is now blitted directly.
func (c *canvas) artRaster(im image.Image, w, h, angle, radius int, cover bool) *image.RGBA {
	if im == nil || w < 1 || h < 1 || w > 2048 || h > 2048 {
		return nil
	}
	key := artRasterKey{im, w, h, angle, radius, cover}
	cacheable := reflect.TypeOf(im).Comparable()
	if cacheable {
		if found := c.e.artRasterCache[key]; found != nil {
			return found
		}
	}
	src := im.Bounds()
	if cover {
		ratio := float64(w) / float64(h)
		if float64(src.Dx())/float64(src.Dy()) > ratio {
			n := max(1, int(float64(src.Dy())*ratio))
			x := src.Min.X + (src.Dx()-n)/2
			src = image.Rect(x, src.Min.Y, x+n, src.Max.Y)
		} else {
			n := max(1, int(float64(src.Dx())/ratio))
			y := src.Min.Y + (src.Dy()-n)/2
			src = image.Rect(src.Min.X, y, src.Max.X, y+n)
		}
	}
	scaled := image.NewRGBA(image.Rect(0, 0, w, h))
	xdraw.BiLinear.Scale(scaled, scaled.Bounds(), im, src, draw.Src, nil)
	// Smooth top corners for a full-bleed print; the caption below keeps
	// its own rounded bottom corners. No image stretching or border padding.
	allCorners := radius < 0
	if allCorners {
		radius = -radius
	}
	radius = min(radius, min(w/2, h/2))
	for yy := 0; yy < radius; yy++ {
		for xx := 0; xx < radius; xx++ {
			d := math.Hypot(float64(radius)-float64(xx)-.5, float64(radius)-float64(yy)-.5)
			alpha := max(0., min(1., float64(radius)+.5-d))
			if alpha >= 1 {
				continue
			}
			ys := []int{yy}
			if allCorners {
				ys = append(ys, h-1-yy)
			}
			for _, y := range ys {
				for _, x := range []int{xx, w - 1 - xx} {
					i := scaled.PixOffset(x, y)
					for k := 0; k < 4; k++ {
						scaled.Pix[i+k] = uint8(float64(scaled.Pix[i+k]) * alpha)
					}
				}
			}
		}
	}
	raster := scaled
	if angle != 0 {
		a := float64(angle) * math.Pi / 180
		cos, sin := math.Cos(a), math.Sin(a)
		nw := int(math.Ceil(math.Abs(cos)*float64(w)+math.Abs(sin)*float64(h))) + 2
		nh := int(math.Ceil(math.Abs(sin)*float64(w)+math.Abs(cos)*float64(h))) + 2
		raster = image.NewRGBA(image.Rect(0, 0, nw, nh))
		tx := float64(nw)/2 - cos*float64(w)/2 + sin*float64(h)/2
		ty := float64(nh)/2 - sin*float64(w)/2 - cos*float64(h)/2
		xdraw.BiLinear.Transform(raster, f64.Aff3{cos, -sin, tx, sin, cos, ty}, scaled, scaled.Bounds(), draw.Over, nil)
	}
	if cacheable && len(raster.Pix) <= 4<<20 {
		if c.e.artRasterCache == nil {
			c.e.artRasterCache = map[artRasterKey]*image.RGBA{}
		}
		for len(c.e.artRasterOrder) > 0 && (len(c.e.artRasterOrder) >= 96 || c.e.artRasterBytes+len(raster.Pix) > 4<<20) {
			old := c.e.artRasterOrder[0]
			c.e.artRasterOrder = c.e.artRasterOrder[1:]
			c.e.artRasterBytes -= len(c.e.artRasterCache[old].Pix)
			delete(c.e.artRasterCache, old)
		}
		c.e.artRasterCache[key] = raster
		c.e.artRasterOrder = append(c.e.artRasterOrder, key)
		c.e.artRasterBytes += len(raster.Pix)
	}
	return raster
}
func (c *canvas) blitArt(r model.Rect, im *image.RGBA) {
	if im == nil {
		return
	}
	b := im.Bounds()
	x := int(math.Round((r.X+r.W/2)*c.scale)) - b.Dx()/2
	y := int(math.Round((r.Y+r.H/2)*c.scale)) - b.Dy()/2
	draw.Draw(c.im, image.Rect(x, y, x+b.Dx(), y+b.Dy()), im, b.Min, draw.Over)
}
func (c *canvas) bloomArt(name string, r model.Rect) {
	im := c.e.bloomArt[name]
	if im == nil || r.W <= 0 || r.H <= 0 {
		return
	}
	b := im.Bounds()
	z := min(r.W/float64(b.Dx()), r.H/float64(b.Dy()))
	w, h := float64(b.Dx())*z, float64(b.Dy())*z
	c.artRotated(im, model.Rect{X: r.X + (r.W-w)/2, Y: r.Y + (r.H-h)/2, W: w, H: h}, 0)
}
func (c *canvas) artRotated(im image.Image, r model.Rect, angle float64) {
	if im == nil || r.W <= 0 || r.H <= 0 {
		return
	}
	w, h := int(math.Round(r.W*c.scale)), int(math.Round(r.H*c.scale))
	c.blitArt(r, c.artRaster(im, w, h, int(math.Round(angle*180/math.Pi)), 0, false))
}
func (c *canvas) bloomCoverPhoto(im image.Image, r model.Rect) {
	w, h := int(math.Round(r.W*c.scale)), int(math.Round(r.H*c.scale))
	c.blitArt(r, c.artRaster(im, w, h, 0, int(math.Round(14*c.scale)), true))
}

// A filled, centered action with a foreground independent of the shell ink.
func (c *canvas) bloomAction(r model.Rect, action, label, icon, fill, ink string) {
	hover := c.hoverLevel(action)
	finish := c.beginPress(r, action)
	defer finish()
	rr := r
	c.rr(rr.X, rr.Y, rr.W, rr.H, rr.H/2, blendColor(fill, ink, .08*hover))
	if label == "" && icon != "" {
		c.icon(icon, rr.X+(rr.W-17)/2, rr.Y+(rr.H-17)/2, 17, ink)
		c.hit(r, action, label)
		return
	}
	textW := c.measure(label, 13, 620)
	total := textW
	if icon != "" {
		total += 24
	}
	if total > rr.W-12 {
		c.opticalCentered(c.ellipsis(label, rr.W-14, 13, 620), rr.X+rr.W/2, rr.Y+rr.H/2, 13, 620, ink)
	} else {
		x := rr.X + (rr.W-total)/2
		if icon != "" {
			c.icon(icon, x, rr.Y+(rr.H-17)/2, 17, ink)
			x += 24
		}
		c.opticalText(label, x, rr.Y+rr.H/2, 13, 620, ink)
	}
	c.hit(r, action, label)
}

func (c *canvas) recentLabel(path string) string {
	m, ok := c.s.RecentMeta[path]
	if !ok || m.Opened.IsZero() {
		return "Recently opened"
	}
	now := c.s.Now
	if now.IsZero() {
		now = time.Now()
	}
	d := now.Sub(m.Opened)
	if d >= 0 && d < time.Minute {
		return "Opened just now"
	}
	if d >= 0 && d < time.Hour {
		return fmt.Sprintf("Opened %d min ago", int(d.Minutes()))
	}
	if now.Year() == m.Opened.Year() && now.YearDay() == m.Opened.YearDay() {
		return "Opened today, " + m.Opened.Format("15:04")
	}
	return "Opened " + m.Opened.Format("2 Jan, 15:04")
}

func (c *canvas) bloomRecent(r model.Rect, headingY float64, recent []string, compact ...bool) {
	x := r.X + 4
	w := r.W - 8
	c.txt("Recent", x, headingY, 18, 620, c.p.Ink)
	if w < 165 || headingY+76 > r.Bottom() {
		return
	}
	top := headingY + 37
	height, rowH, rowStep := 74., 38., 40.
	if len(compact) > 0 && compact[0] {
		top = headingY + 30
		height, rowH, rowStep = 56, 34, 36
	}
	if top+height > r.Bottom() {
		height = max(42., r.Bottom()-top)
	}
	color := "#37373d"
	// A horizontal filing sleeve, not a generic notification tile.
	tabW := min(155., w*.45)
	c.dc.SetHexColor(color)
	c.dc.MoveTo(x, top+2)
	c.dc.LineTo(x, top-10)
	c.dc.QuadraticTo(x, top-22, x+12, top-22)
	c.dc.LineTo(x+tabW*.78, top-22)
	c.dc.LineTo(x+tabW, top+2)
	c.dc.ClosePath()
	c.dc.Fill()
	c.roundCorners(model.Rect{X: x, Y: top, W: w, H: height}, 8, 22, 22, 22, color)
	full := len(recent) > 0
	title, caption, action, label, icon := "No recent files", "Your last few files will stay here.", "recent:pick", "Open file", "folder-open"
	if c.s.RecentManaged && !c.s.RecentAllowed {
		title = "Recent history is turned off"
		caption = "Change Windows privacy settings to keep history."
	}
	if c.s.RecentLoading {
		title = "Reading recent files…"
		caption = "Checking your local Windows history."
	}
	art := "recent-empty"
	if full {
		p := recent[0]
		title = filepath.Base(p)
		caption = c.recentLabel(p)
		action = "recent:details:" + p
		label = "View details"
		icon = "arrow-up-right"
		art = "recent-filled"
	}
	textX := x + 18
	if w >= 455 && height >= 60 {
		c.bloomArt(art, model.Rect{X: x + 15, Y: top + height - 72, W: 106, H: 72})
		textX = x + 139
	}
	btnW := min(142., max(120., c.measure(label, 13, 620)+54))
	buttonX := x + w - btnW - 18
	if w < 290 {
		btnW = 100
		buttonX = x + w - btnW - 8
	}
	textW := max(0., buttonX-textX-12)
	c.txt(c.ellipsis(title, textW, 17, 620), textX, top+height/2-4, 17, 620, "#f8f7ff")
	if height >= 55 {
		c.txt(c.ellipsis(caption, textW, 13, 400), textX, top+height/2+18, 13, 400, "#c9c8d1")
	}
	c.bloomAction(model.Rect{X: buttonX, Y: top + (height-40)/2, W: btnW, H: 40}, action, label, icon, "#ffda87", "#34291c")
	if !full {
		return
	}
	y := top + height + 8
	for _, path := range recent[1:] {
		if !model.Inside(c.s.Explorer.Root, path) || y+rowStep > r.Bottom() {
			continue
		}
		act := c.s.RecentAction(path)
		row := model.Rect{X: x, Y: y, W: w, H: rowH}
		if v := c.hoverLevel(act); v > 0 {
			c.rr(x, y, w, rowH, 12, blendColor(c.p.Paper, c.p.Soft, v))
		}
		c.fileKindIcon(filepath.Base(path), x+10, y+9, 20)
		c.txt(c.ellipsis(filepath.Base(path), w*.57-43, 13, 620), x+40, y+24, 13, 620, c.p.Ink)
		label := c.recentLabel(path)
		if len(compact) > 0 && compact[0] {
			label = strings.TrimPrefix(label, "Opened ")
			if strings.HasPrefix(label, "today") {
				label = "Today" + strings.TrimPrefix(label, "today")
			} else if label == "just now" {
				label = "Just now"
			}
		}
		c.rightText(c.ellipsis(label, w*.40-12, 12, 400), x+w-13, y+24, 12, 400, c.p.Sub)
		c.hit(row, act, filepath.Base(path))
		y += rowStep
	}
}

func (c *canvas) bloomPicturesEmpty(r model.Rect) bool {
	ex := &c.s.Explorer
	t := ex.Tab()
	if t.Query != "" || t.Current.Path == "" || (t.Special != "Gallery" && !strings.EqualFold(filepath.Base(t.Current.Path), "Pictures")) {
		return false
	}
	rows, err := ex.Read(t.Current.Path, "")
	if err != nil || len(rows) > 0 {
		return false
	}
	if r.W < 170 || r.H < 120 {
		return false
	}
	// Reference artwork at 192x126 DIP; scale down only when the viewport
	// genuinely cannot accommodate the composition.
	artW := min(192., r.W-22)
	artH := artW * 144 / 220
	if r.H < 260 {
		artW = min(132., artW)
		artH = artW * 144 / 220
	}
	cx := r.X + r.W/2
	top := r.Y + max(9., min(58., (r.H-(artH+108))/2))
	c.bloomArt("pictures", model.Rect{X: cx - artW/2, Y: top, W: artW, H: artH})
	y := top + artH + 23
	c.center("Pictures", cx, y, 21, 750, c.p.Ink)
	caption := "Drop photos here or choose them from your device."
	if !ex.CanEdit() {
		caption = "Choose a photo to view. This folder is read-only."
	}
	c.center(c.ellipsis(caption, r.W-18, 13, 400), cx, y+29, 13, 400, c.p.Sub)
	if y+48+38 <= r.Bottom() {
		w := min(164., r.W-16)
		c.bloomAction(model.Rect{X: cx - w/2, Y: y + 46, W: w, H: 38}, "pictures:choose", "Choose photos", "image-plus", c.p.Active, c.p.Ink)
	}
	return true
}
