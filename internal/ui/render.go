package ui

import (
	"fmt"
	"github.com/fogleman/gg"
	"github.com/ryandaaa/wingo/internal/assets"
	"github.com/ryandaaa/wingo/internal/model"
	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
	"image"
	"image/color"
	"image/draw"
	_ "image/png"
	"io/fs"
	"math"
	"strings"
)

type Palette struct{ Chrome, Paper, Ink, Sub, Primary, Active, Pop, Soft, Pink, Idle string }

func Theme(s *model.State) Palette {
	accent := s.EffectiveAccent()
	p := Palette{"#edf4e8", "#fcfff9", "#112e26", "#466059", accent, "#cdf28e", "#d6f977", "#e2ebe1", "#d7c6ff", "#edf4e8"}
	if s.Dark {
		p.Chrome = "#292a2d"
		p.Paper = "#202124"
		p.Ink = "#f0f0f2"
		p.Sub = "#bec0c5"
		p.Active = "#46484d"
		p.Pop = "#d4d6d9"
		p.Soft = "#35373b"
		if accent == model.DefaultBloomAccent {
			p.Primary = "#414348"
		}
		p.Idle = p.Chrome
	}
	// Keep the approved Bloom preset unchanged; other light presets and
	// wallpaper hues generate tonal surfaces, not just changed buttons.
	if accent != model.DefaultBloomAccent {
		if s.Dark {
			p.Active = blendColor(accent, "#ffffff", .18)
			p.Pop = blendColor(accent, "#ffffff", .65)
		} else {
			p.Chrome = blendColor(accent, "#ffffff", .91)
			p.Paper = blendColor(accent, "#ffffff", .975)
			p.Ink = blendColor(accent, "#16191d", .71)
			p.Sub = blendColor(accent, "#45505b", .64)
			p.Soft = blendColor(accent, "#ffffff", .85)
			p.Active = blendColor(accent, "#ffffff", .73)
			p.Pop = blendColor(accent, "#ffffff", .64)
			p.Idle = p.Chrome
		}
	}
	switch s.Tone {
	case "Mist":
		p.Idle = "#d8e6e4"
		if s.Dark {
			p.Idle = "#35373a"
		}
	case "Pine":
		p.Idle = "#185243"
	case "Stone":
		p.Idle = "#ced4cc"
		if s.Dark {
			p.Idle = "#343b39"
		}
	case "Original":
		p.Idle = p.Paper
	}
	return p
}

type Hit struct {
	Rect   model.Rect
	Action string
	Label  string
}
type ScrollRegion struct {
	Rect  model.Rect
	Path  string
	Limit int
}
type Frame struct {
	Scrolls  []ScrollRegion
	Image    *image.RGBA
	Hits     []Hit
	Scale    float64
	PaintTop int
}

func (f Frame) HitAt(x, y float64) string {
	for i := len(f.Hits) - 1; i >= 0; i-- {
		h := f.Hits[i]
		if h.Rect.Contains(x/f.Scale, y/f.Scale) {
			return h.Action
		}
	}
	return ""
}

type iconMaskKey struct {
	name string
	w, h int
}
type Engine struct {
	captureRasterSource                   *image.RGBA
	captureRasterFit                      image.Rectangle
	captureRaster                         *image.RGBA
	captureDimRaster                      *image.RGBA
	iconMasks                             map[iconMaskKey]*image.RGBA
	iconMaskOrder                         []iconMaskKey
	iconMaskBytes                         int
	panelLastHits                         []Hit
	panelLastScrolls                      []ScrollRegion
	panelLastMotion                       model.MotionVisual
	wall                                  image.Image
	emojiAtlas                            image.Image
	wallCache                             *image.RGBA
	wallDark                              bool
	wallSource                            image.Image
	icons                                 map[string]image.Image
	bloomArt                              map[string]image.Image
	artRasterCache                        map[artRasterKey]*image.RGBA
	artRasterOrder                        []artRasterKey
	artRasterBytes                        int
	artRasterGeneration                   uint64
	artRasterRoot                         string
	viewportMask                          *image.Alpha
	viewportMaskRect                      image.Rectangle
	fonts                                 map[int]*opentype.Font
	faces                                 map[string]font.Face
	panelScratch, panelLast, panelLeaving *image.RGBA
	panelLastName, panelLeavingName       string
	panelScale                            float64
}

// ForgetPanel discards cached imagery and hit labels for a privacy-sensitive
// flyout before it is animated out. The normal animation is unchanged for
// all other panels; system notifications disappear immediately.
func (e *Engine) ForgetPanel(name string) {
	if e.panelLastName == name {
		if e.panelLast != nil {
			clear(e.panelLast.Pix)
		}
		e.panelLast = nil
		e.panelLastName = ""
		clear(e.panelLastHits)
		e.panelLastHits = nil
		e.panelLastScrolls = nil
	}
	if e.panelLeavingName == name {
		if e.panelLeaving != nil {
			clear(e.panelLeaving.Pix)
		}
		e.panelLeaving = nil
		e.panelLeavingName = ""
	}
	if e.panelScratch != nil {
		clear(e.panelScratch.Pix)
	}
}

