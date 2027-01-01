package ui

import (
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
	"path/filepath"
	"unicode"
)

// Long filenames should remain understandable. Prefer breaks at meaningful
// delimiters, preserve the characters, and ellipsize only the final line.
func (c *canvas) wrapFileName(name string, width, size float64, limit int) []string {
	if width <= 0 || limit <= 0 {
		return nil
	}
	runes := []rune(name)
	var out []string
	for len(runes) > 0 && len(out) < limit {
		if len(out) == limit-1 {
			out = append(out, c.ellipsis(string(runes), width, size, 750))
			break
		}
		n := 0
		for n < len(runes) && c.measure(string(runes[:n+1]), size, 750) <= width {
			n++
		}
		if n == 0 {
			n = 1
		}
		if n < len(runes) {
			for j := n - 1; j >= max(1, n/3); j-- {
				ch := runes[j]
				if unicode.IsSpace(ch) || ch == '_' || ch == '-' {
					n = j + 1
					break
				}
			}
			dot := -1
			for j := len(runes) - 1; j > 0; j-- {
				if runes[j] == '.' {
					dot = j
					break
				}
			}
			if dot > 0 && n > dot && len(runes)-dot <= 12 {
				n = dot
			}
		}
		out = append(out, string(runes[:n]))
		runes = runes[n:]
	}
	return out
}

