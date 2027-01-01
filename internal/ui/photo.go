package ui

import (
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
	"image"
	"math"
	"path/filepath"
)

func photoPalette(dark bool) Palette {
	if dark {
		return Palette{Chrome: "#262629", Paper: "#19191b", Ink: "#f6f5f8", Sub: "#bdbcc3", Soft: "#39393c", Active: "#d8c6ff", Primary: "#d8c6ff", Pop: "#d8c6ff"}
	}
	return Palette{Chrome: "#f0eff3", Paper: "#ffffff", Ink: "#242328", Sub: "#63616a", Soft: "#e6e5e9", Active: "#6648a9", Primary: "#6648a9", Pop: "#6648a9"}
}
func (c *canvas) photo() {
	r := c.windowRect()
	p := &c.s.Photo
	old := c.p
	c.p = utilityPalette(photoPalette(c.s.Dark), c.s)
	defer func() { c.p = old }()
	c.appFrame(r, 24, c.p.Chrome)
	c.hit(r, "noop", "Photos")
	c.previewTitleHit(r)
	gallery := p.Gallery || p.Path == "" && !p.Loading
	cy := r.Y + 34
	right := r.Right() - 22
	openW := 138.
	if r.W < 620 || gallery && !c.s.IndependentWindow() && r.W < 740 {
		openW = 42
	}
	c.bloomAction(model.Rect{X: right - openW, Y: r.Y + 15, W: openW, H: 38}, "photo:open", map[bool]string{true: "", false: "Open photos"}[openW == 42], "image-plus", c.p.Active, c.p.Paper)
	right -= openW + 6
	if gallery {
		folderW := 38.
		folderLabel := ""
		if r.W >= 900 {
			folderW = 118
			folderLabel = "Open folder"
		}
		folderRect := model.Rect{X: right - folderW, Y: r.Y + 15, W: folderW, H: 38}
		c.button(folderRect, "photo:open-folder", folderLabel, "folder-open", c.p.Soft)
		if folderLabel == "" {
			c.hit(folderRect, "photo:open-folder", "Open folder")
		}
		right -= folderW + 6
	}
	c.button(model.Rect{X: right - 38, Y: r.Y + 15, W: 38, H: 38}, "photo:theme", "", map[bool]string{true: "sun", false: "moon"}[c.s.Dark], "")
	right -= 44
	if gallery {
		if r.W >= 620 && !c.s.IndependentWindow() {
			c.trackedText("Photos", r.X+22, c.opticalBaseline(cy, 18, 630), 18, 630, -.5, c.p.Ink)
		}
		x := r.X + 96
		if r.W < 620 || c.s.IndependentWindow() {
			x = r.X + 12
		}
		for i, v := range []struct {
			a, label, icon string
			active         bool
		}{{"photo:all", "Library", "images", !p.FavoritesOnly}, {"photo:favorites", "Favorites", "heart", p.FavoritesOnly}} {
			w := 121.
			if r.W < 620 {
				w = 89
			}
			q := model.Rect{X: x, Y: r.Y + 15, W: w, H: 38}
			finish := c.beginPress(q, v.a)
			fill, ink := c.p.Soft, c.p.Ink
			if v.active {
				fill, ink = c.p.Active, c.p.Paper
			}
			if v.active {
				c.rr(q.X, q.Y, q.W, q.H, 22, fill)
			} else if i == 0 {
				c.roundCorners(q, 22, 7, 7, 22, fill)
			} else {
				c.roundCorners(q, 7, 22, 22, 7, fill)
			}
			total := c.measure(v.label, 14, 400)
			ico := r.W >= 620
			if ico {
				total += 25
			}
			tx := q.X + (q.W-total)/2
			if ico {
				c.icon(v.icon, tx, q.Y+10, 18, ink)
				tx += 25
			}
			c.opticalText(v.label, tx, cy, 14, 400, ink)
			finish()
			c.hit(q, v.a, v.label)
			x += w + 3
		}
		c.button(model.Rect{X: right - 38, Y: r.Y + 15, W: 38, H: 38}, "photo:layout", "", map[bool]string{true: "layout-dashboard", false: "grid-3x3"}[p.Uniform], "")
		c.photoGallery(model.Rect{X: r.X + 12, Y: r.Y + 68, W: r.W - 24, H: r.H - 109})
		return
	}
	for _, v := range []struct {
		a, icon  string
		selected bool
	}{{"photo:fullscreen", map[bool]string{true: "minimize", false: "maximize"}[p.Fullscreen], false}, {"photo:details", "panel-right", p.Details}, {"photo:favorite", "heart", p.IsFavorite(p.Path)}} {
		q := model.Rect{X: right - 38, Y: r.Y + 15, W: 38, H: 38}
		fill := ""
		if v.selected {
			fill = c.p.Soft
		}
		c.button(q, v.a, "", v.icon, fill)
		if v.a == "photo:favorite" && v.selected {
			c.icon("heart", q.X+10, q.Y+10, 18, "#ffab9a")
		}
		right -= 44
	}
	c.button(model.Rect{X: r.X + 22, Y: r.Y + 15, W: 38, H: 38}, "photo:gallery", "", "arrow-left", "")
	name := filepath.Base(p.Path)
	tw := min(max(30, right-r.X-150), c.measure(name, 14, 540))
	c.opticalText(c.ellipsis(name, tw, 14, 540), r.X+66, cy, 14, 540, c.p.Ink)
	if r.W > 620 && len(p.Album) > 1 {
		c.opticalText(fmt.Sprintf("%d / %d", p.Index+1, max(1, len(p.Album))), r.X+66+tw+6, cy, 12, 400, c.p.Sub)
	}
	stageH := r.H - 168
	if len(p.Album) <= 1 {
		stageH = r.H - 80
	}
	area := model.Rect{X: r.X + 12, Y: r.Y + 68, W: r.W - 24, H: stageH}
	if p.Details && r.W >= 920 {
		area.W -= 285
	}
	stage := map[bool]string{true: "#121214", false: "#e5e4e9"}[c.s.Dark]
	c.rr(area.X, area.Y, area.W, area.H, 25, stage)
	if p.Loading || p.Error != "" || p.Image == nil {
		c.photoWait(area, name)
	} else {
		z := p.EffectiveZoom(area.W, area.H, c.scale) / c.scale
		c.dc.Push()
		c.dc.DrawRoundedRectangle(area.X, area.Y, area.W, area.H, 25)
		c.dc.Clip()
		c.dc.Translate(area.X+area.W/2+p.PanX, area.Y+area.H/2+p.PanY)
		c.dc.Rotate(float64(p.Rotation) * math.Pi / 2)
		fx := z
		if p.Flip {
			fx = -z
		}
		c.dc.Scale(fx, z)
		c.dc.DrawImageAnchored(p.Image, 0, 0, .5, .5)
		c.dc.Pop()
		c.dc.ResetClip()
		c.hit(area, "photo:canvas", "Image canvas")
		if p.GIF != nil && p.GIF.Count() > 1 {
			actionIcon, description := "play", "Play GIF animation"
			if p.GIFPlaying {
				actionIcon, description = "pause", "Pause GIF animation"
			}
			label := fmt.Sprintf("GIF %d/%d", p.GIF.Frame+1, p.GIF.Count())
			w := min(area.W-28, max(112., c.measure(label, 13, 620)+54))
			q := model.Rect{X: area.X + 14, Y: area.Y + 14, W: w, H: 36}
			c.bloomAction(q, "photo:gif", label, actionIcon, "#252528", "#ffffff")
			c.hit(q, "photo:gif", description)
		} else if p.GIFStatus != "" {
			label := "GIF first frame only"
			w := min(area.W-28, c.measure(label, 12, 500)+24)
			c.rr(area.X+14, area.Y+14, w, 30, 15, "#252528")
			c.opticalText(c.ellipsis(label, w-24, 12, 500), area.X+26, area.Y+29, 12, 500, "#ffffff")
		}

		if p.Index > 0 {
			c.photoOverlayButton(model.Rect{X: area.X + 14, Y: area.Y + area.H/2 - 21, W: 42, H: 42}, "photo:prev", "chevron-left")
		}
		if p.Index+1 < len(p.Album) {
			c.photoOverlayButton(model.Rect{X: area.Right() - 56, Y: area.Y + area.H/2 - 21, W: 42, H: 42}, "photo:next", "chevron-right")
		}
		type tool struct{ a, icon, label string }
		row := []tool{{"photo:out", "minus", ""}, {"photo:fit", "", "Fit"}, {"photo:in", "plus", ""}, {"photo:rotate", "rotate-cw", ""}}
		if len(p.Album) > 1 {
			row = append(row, tool{"photo:slideshow", map[bool]string{true: "pause", false: "play"}[p.Slideshow], ""})
		}
		toolW := 8 + float64(len(row))*40.4
		tools := model.Rect{X: area.X + area.W/2 - toolW/2, Y: area.Bottom() - 57, W: toolW, H: 42}
		c.rr(tools.X, tools.Y, tools.W, tools.H, 23, "#252528")
		for i, v := range row {
			q := model.Rect{X: tools.X + 4 + float64(i)*40.4, Y: tools.Y + 4, W: 40, H: 34}
			finish := c.beginPress(q, v.a)
			if c.s.Hover == v.a {
				c.rr(q.X, q.Y, q.W, q.H, 18, "#414145")
			}
			if v.icon != "" {
				c.icon(v.icon, q.X+11.5, q.Y+8.5, 17, "#ffffff")
			} else {
				label := v.label
				if p.Zoom > 0 {
					fit := *p
					fit.Zoom = 0
					label = fmt.Sprintf("%.0f%%", 100*p.Zoom/fit.EffectiveZoom(area.W, area.H, c.scale))
				}
				c.opticalCentered(label, q.X+q.W/2, q.Y+17, 13, 400, "#ffffff")
			}
			finish()
			c.hit(q, v.a, map[bool]string{true: v.label, false: v.icon}[v.label != ""])
		}
	}
	if p.Details {
		dw := 275.
		x := area.Right() + 10
		if r.W < 920 {
			x = r.Right() - dw - 12
		}
		c.photoDetails(model.Rect{X: x, Y: r.Y + 68, W: dw, H: stageH})
	}
	if len(p.Album) > 1 {
		c.photoFilm(model.Rect{X: r.X, Y: r.Bottom() - 100, W: r.W, H: 100})
	}
}
func (c *canvas) photoOverlayButton(q model.Rect, a, icon string) {
	defer c.beginPress(q, a)()
	fill := "#17171a"
	if c.s.Hover == a {
		fill = "#303034"
	}
	c.rr(q.X, q.Y, q.W, q.H, 22, fill)
	c.icon(icon, q.X+13, q.Y+13, 16, "#d8d7dc")
	c.hit(q, a, icon)
}
func (c *canvas) photoWait(area model.Rect, name string) {
	p := &c.s.Photo
	cx, cy := area.X+area.W/2, area.Y+area.H/2
	label, sub, icon := "Opening image", p.Progress.Stage, "image"
	if sub == "" {
		sub = "Reading image header"
	}
	if p.Error != "" {
		label = "Image could not be opened"
		sub = p.Error
		icon = "image"
	}
	c.rr(cx-34, cy-88, 68, 68, 23, c.p.Soft)
	c.icon(icon, cx-18, cy-72, 36, c.p.Active)
	c.opticalCentered(label, cx, cy+3, 19, 630, c.p.Ink)
	c.opticalCentered(c.ellipsis(sub, area.W-30, 14, 400), cx, cy+36, 14, 400, c.p.Sub)
	if p.Loading {
		c.opticalCentered(c.ellipsis(name, area.W-30, 13, 400), cx, cy+61, 13, 400, c.p.Sub)
		if p.Progress.Width > 0 {
			c.opticalCentered(fmt.Sprintf("%d × %d px (%s)", p.Progress.Width, p.Progress.Height, bytesLabel(uint64(p.Progress.Bytes))), cx, cy+84, 12, 400, c.p.Sub)
		}
	} else {
		c.bloomAction(model.Rect{X: cx - 85, Y: cy + 60, W: 170, H: 39}, "photo:open", "Open photos", "image-plus", c.p.Active, c.p.Paper)
	}
}
func (c *canvas) photoThumb(im image.Image, q model.Rect, rad float64) {
	if im == nil {
		c.rr(q.X, q.Y, q.W, q.H, rad, c.p.Soft)
		c.icon("image", q.X+q.W/2-12, q.Y+q.H/2-12, 24, c.p.Sub)
		return
	}
	w, h := int(math.Round(q.W*c.scale)), int(math.Round(q.H*c.scale))
	c.blitArt(q, c.artRaster(im, w, h, 0, -int(rad*c.scale), true))
}
func (c *canvas) photoFilm(r model.Rect) {
	p := &c.s.Photo
	n := len(p.Album)
	if n == 0 {
		return
	}
	cnt := min(n, max(1, int((r.W-42-41)/69)+1))
	start := max(0, min(n-cnt, p.Index-cnt/2+p.FilmOffset))
	width := float64(cnt)*69 - 5
	if p.Index >= start && p.Index < start+cnt {
		width += 41
	}
	x := r.X + (r.W-width)/2
	for i := start; i < min(n, start+cnt); i++ {
		path := p.Album[i]
		active := i == p.Index
		w, h := 64., 56.
		if active {
			w, h = 93, 62
			x += 6
		}
		q := model.Rect{X: x, Y: r.Y + (r.H-h)/2, W: w, H: h}
		im := p.Thumbs[path]
		if active && p.Image != nil {
			im = p.Image
		}
		c.photoThumb(im, q, 9)
		if active {
			c.stroke(q.X-4, q.Y-4, q.W+8, q.H+8, 13, c.p.Pop)
			c.stroke(q.X-3, q.Y-3, q.W+6, q.H+6, 12, c.p.Pop)
			x += 6
		}
		c.hit(q, "photo:frame:"+path, filepath.Base(path))
		x += w + 5
	}
	c.scrolls = append(c.scrolls, ScrollRegion{r, "@photo-film", max(0, n-p.Index-1)})
}
func (c *canvas) photoGallery(r model.Rect) {
	p := &c.s.Photo
	c.rr(r.X, r.Y, r.W, r.H, 25, c.p.Paper)
	paths := p.GalleryPaths()
	if p.FolderScanning && !p.FavoritesOnly {
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		c.icon("folder-open", cx-20, cy-50, 40, c.p.Active)
		c.opticalCentered("Reading folder…", cx, cy+12, 20, 620, c.p.Ink)
		c.opticalCentered("Loading photo names only", cx, cy+40, 13, 400, c.p.Sub)
		return
	}
	if len(paths) == 0 {
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		icon, label, sub, action, button := "images", "Your photo library", "Choose images from your device.", "photo:open", "Open photos"
		if p.FavoritesOnly {
			icon, label, sub, action, button = "heart", "No favorites yet", "Save the photos you want to revisit.", "photo:all", "Browse library"
		}
		c.rr(cx-35, cy-85, 70, 70, 24, c.p.Soft)
		c.icon(icon, cx-18, cy-68, 36, c.p.Active)
		c.opticalCentered(label, cx, cy+10, 20, 630, c.p.Ink)
		c.opticalCentered(sub, cx, cy+40, 14, 400, c.p.Sub)
		c.bloomAction(model.Rect{X: cx - 90, Y: cy + 66, W: 180, H: 39}, action, button, "", c.p.Active, c.p.Paper)
		return
	}
	x, y, w := r.X+18, r.Y+19, r.W-36
	// Library/Favorites is already selected above; count belongs in the footer.
	cols := 6
	if p.Uniform || r.W < 920 {
		cols = 4
	}
	if r.W < 620 {
		cols = 2
	}
	cw := (w - float64(cols-1)*6) / float64(cols)
	rh := min(205., max(118., r.W*.13))
	rows := max(1, int((r.Bottom()-y)/max(1, rh+6)))
	start := min(max(0, p.BrowseOffset), max(0, len(paths)-cols))
	used := make([][]bool, rows)
	for i := range used {
		used[i] = make([]bool, cols)
	}
	c.scrolls = append(c.scrolls, ScrollRegion{r, "@photo-gallery", max(0, len(paths)-cols)})
	for i := start; i < len(paths); i++ {
		span, rs := 1, 1
		if !p.Uniform && cols >= 4 && len(paths) >= 5 && i == start {
			span, rs = 2, 2
			if rows < 2 {
				rs = 1
			}
		}
		if !p.Uniform && cols == 6 && (i-start == 1 || i-start == 5) {
			span = 2
		}
		found := false
		rr, cc := 0, 0
		for j := 0; j < rows && !found; j++ {
			for k := 0; k < cols && !found; k++ {
				if j+rs > rows || k+span > cols {
					continue
				}
				ok := true
				for a := j; a < j+rs; a++ {
					for b := k; b < k+span; b++ {
						if used[a][b] {
							ok = false
						}
					}
				}
				if ok {
					found = true
					rr, cc = j, k
				}
			}
		}
		if !found {
			break
		}
		for a := rr; a < rr+rs; a++ {
			for b := cc; b < cc+span; b++ {
				used[a][b] = true
			}
		}
		q := model.Rect{X: x + float64(cc)*(cw+6), Y: y + float64(rr)*(rh+6), W: cw*float64(span) + float64(span-1)*6, H: rh*float64(rs) + float64(rs-1)*6}
		path := paths[i]
		im := p.Thumbs[path]
		if path == p.Path && p.Image != nil {
			im = p.Image
		}
		rad := 12.
		if rs == 2 {
			rad = 24
		}
		c.photoThumb(im, q, rad)
		if p.IsFavorite(path) {
			c.icon("heart", q.Right()-28, q.Bottom()-28, 18, "#ffab9a")
		}
		c.hit(q, "photo:view:"+path, filepath.Base(path))
	}
	c.opticalText(fmt.Sprintf("%d photos", len(paths)), r.X+11, r.Bottom()+20, 12, 400, c.p.Sub)
	libraryLabel := "Local library"
	if p.FolderPartial && !p.FavoritesOnly {
		libraryLabel = "Scan limit reached"
	}
	c.rightText(libraryLabel, r.Right()-11, c.opticalBaseline(r.Bottom()+20, 12, 400), 12, 400, c.p.Sub)
}
func (c *canvas) photoDetails(r model.Rect) {
	p := &c.s.Photo
	c.rr(r.X, r.Y, r.W, r.H, 22, c.p.Chrome)
	x, y, w := r.X+16, r.Y+16, r.W-32
	c.trackedText("Details", x, c.opticalBaseline(y+19, 18, 630), 18, 630, -.5, c.p.Ink)
	c.button(model.Rect{X: r.Right() - 54, Y: y, W: 38, H: 38}, "photo:details", "", "x", "")
	y += 65
	if p.Image == nil {
		c.opticalText("Image not loaded", x, y, 13, 400, c.p.Sub)
		return
	}
	dimW, dimH := p.Dimensions()
	for _, v := range []struct{ label, value string }{{"File", filepath.Base(p.Path)}, {"Dimensions", fmt.Sprintf("%.0f × %.0f px", dimW, dimH)}, {"Size", bytesLabel(uint64(max(0, p.Bytes)))}, {"Modified", p.Modified.Format("02 Jan 2006, 15:04")}} {
		c.opticalText(v.label, x, y, 12, 400, c.p.Sub)
		c.opticalText(c.ellipsis(v.value, w, 14, 400), x, y+24, 14, 400, c.p.Ink)
		y += 70
	}
	if len(p.Colors) > 0 {
		c.opticalText("Image colors", x, y, 12, 400, c.p.Sub)
		y += 21
		cw := (w - 12) / 5
		for i, v := range p.Colors {
			q := model.Rect{X: x + float64(i)*(cw+3), Y: y, W: cw, H: 48}
			if i == 0 {
				c.roundCorners(q, 19, 4, 4, 19, v)
			} else if i == len(p.Colors)-1 {
				c.roundCorners(q, 4, 19, 19, 4, v)
			} else {
				c.rr(q.X, q.Y, q.W, q.H, 4, v)
			}
			c.hit(q, "photo:color:"+v, "Copy "+v)
		}
	}
}