func New() (*Engine, error) {
	e := &Engine{icons: map[string]image.Image{}, bloomArt: map[string]image.Image{}, iconMasks: map[iconMaskKey]*image.RGBA{}, fonts: map[int]*opentype.Font{}, faces: map[string]font.Face{}}
	w, err := assets.FS.Open("wallpaper.png")
	if err != nil {
		return nil, err
	}
	e.wall, _, err = image.Decode(w)
	w.Close()
	if err != nil {
		return nil, err
	}
	for _, weight := range []int{400, 450, 490, 500, 520, 530, 540, 550, 560, 570, 590, 600, 610, 620, 630, 640, 700, 750} {
		b, err := assets.FS.ReadFile(fmt.Sprintf("Onest-%d.ttf", weight))
		if err != nil {
			return nil, err
		}
		f, err := opentype.Parse(b)
		if err != nil {
			return nil, err
		}
		e.fonts[weight] = f
	}
	if f, err := opentype.Parse(gomono.TTF); err == nil {
		e.fonts[9001] = f
	}
	entries, _ := fs.ReadDir(assets.FS, "icons")
	for _, entry := range entries {
		file, err := assets.FS.Open("icons/" + entry.Name())
		if err != nil {
			continue
		}
		im, _, err := image.Decode(file)
		file.Close()
		if err == nil {
			e.icons[strings.TrimSuffix(entry.Name(), ".png")] = im
		}
	}
	for _, name := range []string{"pictures", "folder-base", "poster-folder", "poster-image", "poster-document", "recent-empty", "recent-filled"} {
		file, err := assets.FS.Open("bloom-art/" + name + ".png")
		if err != nil {
			return nil, err
		}
		im, _, err := image.Decode(file)
		file.Close()
		if err != nil {
			return nil, err
		}
		e.bloomArt[name] = im
	}
	return e, nil
}
func (e *Engine) Close() {
	for _, f := range e.faces {
		_ = f.Close()
	}
}

type canvas struct {
	e           *Engine
	dc          *gg.Context
	im          *image.RGBA
	s           *model.State
	p           Palette
	w, h, scale float64
	hits        []Hit
	scrolls     []ScrollRegion
	paintTop    float64
	reusePanel  bool
}

func (e *Engine) Render(s *model.State, width, height int, scale float64) Frame {
	return e.RenderReusable(s, width, height, scale, nil)
}

// Native host can reuse its frame buffer after all previous presentations have
// finished. Offscreen tests use Render to retain immutable result frames.
func (e *Engine) RenderReusable(s *model.State, width, height int, scale float64, reuse *image.RGBA, reusePanel ...bool) Frame {
	if scale <= 0 {
		scale = 1
	}
	width = max(1, width)
	height = max(1, height)
	bounds := image.Rect(0, 0, width, height)
	directCapture := s.IndependentWindow() && s.Window == "Capture" && s.Capture.Overlay && s.Capture.Image != nil
	if !s.Capture.Overlay || s.Capture.Image == nil || s.Window != "Capture" {
		e.captureRasterSource = nil
		e.captureRaster = nil
		e.captureDimRaster = nil
	}
	if e.artRasterRoot != s.Explorer.Root || e.artRasterGeneration != s.Explorer.Thumbnails.Generation {
		e.artRasterCache = nil
		e.artRasterOrder = nil
		e.artRasterBytes = 0
		e.artRasterRoot = s.Explorer.Root
		e.artRasterGeneration = s.Explorer.Thumbnails.Generation
	}
	im := reuse
	if im == nil || im.Bounds() != bounds {
		im = image.NewRGBA(bounds)
	} else if !directCapture {
		clear(im.Pix)
	}

	dc := gg.NewContextForRGBA(im)
	dc.Scale(scale, scale)
	c := &canvas{e: e, dc: dc, im: im, s: s, p: Theme(s), w: float64(width) / scale, h: float64(height) / scale, scale: scale, paintTop: float64(height) / scale, reusePanel: len(reusePanel) > 0 && reusePanel[0]}
	if s.IndependentWindow() {
		backdrop := CaptionPalette(s).Chrome
		if !directCapture {
			c.dc.SetHexColor(backdrop)
			c.dc.Clear()
		}
	} else if !s.IndependentDock() {
		c.wallpaper()
		c.desktop()
	}
	if !s.IndependentDock() && !s.IndependentDesktop() {
		if s.Window == "Files" {
			c.explorer()
		} else if s.Window == "Studio" {
			c.studio()
		} else if s.Window == "Registry" {
			c.registryViewer()
		} else if s.Window == "Events" {
			c.eventViewer()
		} else if s.Window == "Devices" {
			c.deviceInventory()
		} else if s.Window == "Tasks" {
			c.tasks()
		} else if s.Window == "Clipboard" {
			c.clipHistory()
		} else if s.Window == "Capture" {
			c.capture()
		} else if s.Window == "Archive" {
			c.archive()
		} else if s.Window == "Notes" {
			c.notes()
		} else if s.Window == "Photo" {
			c.photo()
		} else if s.Window == "Calc" {
			c.calculator()
		} else if s.Window == "Disk" {
			c.diskUsage()
		}
	}
	if s.DragSnapPreview.W > 0 && s.DragSnapPreview.H > 0 {
		c.drawDragSnapPreview()
	}
	if !s.IndependentWindow() && !s.IndependentDesktop() {
		c.taskbar()
	}
	if s.Motion.Ready && !s.ReducedMotion {
		c.motionFlyouts()
	} else if s.Panel != "" {
		if !s.ReducedMotion && s.Animation < 1 && strings.HasPrefix(s.AnimAction, "panel:") && s.Panel != "View" {
			c.animatedFlyout()
		} else {
			c.flyout()
		}
	}
	if s.Focus == "folder" {
		c.folderPrompt()
	}
	if len(s.Menu.Items) > 0 {
		c.renderContextMenu()
	}
	if s.MediaIndicator != "" && s.IndependentDock() {
		c.mediaIndicator()
	}
	if s.Status != "" && !s.Capture.Toast {
		c.toast()
	}
	return Frame{Image: im, Hits: c.hits, Scale: scale, Scrolls: c.scrolls, PaintTop: max(0, min(height, int(c.paintTop*scale)-4))}
}
func (c *canvas) wallpaper() {
	source := c.e.wall
	if c.s.WallpaperImage != nil && c.s.WallpaperLoadedPath == c.s.WallpaperPath {
		source = c.s.WallpaperImage
	}
	if c.e.wallCache != nil && c.e.wallCache.Bounds() == c.im.Bounds() && c.e.wallDark == c.s.Dark && c.e.wallSource == source {
		draw.Draw(c.im, c.im.Bounds(), c.e.wallCache, image.Point{}, draw.Src)
		return
	}
	b := source.Bounds()
	f := math.Max(float64(c.im.Bounds().Dx())/float64(b.Dx()), float64(c.im.Bounds().Dy())/float64(b.Dy()))
	w, h := int(float64(b.Dx())*f), int(float64(b.Dy())*f)
	x, y := (c.im.Bounds().Dx()-w)/2, (c.im.Bounds().Dy()-h)/2
	xdraw.BiLinear.Scale(c.im, image.Rect(x, y, x+w, y+h), source, b, draw.Src, nil)
	if c.s.Dark {
		draw.Draw(c.im, c.im.Bounds(), image.NewUniform(color.RGBA{0, 0, 0, 128}), image.Point{}, draw.Over)
	}
	c.e.wallCache = image.NewRGBA(c.im.Bounds())
	draw.Draw(c.e.wallCache, c.im.Bounds(), c.im, image.Point{}, draw.Src)
	c.e.wallDark = c.s.Dark
	c.e.wallSource = source
}

