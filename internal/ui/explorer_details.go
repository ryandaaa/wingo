package ui

import (
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
	"math"
	"path/filepath"
	"strings"
)

func (c *canvas) inspectorHeader(r model.Rect) {
	c.opticalText("Details", r.X+12, r.Y+15, 16, 750, c.p.Ink)
	c.button(model.Rect{X: r.Right() - 30, Y: r.Y, W: 28, H: 30}, "detail:close", "", "x", "")
}
func (c *canvas) inspectorEmpty(r model.Rect, label string) {
	if r.W < 105 || r.H < 90 {
		return
	}
	x := r.X + r.W/2
	y := r.Y + min(r.H*.42, 150.)
	c.icon("panel-right", x-14, y-14, 28, c.p.Sub)
	c.center(c.ellipsis(label, r.W-18, 13, 620), x, y+35, 13, 620, c.p.Ink)
}
func (c *canvas) inspectorIdentity(r model.Rect, y float64, name, icon, kind, size string) float64 {
	x := r.X + 14
	accent := c.p.Primary
	if c.s.Dark {
		accent = c.p.Pop
	}
	// The identity owns its own line. No cramped icon beside a truncated name.
	if icon != "" {
		c.icon(icon, x, y+2, 43, accent)
		y += 65
	} else {
		y += 17
	}
	titleSize := 20.
	if icon == "" {
		titleSize = 18
	}
	if r.W < 158 {
		titleSize = 17
	}
	c.txt(c.ellipsis(name, r.W-28, titleSize, 750), x, y, titleSize, 750, c.p.Ink)
	meta := kind
	if size != "" {
		meta += "  /  " + size
	}
	c.txt(c.ellipsis(meta, r.W-28, 13, 400), x, y+21, 13, 400, c.p.Sub)
	y += 43
	c.line(x, y, r.Right()-14, y, c.p.Soft)
	return y + 25
}
func (c *canvas) inspectorDate(r model.Rect, y float64, label, date, clock string) float64 {
	if y+37 > r.Bottom() {
		return y
	}
	c.txt(label, r.X+14, y+6, 12, 620, c.p.Sub)
	c.txt(c.ellipsis(date, r.W-72, 14, 620), r.X+14, y+27, 14, 620, c.p.Ink)
	if r.W >= 156 && clock != "" {
		c.rightText(clock, r.Right()-12, y+26, 12, 400, c.p.Sub)
	}
	return y + 54
}
func (c *canvas) tailText(v string, w, size float64) string {
	if c.measure(v, size, 400) <= w {
		return v
	}
	runes := []rune(v)
	for n := 1; n < len(runes); n++ {
		part := "…" + string(runes[n:])
		if c.measure(part, size, 400) <= w {
			return part
		}
	}
	return "…"
}
func (c *canvas) inspectorLocation(r model.Rect, y float64, path string) float64 {
	if y+57 > r.Bottom() {
		return y
	}
	name := filepath.Base(path)
	parent := filepath.Dir(path)
	ex := &c.s.Explorer
	if !ex.ReadOnly && model.Inside(ex.Root, path) {
		rel, err := filepath.Rel(ex.Root, path)
		if err == nil {
			if rel == "." {
				name = "Preview workspace"
				parent = ""
			} else {
				name = filepath.Base(rel)
				parent = "Preview workspace"
			}
		}
	}
	c.line(r.X+14, y-9, r.Right()-14, y-9, c.p.Soft)
	c.txt("Location", r.X+14, y+7, 12, 620, c.p.Sub)
	c.txt(c.ellipsis(name, r.W-24, 13, 620), r.X+14, y+27, 14, 620, c.p.Ink)
	if parent != "" {
		c.txt(c.tailText(parent, r.W-24, 11), r.X+12, y+43, 11, 400, c.p.Sub)
	}
	return y + 68
}
func (c *canvas) detailsPane(r model.Rect) float64 {
	if r.W < 90 {
		return r.Y
	}
	t, ok := c.s.InspectorTarget()
	if !ok {
		c.inspectorHeader(r)
		if n := len(c.s.Explorer.SelectedPaths()); n > 1 {
			c.inspectorEmpty(r, fmt.Sprintf("%d items selected", n))
		} else {
			c.inspectorEmpty(r, "Select a file or folder")
		}
		return r.Y + min(r.H*.42, 150) + 42
	}
	if t.Folder {
		return c.bloomFolderInspector(r, t)
	}
	return c.bloomFileInspector(r, t)
}