// A file is an object, not a generic vertical stack of metadata. Echo the
// approved Living Folder and print artwork with a folded document sleeve.
// Actual cached thumbnails are preferred; the small illustration is a
// file-type fallback, never presented as real content.
func (c *canvas) bloomFileInspector(r model.Rect, t model.InspectorTarget, compactVisual ...float64) float64 {
	v := t.Entry
	if !t.Known {
		c.inspectorHeader(r)
		for i, line := range c.wrapFileName(filepath.Base(t.Path), r.W-8, 19, 3) {
			c.txt(line, r.X+2, r.Y+58+float64(i)*24, 19, 750, c.p.Ink)
		}
		c.txt("Reading details…", r.X+2, r.Y+142, 13, 400, c.p.Sub)
		return r.Y + 160
	}
	c.inspectorHeader(r)
	var thumb model.ThumbResult
	var has bool
	if model.IsPhoto(v.Name) {
		thumb, has = c.s.Explorer.Thumbnails.GetInspectorPhoto(c.s.Explorer.Root, v, c.s.Explorer.Async, c.s.NativeMode)
	} else {
		thumb, has = c.s.Explorer.Thumbnails.GetOrRequest(c.s.Explorer.Root, v, c.s.Explorer.Async, c.s.NativeMode)
	}
	x, y, w := r.X+2, r.Y+53, r.W-4
	titleSize := 20.
	if w < 190 {
		titleSize = 17
	}
	lines := c.wrapFileName(v.Name, w-30, titleSize, 3)
	lineH := titleSize + 4
	photo := model.IsPhoto(v.Name)
	hasImage := has && thumb.Image != nil
	fullBleed := hasImage && photo
	visualH := 44.
	if hasImage {
		visualH = min(160., max(70., r.H*.26))
		if fullBleed {
			b := thumb.Image.Bounds()
			visualH = min(200., max(90., min(r.H*.36, w*float64(b.Dy())/float64(b.Dx()))))
		}
	}
	if hasImage && len(compactVisual) > 0 {
		visualH = min(visualH, max(70., compactVisual[0]))
	} else if hasImage {
		// Keep the fact band and actions visible in a short split pane.
		// The selected image still fills the width; only its preview crop
		// height shrinks when necessary.
		reserve := 215. + float64(len(lines))*lineH
		if photo {
			reserve += 14
		}
		visualH = min(visualH, max(70., r.H-reserve))
	}
	h := visualH + float64(len(lines))*lineH + 20
	if has && thumb.Image != nil {
		h += 24
	}
	// Shallow second sheet, with a visibly folded front corner.
	back := "#b4a1ef"
	front := "#fff7df"
	fold := "#e9c987"
	ink := "#342650"
	if model.IsPhoto(v.Name) {
		back = "#83cbb0"
		front = "#faf6da"
		fold = "#d9d8ad"
		ink = "#173b33"
	}
	if model.IsBrowseArchive(v.Name) {
		back = "#f4be68"
		front = "#fff3d5"
		fold = "#dfb86d"
		ink = "#382b1c"
	}
	if !fullBleed {
		c.rr(x+9, y-6, w-9, h+3, 17, back)
	}
	if fullBleed {
		c.roundCorners(model.Rect{X: x, Y: y, W: w, H: h}, 14, 14, 15, 15, front)
	} else {
		c.dc.SetHexColor(front)
		c.dc.MoveTo(x, y+13)
		c.dc.QuadraticTo(x, y, x+13, y)
		c.dc.LineTo(x+w-30, y)
		c.dc.LineTo(x+w, y+30)
		c.dc.LineTo(x+w, y+h-15)
		c.dc.QuadraticTo(x+w, y+h, x+w-15, y+h)
		c.dc.LineTo(x+15, y+h)
		c.dc.QuadraticTo(x, y+h, x, y+h-15)
		c.dc.ClosePath()
		c.dc.Fill()
		c.dc.SetHexColor(fold)
		c.dc.MoveTo(x+w-30, y)
		c.dc.LineTo(x+w, y+30)
		c.dc.LineTo(x+w-23, y+30)
		c.dc.QuadraticTo(x+w-30, y+30, x+w-30, y+23)
		c.dc.ClosePath()
		c.dc.Fill()
	}
	kind := v.Kind()
	size := "Size unavailable"
	if v.InfoKnown {
		size = bytesLabel(uint64(max(0, v.Size)))
	}
	// The preview and the type/size are a single composed cover, not a
	// decorated header next to a generic icon.
	if fullBleed {
		c.bloomCoverPhoto(thumb.Image, model.Rect{X: x, Y: y, W: w, H: visualH})
	} else if hasImage {
		c.drawThumbnail(thumb.Image, model.Rect{X: x + 14, Y: y + 12, W: w - 50, H: visualH - 12})
	} else {
		// Plain type and file size on the paper, no fake document SVG.
		// Both labels share the actual usable paper width, excluding the
		// folded corner. A guaranteed gap avoids text colliding in narrow panes.
		metaW := max(0., w-53)
		sizeW := min(c.measure(size, 12, 400), metaW*.47)
		kindW := max(0., metaW-sizeW-10)
		c.txt(c.ellipsis(kind, kindW, 13, 620), x+15, y+28, 13, 620, ink)
		c.rightText(c.ellipsis(size, sizeW, 12, 400), x+w-38, y+28, 12, 400, ink)
	}

	ty := y + visualH + 24
	for i, line := range lines {
		c.txt(line, x+15, ty+float64(i)*lineH, titleSize, 750, ink)
	}
	metaY := ty + float64(len(lines)-1)*lineH + 24
	if has && thumb.Image != nil {
		c.txt(c.ellipsis(kind, w*.55, 12, 620), x+15, metaY, 12, 620, ink)
		c.rightText(c.ellipsis(size, w*.40-15, 12, 400), x+w-15, metaY, 12, 400, ink)
	}
	next := c.bloomInspectorActions(r, y+h+12, t) + 18
	// Metadata belongs to a single horizontal fact band. No stacked
	// Location/Modified table for ordinary file identities.
	bottom := next
	if next+50 <= r.Bottom() {
		bottom = next + 50
		left := r.X + 2
		inner := r.W - 4
		locW := inner * .36
		dateW := inner * .39
		timeW := inner - locW - dateW
		c.txt("Location", left, next+12, 12, 400, c.p.Sub)
		c.txt(c.ellipsis(filepath.Base(filepath.Dir(t.Path)), locW-9, 13, 620), left, next+34, 13, 620, c.p.Ink)
		dateX := left + locW
		c.txt("Modified", dateX, next+12, 12, 400, c.p.Sub)
		timeX := dateX + dateW
		c.txt("Time", timeX, next+12, 12, 400, c.p.Sub)
		if v.InfoKnown {
			c.txt(c.ellipsis(v.Modified.Format("2 Jan 2006"), dateW-8, 13, 620), dateX, next+34, 13, 620, c.p.Ink)
			c.txt(c.ellipsis(v.Modified.Format("15:04"), timeW, 13, 620), timeX, next+34, 13, 620, c.p.Ink)
		} else {
			c.txt(c.ellipsis("Unavailable", dateW-8, 13, 400), dateX, next+34, 13, 400, c.p.Sub)
		}
		if has && thumb.Width > 0 && thumb.Height > 0 && next+63 < r.Bottom() {
			c.txt(fmt.Sprintf("%d × %d pixels", thumb.Width, thumb.Height), left, next+62, 12, 400, c.p.Sub)
			bottom = next + 70
		}
	}
	return bottom
}