// App client surfaces are rectangular; Windows/DWM owns the actual
// window frame and rounded corners. Frameless shell panels retain their art.
func (c *canvas) appFrame(r model.Rect, radius float64, col string) {
	if c.s.IndependentWindow() {
		c.dc.SetHexColor(col)
		c.dc.DrawRectangle(r.X, r.Y, r.W, r.H)
		c.dc.Fill()
	} else {
		c.rr(r.X, r.Y, r.W, r.H, radius, col)
	}
}

// Native caption color exactly matches the app's own outer background.
func CaptionPalette(s *model.State) Palette {
	p := Theme(s)
	if !s.IndependentWindow() {
		return p
	}
	switch s.Window {
	case "Files":
		if s.Dark {
			p.Chrome = "#2c2d30"
			p.Ink = "#f4f4f6"
		}
	case "Tasks":
		p = taskPalette(s.Dark)
	case "Disk":
		p = diskPalette(s.Dark)
	case "Notes":
		if s.NoteSpace.Active {
			p = NotesPalette(s.Dark)
		}
	case "Photo":
		p = photoPalette(s.Dark)
	case "Archive":
		p = zipPalette(s.Dark)
	case "Calc":
		v := calculatorColors(s.Dark)
		p.Chrome = v.frame
		p.Ink = v.ink
	}
	return p
}
func (c *canvas) rr(x, y, w, h, r float64, col string) {
	if w <= 0 || h <= 0 {
		return
	}
	c.dc.SetHexColor(col)
	c.dc.DrawRoundedRectangle(x, y, w, h, min(r, min(w, h)/2))
	c.dc.Fill()
}
func (c *canvas) stroke(x, y, w, h, r float64, col string) {
	c.dc.SetHexColor(col)
	c.dc.SetLineWidth(1)
	c.dc.DrawRoundedRectangle(x, y, w, h, min(r, min(w, h)/2))
	c.dc.Stroke()
}
func (c *canvas) line(x, y, x2, y2 float64, col string) {
	c.dc.SetHexColor(col)
	c.dc.SetLineWidth(1)
	c.dc.DrawLine(x, y, x2, y2)
	c.dc.Stroke()
}
func bundledFontWeight(weight int) int {
	if weight < 510 {
		return 400
	}
	if weight < 685 {
		return 620
	}
	return 750
}
func (c *canvas) face(size float64, weight int) font.Face {
	if c.e.fonts[weight] == nil {
		weight = bundledFontWeight(weight)
	}
	key := fmt.Sprintf("%g/%d/%g", size, weight, c.scale)
	if f := c.e.faces[key]; f != nil {
		return f
	}
	// Canvas applies DPI scale; face is rendered at logical size and transformed by gg.
	f, _ := opentype.NewFace(c.e.fonts[weight], &opentype.FaceOptions{Size: size, DPI: 72, Hinting: font.HintingNone})
	c.e.faces[key] = f
	return f
}
func (c *canvas) physicalFace(size float64, weight int) font.Face {
	if c.e.fonts[weight] == nil {
		weight = bundledFontWeight(weight)
	}
	key := fmt.Sprintf("physical/%g/%d/%g", size, weight, c.scale)
	if f := c.e.faces[key]; f != nil {
		return f
	}
	f, _ := opentype.NewFace(c.e.fonts[weight], &opentype.FaceOptions{Size: size * c.scale, DPI: 72, Hinting: font.HintingNone})
	c.e.faces[key] = f
	return f
}
func (c *canvas) txt(s string, x, y, size float64, weight int, col string) {
	f := c.physicalFace(size, weight)
	d := font.Drawer{Dst: c.im, Src: image.NewUniform(parseHex(col)), Face: f, Dot: fixed.Point26_6{X: fixed.Int26_6(math.Round(x * c.scale * 64)), Y: fixed.Int26_6(math.Round(y * c.scale * 64))}}
	d.DrawString(s)
}