// A split inspector cannot fit in a narrow work area. The same approved
// object cards become a dedicated, clipped, scrollable detail page, without
// any controls from the hidden file list being left interactive.
func (c *canvas) compactFilesInspector(r model.Rect) {
	header := model.Rect{X: r.X + 8, Y: r.Y + 8, W: r.W - 16, H: 36}
	c.inspectorHeader(header)
	if c.s.FilesFullscreen {
		c.button(model.Rect{X: header.Right() - 176, Y: header.Y, W: 136, H: 30}, "files:fullscreen", "Exit fullscreen (F11)", "", c.p.Soft)
	}
	width := max(1., min(440., r.W-28))
	view := model.Rect{X: r.X + (r.W-width)/2, Y: r.Y + 48, W: width, H: max(0, r.H-66)}
	ex := &c.s.Explorer
	target, ok := c.s.InspectorTarget()
	if ex.NamespaceKey() != "" {
		_, ok = ex.NamespaceEntry(ex.Tab().Current.Selected)
	}
	if !ok {
		label := "Select a file or folder"
		if n := len(ex.SelectedPaths()); n > 1 {
			label = fmt.Sprintf("%d items selected", n)
		}
		c.inspectorEmpty(view, label)
		return
	}
	const step = 56.
	scroll := max(0, min(12, c.s.FilesDetailScroll))
	// In the compact folder view the final scroll step can settle on the
	// actual metadata block, not a cropped action button. Smaller steps
	// remain available before that point.
	heroH := min(218., max(114., view.H*.50))
	metadataOffset := heroH + 61
	metadataStep := int(math.Ceil(metadataOffset / step))
	offsetFor := func(pos int) float64 {
		if ex.NamespaceKey() == "" && target.Folder && pos >= metadataStep {
			return metadataOffset + float64(pos-metadataStep)*step
		}
		return float64(pos) * step
	}
	offset := offsetFor(scroll)
	// Existing card builders keep their original top spacing. The scrolling
	// body's own header is above the viewport and cannot receive hits.
	virt := model.Rect{X: view.X, Y: view.Y - 40 - offset, W: view.W, H: 680}
	bottom := virt.Y
	startHits, startScrolls := len(c.hits), len(c.scrolls)
	render := func() {
		c.clipViewport(view, func() {
			if ex.NamespaceKey() != "" {
				bottom = c.namespaceDetails(virt)
			} else if target.Folder {
				bottom = c.bloomFolderInspector(virt, target, view.H*.50)
			} else {
				bottom = c.bloomFileInspector(virt, target, view.H*.48)
			}
		})
		// A mostly clipped action row has no usable hit target.
		out := c.hits[:startHits]
		for _, h := range c.hits[startHits:] {
			if h.Rect.H < 24 && (h.Action == "inspector:parent" || strings.HasPrefix(h.Action, "inspector:copy:") || strings.HasPrefix(h.Action, "inspector:open:") || strings.HasPrefix(h.Action, "inspector:child:")) {
				continue
			}
			out = append(out, h)
		}
		c.hits = out
	}
	render()
	overflow := max(0., bottom-view.Bottom()+offset)
	limit := max(0, int(math.Ceil(overflow/step)))
	if ex.NamespaceKey() == "" && target.Folder && limit > 0 {
		limit = max(limit, metadataStep)
		if overflow > metadataOffset {
			limit = metadataStep + int(math.Ceil((overflow-metadataOffset)/step))
		}
	}
	if scroll > limit {
		// A new target or resized area may be smaller than the prior one.
		// Repaint only the viewport, preserving the fixed header.
		c.hits = c.hits[:startHits]
		c.scrolls = c.scrolls[:startScrolls]
		c.rr(view.X, view.Y, view.W, view.H, 0, c.p.Chrome)
		virt.Y = view.Y - 40 - offsetFor(limit)
		scroll = limit
		render()
	}
	if limit > 0 {
		track := model.Rect{X: r.Right() - 8, Y: view.Y + 4, W: 3, H: max(1, view.H-8)}
		h := min(track.H, max(24, track.H*view.H/(view.H+float64(limit)*step)))
		c.rr(track.X, track.Y, track.W, track.H, 1.5, c.p.Soft)
		c.rr(track.X, track.Y+(track.H-h)*float64(scroll)/float64(limit), track.W, h, 1.5, blendColor(c.p.Chrome, c.p.Sub, .68))
	}
	c.scrolls = append(c.scrolls, ScrollRegion{model.Rect{X: r.X, Y: view.Y, W: r.W, H: view.H}, "@files-detail", limit})
}