// A single optical font reference anchors every label on the same baseline.
// Using each string's own bounds (e.g. WinGo versus Empty project) produces
// visible baseline jumps when its descenders differ.
func (c *canvas) opticalBaseline(cy, size float64, weight int) float64 {
	b, _ := font.BoundString(c.physicalFace(size, weight), "Hgj")
	return cy - float64(b.Min.Y+b.Max.Y)/128/c.scale
}
func (c *canvas) opticalText(s string, x, cy, size float64, weight int, col string) {
	c.txt(s, x, c.opticalBaseline(cy, size, weight), size, weight, col)
}
func (c *canvas) opticalCentered(s string, x, cy, size float64, weight int, col string) {
	c.opticalText(s, x-c.measure(s, size, weight)/2, cy, size, weight, col)
}

// Fixed segmented-control labels can center their actual glyph ink rather
// than the shared descender reference used for changing text and breadcrumbs.
func (c *canvas) fixedLabelCentered(s string, x, cy, size float64, weight int, col string) {
	b, _ := font.BoundString(c.physicalFace(size, weight), s)
	baseline := cy - float64(b.Min.Y+b.Max.Y)/128/c.scale
	c.txt(s, x-c.measure(s, size, weight)/2, baseline, size, weight, col)
}
func (c *canvas) trackedText(s string, x, y, size float64, weight int, tracking float64, col string) {
	f := c.physicalFace(size, weight)
	d := font.Drawer{Dst: c.im, Src: image.NewUniform(parseHex(col)), Face: f, Dot: fixed.Point26_6{X: fixed.Int26_6(math.Round(x * c.scale * 64)), Y: fixed.Int26_6(math.Round(y * c.scale * 64))}}
	var prev rune
	for i, r := range s {
		if i > 0 {
			d.Dot.X += f.Kern(prev, r) + fixed.Int26_6(math.Round(tracking*c.scale*64))
		}
		d.DrawString(string(r))
		prev = r
	}
}
func (c *canvas) measure(s string, size float64, weight int) float64 {
	return float64(font.MeasureString(c.physicalFace(size, weight), s)) / 64 / c.scale
}
func (c *canvas) rightText(s string, right, y, size float64, weight int, col string) {
	f := c.physicalFace(size, weight)
	w := float64(font.MeasureString(f, s)) / 64 / c.scale
	c.txt(s, right-w, y, size, weight, col)
}
func (c *canvas) center(s string, x, y, size float64, weight int, col string) {
	f := c.physicalFace(size, weight)
	m := f.Metrics()
	w := float64(font.MeasureString(f, s)) / 64 / c.scale
	// Center the text's typographic ascent/descent, not the bounding bitmap.
	baseline := y + float64(m.Ascent-m.Descent)/128/c.scale
	c.txt(s, x-w/2, baseline, size, weight, col)
}
func (c *canvas) ellipsis(s string, maxW, size float64, weight int) string {
	if maxW <= 0 {
		return ""
	}
	c.dc.SetFontFace(c.face(size, weight))
	if w, _ := c.dc.MeasureString(s); w <= maxW {
		return s
	}
	if w, _ := c.dc.MeasureString("…"); w > maxW {
		return ""
	}
	r := []rune(s)
	lo, hi := 0, len(r)
	for lo < hi {
		mid := (lo + hi + 1) / 2
		w, _ := c.dc.MeasureString(string(r[:mid]) + "…")
		if w <= maxW {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	return string(r[:lo]) + "…"
}
func (e *Engine) iconMask(name string, w, h int) *image.RGBA {
	im := e.icons[name]
	if im == nil {
		name = "file"
		im = e.icons[name]
	}
	if im == nil || w <= 0 || h <= 0 {
		return nil
	}
	key := iconMaskKey{name, w, h}
	if a := e.iconMasks[key]; a != nil {
		return a
	}
	a := image.NewRGBA(image.Rect(0, 0, w, h))
	xdraw.BiLinear.Scale(a, a.Bounds(), im, im.Bounds(), draw.Src, nil)
	// Bound allocation across monitor scale changes and large previews.
	if w > 160 || h > 160 {
		return a
	}
	for len(e.iconMaskOrder) >= 256 || e.iconMaskBytes+len(a.Pix) > 8<<20 {
		if len(e.iconMaskOrder) == 0 {
			break
		}
		old := e.iconMaskOrder[0]
		e.iconMaskBytes -= len(e.iconMasks[old].Pix)
		delete(e.iconMasks, old)
		e.iconMaskOrder = e.iconMaskOrder[1:]
	}
	e.iconMasks[key] = a
	e.iconMaskOrder = append(e.iconMaskOrder, key)
	e.iconMaskBytes += len(a.Pix)
	return a
}
func (c *canvas) icon(name string, x, y, size float64, col string) {
	r := image.Rect(int(x*c.scale), int(y*c.scale), int((x+size)*c.scale), int((y+size)*c.scale))
	if r.Empty() {
		return
	}
	a := c.e.iconMask(name, r.Dx(), r.Dy())
	if a == nil {
		return
	}
	cc := parseHex(col)
	draw.DrawMask(c.im, r, image.NewUniform(cc), image.Point{}, a, image.Point{}, draw.Over)
}
func parseHex(s string) color.RGBA {
	if len(s) != 7 || s[0] != '#' {
		return color.RGBA{A: 255}
	}
	nibble := func(c byte) uint8 {
		switch {
		case c >= '0' && c <= '9':
			return c - '0'
		case c >= 'a' && c <= 'f':
			return c - 'a' + 10
		case c >= 'A' && c <= 'F':
			return c - 'A' + 10
		}
		return 0
	}
	return color.RGBA{R: nibble(s[1])<<4 | nibble(s[2]), G: nibble(s[3])<<4 | nibble(s[4]), B: nibble(s[5])<<4 | nibble(s[6]), A: 255}
}
func (c *canvas) hit(r model.Rect, a, label string) {
	c.hits = append(c.hits, Hit{r, a, label})
	c.paintTop = min(c.paintTop, r.Y)
}
func blendColor(a, b string, p float64) string {
	p = max(0., min(1., p))
	if p <= 0 {
		return a
	}
	if p >= 1 {
		return b
	}
	x, y := parseHex(a), parseHex(b)
	lerp := func(a, b uint8) uint8 { return uint8(math.Round(float64(a) + (float64(b)-float64(a))*p)) }
	return fmt.Sprintf("#%02x%02x%02x", lerp(x.R, y.R), lerp(x.G, y.G), lerp(x.B, y.B))
}
func (c *canvas) hoverLevel(a string) float64 {
	if c.s.Motion.Ready && !c.s.ReducedMotion {
		return c.s.Motion.Hover.Level(a)
	}
	if c.s.Hover == a {
		return 1
	}
	return 0
}
func (c *canvas) pressLevel(a string) float64 {
	if c.s.Motion.Ready && !c.s.ReducedMotion {
		return c.s.Motion.Press.Level(a)
	}
	return 0
}

// Actions centre their graphic and label as one unit. Navigation/menu rows
// explicitly request left alignment, so their reading rhythm stays stable.
func (c *canvas) button(r model.Rect, a, label, icon, fill string) {
	c.buttonStyled(r, a, label, icon, fill, false)
}
func (c *canvas) rowButton(r model.Rect, a, label, icon, fill string) {
	c.buttonStyled(r, a, label, icon, fill, true)
}
func buttonGroupX(r model.Rect, contentWidth float64, left bool) float64 {
	if left {
		return r.X + 12
	}
	return r.X + max(0., (r.W-contentWidth)/2)
}
func (c *canvas) buttonStyled(r model.Rect, a, label, icon, fill string, left bool) {
	hit := r
	finish := c.beginPress(r, a)
	defer finish()
	hover := c.hoverLevel(a)
	if fill != "" {
		c.rr(r.X, r.Y, r.W, r.H, 18, blendColor(fill, c.p.Soft, hover*.22))
	} else if hover > 0 {
		col := parseHex(c.p.Soft)
		c.dc.SetRGBA(float64(col.R)/255, float64(col.G)/255, float64(col.B)/255, hover)
		c.dc.DrawRoundedRectangle(r.X, r.Y, r.W, r.H, min(12, min(r.W, r.H)/2))
		c.dc.Fill()
	}
	weight := 620
	if left {
		weight = 400
		if fill == c.p.Active {
			weight = 620
		}
	}
	if icon != "" {
		size := max(0., min(18., min(r.W-4, r.H-4)))
		if label == "" {
			if size > 0 {
				y := r.Y + (r.H-size)/2
				// The open power circle has most of its ink below the
				// geometric center. Center its optical weight, not its SVG box.
				if icon == "power" && a == "panel:Power" {
					y -= size * .13
				}
				c.icon(icon, r.X+(r.W-size)/2, y, size, c.p.Ink)
			}
		} else {
			gap := 8.
			text := c.ellipsis(label, max(0., r.W-22-size-gap), 14, weight)
			tw := c.measure(text, 14, weight)
			if text == "" {
				if size > 0 {
					c.icon(icon, r.X+(r.W-size)/2, r.Y+(r.H-size)/2, size, c.p.Ink)
				}
			} else {
				group := size + gap + tw
				x := buttonGroupX(r, group, left)
				if size > 0 {
					c.icon(icon, x, r.Y+(r.H-size)/2, size, c.p.Ink)
				}
				c.opticalText(text, x+size+gap, r.Y+r.H/2, 14, weight, c.p.Ink)
			}
		}
	} else if left {
		c.opticalText(c.ellipsis(label, r.W-24, 14, weight), r.X+12, r.Y+r.H/2, 14, weight, c.p.Ink)
	} else {
		c.opticalCentered(c.ellipsis(label, r.W-16, 14, 620), r.X+r.W/2, r.Y+r.H/2, 14, 620, c.p.Ink)
	}
	c.hit(hit, a, label)
}
func (c *canvas) nativeIcon(name string, x, y, size float64) bool {
	im := c.s.NativeIcons[name]
	if im == nil {
		return false
	}
	r := image.Rect(int(x*c.scale), int(y*c.scale), int((x+size)*c.scale), int((y+size)*c.scale))
	xdraw.CatmullRom.Scale(c.im, r, im, im.Bounds(), draw.Over, nil)
	return true
}
func (c *canvas) appTile(a model.App, x, y, size float64) {
	if c.nativeIcon(a.Name, x+3, y+3, size-6) {
		return
	}
	c.rr(x, y, size, size, size*.27, a.Color)
	ink := "#102f28"
	if a.Color == "#185243" {
		ink = "#fcfff9"
	}
	c.icon(a.Icon, x+size*.21, y+size*.21, size*.58, ink)
}

// Four independent corner radii in logical pixels.
func (c *canvas) roundCorners(r model.Rect, tl, tr, br, bl float64, fill string) {
	x, y, w, h := r.X, r.Y, r.W, r.H
	c.dc.SetHexColor(fill)
	c.dc.NewSubPath()
	c.dc.MoveTo(x+tl, y)
	c.dc.LineTo(x+w-tr, y)
	c.dc.QuadraticTo(x+w, y, x+w, y+tr)
	c.dc.LineTo(x+w, y+h-br)
	c.dc.QuadraticTo(x+w, y+h, x+w-br, y+h)
	c.dc.LineTo(x+bl, y+h)
	c.dc.QuadraticTo(x, y+h, x, y+h-bl)
	c.dc.LineTo(x, y+tl)
	c.dc.QuadraticTo(x, y, x+tl, y)
	c.dc.ClosePath()
	c.dc.Fill()
}
func (c *canvas) editText(value string, x, y, maxW, size float64, col, selection string, focused bool) {
	if maxW <= 0 {
		return
	}
	if !focused {
		c.txt(c.ellipsis(value, maxW, size, 400), x, y, size, 400, col)
		return
	}
	c.dc.SetFontFace(c.face(size, 400))
	a, b := c.s.Selection()
	r := []rune(value)
	a = min(a, len(r))
	b = min(b, len(r))
	caret := max(0, min(len(r), c.s.Edit.Caret))
	start := 0
	for start < caret {
		w, _ := c.dc.MeasureString(string(r[start:caret]))
		if w < maxW-8 {
			break
		}
		start++
	}
	end := len(r)
	for end > start {
		w, _ := c.dc.MeasureString(string(r[start:end]))
		if w <= maxW-3 {
			break
		}
		end--
	}
	if b > a {
		aa, bb := max(start, min(a, end)), max(start, min(b, end))
		left, _ := c.dc.MeasureString(string(r[start:aa]))
		right, _ := c.dc.MeasureString(string(r[start:bb]))
		if right > left {
			c.rr(x+left, y-size, right-left, size+5, 3, selection)
		}
	}
	c.txt(string(r[start:end]), x, y, size, 400, col)
	if caret >= start && caret <= end {
		u, _ := c.dc.MeasureString(string(r[start:caret]))
		c.line(x+u+1, y-size, x+u+1, y+4, col)
	}
}

func (c *canvas) renderContextMenu() {
	if c.s.ReducedMotion || !c.s.Motion.Ready || c.s.Motion.MenuAlpha >= 1 {
		c.contextMenu()
		return
	}
	e := c.e
	if e.panelScratch == nil || e.panelScratch.Bounds() != c.im.Bounds() {
		e.panelScratch = image.NewRGBA(c.im.Bounds())
	}
	clear(e.panelScratch.Pix)
	dc := gg.NewContextForRGBA(e.panelScratch)
	dc.Scale(c.scale, c.scale)
	layer := &canvas{e: e, dc: dc, im: e.panelScratch, s: c.s, p: c.p, w: c.w, h: c.h, scale: c.scale, paintTop: c.h}
	layer.contextMenu()
	if len(layer.hits) > 0 {
		r := layer.hits[0].Rect
		b := image.Rect(int(r.X*c.scale)-2, int(r.Y*c.scale)-2, int(r.Right()*c.scale)+2, int(r.Bottom()*c.scale)+2).Intersect(c.im.Bounds())
		draw.DrawMask(c.im, b, e.panelScratch, b.Min, image.NewUniform(color.Alpha{A: uint8(math.Round(c.s.Motion.MenuAlpha * 255))}), image.Point{}, draw.Over)
	}
	c.paintTop = min(c.paintTop, layer.paintTop)
	c.hits = append(c.hits, layer.hits...)
	c.scrolls = append(c.scrolls, layer.scrolls...)
}
func (c *canvas) contextMenu() {
	old := c.p
	switch c.s.Window {
	case "Tasks":
		c.p = utilityPalette(taskPalette(c.s.Dark), c.s)
	case "Photo":
		c.p = utilityPalette(photoPalette(c.s.Dark), c.s)
	case "Calc":
		v := calculatorColors(c.s.Dark)
		accent := utilityTint(v.accent, c.s.EffectiveAccent())
		c.p = Palette{Chrome: v.frame, Paper: v.paper, Ink: v.ink, Sub: v.sub, Soft: v.soft, Active: accent, Primary: accent, Pop: accent}
	}
	defer func() { c.p = old }()
	m := c.s.Menu
	// Measure the actual labels, including equal left/right gutters,
	// rather than reserving a fixed blank area on every context menu.
	width := 150.
	for _, item := range m.Items {
		padding := 36.
		if item.Icon != "" {
			padding += 26
		}
		width = max(width, c.measure(item.Label, 14, 400)+padding)
	}
	w := min(math.Ceil(width), 330., c.w-12)
	visible := model.ContextMenuVisibleRows(len(m.Items), c.h)
	h := 12 + float64(visible)*38
	x := max(6., min(m.X, c.w-w-6))
	y := max(6., min(m.Y, c.h-h-6))
	rect := model.Rect{X: x, Y: y, W: w, H: h}
	c.rr(x, y, w, h, 16, c.p.Chrome)
	c.stroke(x, y, w, h, 16, c.p.Soft)
	c.hit(rect, "noop", "Context menu")
	limit := max(0, len(m.Items)-visible)
	start := max(0, min(m.Scroll, limit))
	c.scrolls = append(c.scrolls, ScrollRegion{rect, "@menu", limit})
	for i, v := range m.Items[start:min(len(m.Items), start+visible)] {
		fill := ""
		if m.KeyIndex == start+i+1 {
			fill = c.p.Soft
		}
		c.rowButton(model.Rect{X: x + 6, Y: y + 6 + float64(i)*38, W: w - 12, H: 36}, "menu:"+v.Action, v.Label, v.Icon, fill)
	}
}

func (c *canvas) animatedFlyout() {
	im := image.NewRGBA(c.im.Bounds())
	dc := gg.NewContextForRGBA(im)
	dc.Scale(c.scale, c.scale)
	layer := &canvas{e: c.e, dc: dc, im: im, s: c.s, p: c.p, w: c.w, h: c.h, scale: c.scale}
	layer.flyout()
	p := max(0., min(1., c.s.Animation))
	ease := 1 - math.Pow(1-p, 3)
	alpha := uint8(64 + 191*ease)
	draw.DrawMask(c.im, c.im.Bounds(), im, image.Point{}, image.NewUniform(color.Alpha{A: alpha}), image.Point{}, draw.Over)
	c.hits = append(c.hits, layer.hits...)
	c.scrolls = append(c.scrolls, layer.scrolls...)
}

func (c *canvas) dragMark(r model.Rect, a string) {
	if !c.s.Drag.Active || c.s.Drag.Target != a {
		return
	}
	x := r.X
	if c.s.Drag.After {
		x = r.Right()
	}
	c.rr(x-2, r.Y+3, 4, r.H-6, 2, c.p.Primary)
}

func (c *canvas) previewWindowControls(r model.Rect, y float64) {
	c.button(model.Rect{X: r.Right() - 114, Y: y, W: 34, H: 34}, "preview-min", "", "minus", "")
	c.button(model.Rect{X: r.Right() - 78, Y: y, W: 34, H: 34}, "preview-max", "", "monitor", "")
	if c.s.Window == "Files" {
		box := model.Rect{X: r.Right() - 42, Y: y, W: 34, H: 34}
		finish := c.beginPress(box, "close")
		c.rr(box.X, box.Y, box.W, box.H, 17, blendColor("#ffdad2", "#dca7a0", c.hoverLevel("close")*.4))
		c.icon("x", box.X+8, box.Y+8, 18, "#582719")
		finish()
		c.hit(box, "close", "Close")
	} else {
		c.button(model.Rect{X: r.Right() - 42, Y: y, W: 34, H: 34}, "close", "", "x", "#f6d6d4")
	}
}

func (c *canvas) motionFlyouts() {
	p := c.s.Motion.Panel
	if model.FlyoutPanel(c.s.Panel) == "" && (p.Previous == "" || p.PreviousValue <= 0) {
		return
	}
	e := c.e
	if e.panelScratch == nil || e.panelScratch.Bounds() != c.im.Bounds() || e.panelScale != c.scale {
		e.panelScratch = image.NewRGBA(c.im.Bounds())
		e.panelLast = nil
		e.panelLeaving = nil
		e.panelLastName = ""
		e.panelLeavingName = ""
		e.panelScale = c.scale
	}
	if p.Previous != "" && p.PreviousValue > 0 {
		if e.panelLeavingName != p.Previous && e.panelLastName == p.Previous {
			e.panelLeaving, e.panelLast = e.panelLast, e.panelLeaving
			e.panelLeavingName, e.panelLastName = e.panelLastName, ""
		}
		if e.panelLeavingName == p.Previous && e.panelLeaving != nil {
			c.paintTop = min(c.paintTop, float64(e.panelLeaving.Bounds().Min.Y)/c.scale)
			draw.DrawMask(c.im, e.panelLeaving.Bounds(), e.panelLeaving, e.panelLeaving.Bounds().Min, image.NewUniform(color.Alpha{A: uint8(math.Round(p.PreviousValue * 255))}), image.Point{}, draw.Over)
		}
	} else {
		e.panelLeavingName = ""
	}
	if c.s.Panel == "" || model.FlyoutPanel(c.s.Panel) == "" {
		return
	}
	// Reuse the frozen unblended panel during opacity-only timer ticks.
	// A regular state change always redraws. Hover/press changes affecting an
	// actual panel target or a switch also invalidate this shortcut.
	if c.reusePanel && e.panelLastName == c.s.Panel && e.panelLast != nil && e.samePanelMotion(c.s.Motion) {
		b := e.panelLast.Bounds()
		c.paintTop = min(c.paintTop, float64(b.Min.Y)/c.scale)
		a := 1.
		if p.Current == c.s.Panel {
			a = p.CurrentValue
		}
		if a > 0 {
			draw.DrawMask(c.im, b, e.panelLast, b.Min, image.NewUniform(color.Alpha{A: uint8(math.Round(a * 255))}), image.Point{}, draw.Over)
		}
		c.hits = append(c.hits, e.panelLastHits...)
		c.scrolls = append(c.scrolls, e.panelLastScrolls...)
		return
	}
	clear(e.panelScratch.Pix)
	dc := gg.NewContextForRGBA(e.panelScratch)
	dc.Scale(c.scale, c.scale)
	layer := &canvas{e: e, dc: dc, im: e.panelScratch, s: c.s, p: c.p, w: c.w, h: c.h, scale: c.scale, paintTop: c.h}
	layer.flyout()
	if len(layer.hits) == 0 {
		return
	}
	// Bounding band covers all panel paint plus a small margin; this is also
	// used to limit conversion and compositing rather than scan the full desktop.
	top := max(0, int(layer.paintTop*c.scale)-4)
	b := image.Rect(0, top, c.im.Bounds().Dx(), c.im.Bounds().Dy())
	// Freeze only the panel's actual visible rectangle, not a full-screen image.
	left, right, bottom := c.im.Bounds().Dx(), 0, top
	for _, v := range layer.hits {
		left = min(left, int(v.Rect.X*c.scale)-4)
		right = max(right, int(math.Ceil(v.Rect.Right()*c.scale))+4)
		bottom = max(bottom, int(math.Ceil(v.Rect.Bottom()*c.scale))+4)
	}
	b = image.Rect(max(0, left), top, min(c.im.Bounds().Dx(), right), min(c.im.Bounds().Dy(), bottom))
	if b.Empty() {
		return
	}
	if e.panelLast == nil || e.panelLast.Bounds() != b {
		e.panelLast = image.NewRGBA(b)
	}
	draw.Draw(e.panelLast, b, e.panelScratch, b.Min, draw.Src)
	e.panelLastName = c.s.Panel
	e.panelLastHits = append(e.panelLastHits[:0], layer.hits...)
	e.panelLastScrolls = append(e.panelLastScrolls[:0], layer.scrolls...)
	e.panelLastMotion = c.s.Motion
	a := 1.
	if p.Current == c.s.Panel {
		a = p.CurrentValue
	}
	if a > 0 {
		draw.DrawMask(c.im, b, e.panelLast, b.Min, image.NewUniform(color.Alpha{A: uint8(math.Round(a * 255))}), image.Point{}, draw.Over)
	}
	c.paintTop = min(c.paintTop, layer.paintTop)
	// The current panel has interactive targets; a fading-out previous panel
	// deliberately contributes no hit targets, so clicks cannot hit old actions.
	c.hits = append(c.hits, layer.hits...)
	c.scrolls = append(c.scrolls, layer.scrolls...)
}

func (e *Engine) samePanelMotion(v model.MotionVisual) bool {
	old := e.panelLastMotion
	if old.DeviceSwitches != v.DeviceSwitches {
		return false
	}
	for _, hit := range e.panelLastHits {
		a := hit.Action
		if math.Abs(old.Hover.Level(a)-v.Hover.Level(a)) > .003 || math.Abs(old.Press.Level(a)-v.Press.Level(a)) > .003 {
			return false
		}
		if a == "theme" && (old.ThemeMoving || v.ThemeMoving) && math.Abs(old.ThemePosition-v.ThemePosition) > .003 {
			return false
		}
	}
	return true
}

// Clip paths plus direct RGBA text/icons/thumbnails to the same viewport.
// This is used only on non-nested viewport boundaries.
func (c *canvas) clipViewport(r model.Rect, fn func()) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	original := c.im
	bounds := image.Rect(int(r.X*c.scale), int(r.Y*c.scale), int(r.Right()*c.scale), int(r.Bottom()*c.scale)).Intersect(original.Bounds())
	if bounds.Empty() {
		return
	}
	c.dc.Push()
	// Axis-aligned viewport masks can be reused rather than allocating and
	// rasterizing a full-window Alpha buffer on every animation frame.
	if c.e.viewportMask == nil || c.e.viewportMask.Bounds() != original.Bounds() {
		c.e.viewportMask = image.NewAlpha(original.Bounds())
		c.e.viewportMaskRect = image.Rectangle{}
	}
	mask := c.e.viewportMask
	if !c.e.viewportMaskRect.Empty() {
		draw.Draw(mask, c.e.viewportMaskRect, image.Transparent, image.Point{}, draw.Src)
	}
	draw.Draw(mask, bounds, image.Opaque, image.Point{}, draw.Src)
	c.e.viewportMaskRect = bounds
	_ = c.dc.SetMask(mask)
	c.im = original.SubImage(bounds).(*image.RGBA)
	hitStart, scrollStart := len(c.hits), len(c.scrolls)
	fn()
	// The drawn viewport is also the interaction viewport; clipped controls
	// must not remain clickable over adjacent toolbar/sidebar surfaces.
	intersect := func(a model.Rect) model.Rect {
		x, y := max(a.X, r.X), max(a.Y, r.Y)
		return model.Rect{X: x, Y: y, W: max(0., min(a.Right(), r.Right())-x), H: max(0., min(a.Bottom(), r.Bottom())-y)}
	}
	newHits := c.hits[:hitStart]
	for _, h := range c.hits[hitStart:] {
		h.Rect = intersect(h.Rect)
		if h.Rect.W > 0 && h.Rect.H > 0 {
			newHits = append(newHits, h)
		}
	}
	c.hits = newHits
	newScrolls := c.scrolls[:scrollStart]
	for _, v := range c.scrolls[scrollStart:] {
		v.Rect = intersect(v.Rect)
		if v.Rect.W > 0 && v.Rect.H > 0 {
			newScrolls = append(newScrolls, v)
		}
	}
	c.scrolls = newScrolls
	c.im = original
	c.dc.ResetClip()
	c.dc.Pop()
}
