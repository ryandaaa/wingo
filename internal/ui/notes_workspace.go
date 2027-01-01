package ui

import (
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
	"strings"
	"time"
)

// Palette and geometry from the owner-supplied Bloom-Notes-01.html. This
// independent utility uses Astra's soft graphite/lavender palette.
func NotesPalette(dark bool) Palette {
	if dark {
		return Palette{Chrome: "#29292d", Paper: "#202024", Ink: "#f1f0f3", Sub: "#acabb4", Soft: "#303034", Active: "#d4c1f8", Primary: "#d4c1f8", Pop: "#b9a4de"}
	}
	return Palette{Chrome: "#eeedf1", Paper: "#faf9fc", Ink: "#26242b", Sub: "#686671", Soft: "#e9e8ee", Active: "#decdf9", Primary: "#decdf9", Pop: "#674a9e"}
}
func noteOn(dark bool) string {
	if dark {
		return "#2c2141"
	}
	return "#32214d"
}
func noteChip(dark bool) string {
	if dark {
		return "#39383f"
	}
	return "#e8e5ed"
}
func noteLine(dark bool) string {
	if dark {
		return "#2a2a2e"
	}
	return "#eae8ef"
}

type NotesRects struct{ Sidebar, Workspace, Toolbar, Title, Body, Footer, FindBar model.Rect }

func NoteWorkspaceLayout(w, h float64) NotesRects {
	side := 308.
	if w <= 850 {
		side = 260
	}
	if w <= 760 {
		side = 0
	}
	r := NotesRects{}
	if side > 0 {
		r.Sidebar = model.Rect{X: 10, Y: 10, W: side, H: max(1, h-20)}
	}
	x := 10.
	if side > 0 {
		x += side + 8
	}
	r.Workspace = model.Rect{X: x, Y: 10, W: max(1, w-x-10), H: max(1, h-20)}
	a := r.Workspace
	r.Toolbar = model.Rect{X: a.X, Y: a.Y, W: a.W, H: 54}
	r.Footer = model.Rect{X: a.X, Y: a.Bottom() - 38, W: a.W, H: 38}
	page := min(722., a.W)
	pad := 50.
	top := 38.
	if w <= 850 {
		pad = 30
		top = 32
	}
	if w <= 760 {
		pad = 22
		top = 27
	}
	xx := a.X + (a.W-page)/2 + pad
	ww := max(1, page-2*pad)
	r.Title = model.Rect{X: xx, Y: r.Toolbar.Bottom() + top, W: ww, H: 52}
	r.Body = model.Rect{X: xx, Y: r.Title.Bottom() + 16, W: ww, H: max(1, r.Footer.Y-r.Title.Bottom()-37)}
	return r
}

// The find strip is only present on request. Use the same geometry for
// renderer and native edit HWNDs so the strip never covers live text.
func NoteWorkspaceFindLayout(w, h float64, open bool) NotesRects {
	r := NoteWorkspaceLayout(w, h)
	if open {
		if r.Body.H < 65 {
			// A short editor replaces the formatting toolbar during Find instead
			// of clipping the live native text or covering the footer.
			r.FindBar = model.Rect{X: r.Title.X, Y: r.Toolbar.Y + 8, W: r.Title.W, H: 34}
		} else {
			r.FindBar = model.Rect{X: r.Title.X, Y: r.Toolbar.Bottom() + 6, W: r.Title.W, H: 34}
			r.Title.Y += 44
			r.Body.Y += 44
			r.Body.H -= 44
		}
	}
	return r
}

// Keep the normal notes surface unchanged without images. The attachment
// strip uses part of the editor's bottom, never overlaps the native text HWND.
func NoteImageStrip(body model.Rect) (model.Rect, model.Rect) {
	if body.H < 82 {
		return body, model.Rect{}
	}
	h := min(90., body.H*.32)
	strip := model.Rect{X: body.X, Y: body.Bottom() - h, W: body.W, H: h}
	body.H -= h + 10
	return body, strip
}
func (c *canvas) noteWorkspace() {
	old := c.p
	c.p = utilityPalette(NotesPalette(c.s.Dark), c.s)
	defer func() { c.p = old }()
	r := c.windowRect()
	w := &c.s.NoteSpace
	c.appFrame(r, 27, c.p.Chrome)

	if !w.Ready {
		c.notesLibraryWaiting(model.Rect{X: r.X + 10, Y: r.Y + 10, W: r.W - 20, H: r.H - 20})
		return
	}
	lr := NoteWorkspaceFindLayout(r.W, r.H, w.FindOpen)
	offset := func(v model.Rect) model.Rect { v.X += r.X; v.Y += r.Y; return v }
	a := offset(lr.Workspace)
	c.rr(a.X, a.Y, a.W, a.H, 22, c.p.Paper)
	if lr.Sidebar.W > 0 {
		c.notesSide(offset(lr.Sidebar))
	} else if c.s.Panel == "Notes sidebar" {
		// List is the complete content surface on narrow windows.
		c.rr(a.X, a.Y, a.W, a.H, 22, c.p.Chrome)
		c.notesSide(a)
		return
	}

	if _, ok := w.CurrentNote(); !ok {
		if lr.Sidebar.W == 0 {
			c.button(model.Rect{X: a.X + 12, Y: a.Y + 10, W: 34, H: 33}, "notes:sidebar", "", "menu", "")
		}
		cx, cy := a.X+a.W/2, a.Y+a.H*.45
		title, caption := "No notes", "A blank page is a good place to start."
		if w.Filter == "Pinned" {
			title = "No pinned notes"
			caption = "Pin a note to keep it close."
		}
		if w.Filter == "Trash" {
			title = "Trash is empty"
			caption = "Deleted notes will appear here."
		}
		c.center(title, cx, cy, 20, 620, c.p.Ink)
		c.center(c.ellipsis(caption, a.W-30, 13, 400), cx, cy+27, 13, 400, c.p.Sub)
		if w.Filter == "All notes" && w.Ready {
			c.bloomAction(model.Rect{X: cx - 62, Y: cy + 47, W: 124, H: 39}, "notes:new", "New note", "plus", c.p.Active, utilityOn(noteOn(c.s.Dark), c.s, c.p.Active))
		}
	} else {
		tb, title, body, foot := offset(lr.Toolbar), offset(lr.Title), offset(lr.Body), offset(lr.Footer)
		if w.ImageExpanded && len(w.ImagePreviews) > 0 {
			c.rr(a.X, a.Y, a.W, a.H, 22, c.p.Paper)
			c.button(model.Rect{X: a.X + 12, Y: a.Y + 9, W: 36, H: 36}, "notes:image-close", "", "arrow-left", noteChip(c.s.Dark))
			c.opticalText(fmt.Sprintf("Image %d of %d", w.ImageIndex+1, len(w.ImagePreviews)), a.X+60, a.Y+27, 14, 600, c.p.Ink)
			if len(w.ImagePreviews) > 1 {
				c.button(model.Rect{X: a.Right() - 90, Y: a.Y + 9, W: 36, H: 36}, "notes:image-prev", "", "chevron-left", "")
				c.button(model.Rect{X: a.Right() - 48, Y: a.Y + 9, W: 36, H: 36}, "notes:image-next", "", "chevron-right", "")
			}
			if im := w.ImagePreviews[w.ImageIndex]; im != nil {
				c.drawThumbnail(im, model.Rect{X: a.X + 18, Y: a.Y + 58, W: a.W - 36, H: max(1, a.H-76)})
			}
			return
		}
		if !w.FindOpen || lr.FindBar.Y >= lr.Toolbar.Bottom() {
			c.notesToolbar(tb)
		}
		if w.FindOpen {
			c.noteFindStrip(offset(lr.FindBar))
		}
		if len(w.ImagePreviews) > 0 {
			var strip model.Rect
			body, strip = NoteImageStrip(body)
			if strip.H > 0 {
				c.noteImageStrip(strip)
			}
		}
		c.line(a.X, tb.Bottom(), a.Right(), tb.Bottom(), noteLine(c.s.Dark))
		if !c.s.NativeMode || c.s.Panel == "Notes format" || c.s.Panel == "Notes sidebar" {
			if w.DraftTitle != "" {
				c.trackedText(c.ellipsis(w.DraftTitle, title.W, 32, 630), title.X, c.opticalBaseline(title.Y+title.H/2, 32, 630), 32, 630, -1.35, c.p.Ink)
			} else {
				c.opticalText("Untitled", title.X, title.Y+title.H/2, 32, 620, c.p.Sub)
			}
			if w.DraftBody == "" {
				c.txt("Start writing…", body.X, body.Y+17, 15, 400, c.p.Sub)
			}
			yy := body.Y + 17
			for _, line := range strings.Split(w.DraftBody, "\n") {
				if yy > body.Bottom() {
					break
				}
				c.txt(c.ellipsis(line, body.W, 15, 400), body.X, yy, 15, 400, c.p.Ink)
				if line == "" {
					yy += 12
				} else {
					yy += 25.5
				}
			}
		}
		c.line(foot.X, foot.Y, foot.Right(), foot.Y, noteLine(c.s.Dark))
		status, icon, ink := w.Status, "check", c.p.Sub
		if status == "" {
			status = "Saved"
		}
		if w.Dirty {
			status, icon = "Saving changes", "refresh-cw"
		}
		if n, ok := w.CurrentNote(); ok && !n.Trashed.IsZero() {
			status, icon = "In trash", "trash-2"
		}
		if w.Error != "" {
			status, icon = w.Error, "triangle-alert"
			if w.Dirty {
				status = "Not saved: " + status
			}
			ink = "#84352b"
			if c.s.Dark {
				ink = "#ffc2b9"
			}
		}
		words := w.WordCount()
		wordLabel := fmt.Sprintf("%d words", words)
		if words == 1 {
			wordLabel = "1 word"
		}
		wordWidth := c.measure(wordLabel, 11, 400)
		right := foot.Right() - 18
		statusW := min(foot.W-70, right-wordWidth-18-(foot.X+38))
		if w.Dirty && w.Error != "" && foot.W >= 310 {
			retry := model.Rect{X: right - wordWidth - 82, Y: foot.Y + 5, W: 64, H: 28}
			c.button(retry, "notes:save", "Retry", "", noteChip(c.s.Dark))
			statusW = min(statusW, retry.X-12-(foot.X+38))
		}
		c.icon(icon, foot.X+18, foot.Y+12, 14, ink)
		c.opticalText(c.ellipsis(status, max(0, statusW), 11, 400), foot.X+38, foot.Y+19, 11, 400, ink)
		c.rightText(wordLabel, right, c.opticalBaseline(foot.Y+19, 11, 400), 11, 400, c.p.Sub)
		c.notesFormatPopup(tb)
	}
}
func (c *canvas) noteImageStrip(r model.Rect) {
	w := &c.s.NoteSpace
	r.W = min(r.W, 300)
	i := max(0, min(w.ImageIndex, len(w.ImagePreviews)-1))
	c.rr(r.X, r.Y, r.W, r.H, 12, c.p.Soft)
	thumb := model.Rect{X: r.X + 6, Y: r.Y + 6, W: min(112, r.W*.34), H: r.H - 12}
	if im := w.ImagePreviews[i]; im != nil {
		c.drawThumbnail(im, thumb)
	}
	c.hit(model.Rect{X: r.X, Y: r.Y, W: max(1, r.W-98), H: r.H}, "notes:image-open", "Open image")
	textX := thumb.Right() + 10
	label := "Image"
	reserve := 40.
	if len(w.ImagePreviews) > 1 {
		label = fmt.Sprintf("%d / %d", i+1, len(w.ImagePreviews))
		reserve = 102
	}
	c.opticalText(c.ellipsis(label, max(1, r.Right()-textX-reserve), 12, 550), textX, r.Y+r.H/2, 12, 550, c.p.Ink)
	if len(w.ImagePreviews) > 1 && r.W > 210 {
		c.button(model.Rect{X: r.Right() - 96, Y: r.Y + (r.H-30)/2, W: 30, H: 30}, "notes:image-prev", "", "chevron-left", "")
		c.button(model.Rect{X: r.Right() - 64, Y: r.Y + (r.H-30)/2, W: 30, H: 30}, "notes:image-next", "", "chevron-right", "")
	}
	if w.CanWrite() {
		c.button(model.Rect{X: r.Right() - 32, Y: r.Y + (r.H-30)/2, W: 28, H: 30}, "notes:image-remove", "", "x", "")
	}
}
func (c *canvas) notesLibraryWaiting(r model.Rect) {
	w := &c.s.NoteSpace
	c.rr(r.X, r.Y, r.W, r.H, 22, c.p.Paper)
	width := min(440., r.W-32)
	x, y := r.X+(r.W-width)/2, r.Y+(r.H-90)/2
	// A compact note-shaped motif beside the actual operation, not a
	// generic centered vertical Loading label or a fake empty library.
	c.rr(x+8, y+2, 65, 75, 14, c.p.Active)
	c.rr(x, y+10, 65, 75, 14, c.p.Soft)
	for i, k := range []float64{34, 28, 21} {
		c.rr(x+14, y+30+float64(i)*10, k, 4, 2, c.p.Sub)
	}
	tx, tw := x+88, width-88
	title, stage := "Opening Notes", w.LoadProgress.Stage
	if stage == "" {
		stage = "Checking local library"
	}
	if !w.Loading {
		title = "Notes could not open"
		stage = w.Error
		if stage == "" {
			stage = "Local library unavailable"
		}
	}
	c.opticalText(c.ellipsis(title, tw, 20, 620), tx, y+24, 20, 620, c.p.Ink)
	c.opticalText(c.ellipsis(stage, tw, 13, 400), tx, y+48, 13, 400, c.p.Sub)
	if w.Loading {
		p := w.LoadProgress
		if p.Total > 0 && p.Stage == "Reading local library" {
			bar := model.Rect{X: tx, Y: y + 61, W: tw, H: 7}
			c.rr(bar.X, bar.Y, bar.W, bar.H, 3.5, c.p.Soft)
			ratio := max(0., min(1., float64(p.Read)/float64(p.Total)))
			if ratio > 0 {
				fill := c.p.Primary
				if !c.s.Dark {
					fill = c.p.Pop
				}
				c.rr(bar.X, bar.Y, bar.W*ratio, bar.H, 3.5, fill)
			}
			c.opticalText(zipSize(uint64(max(0, p.Read)))+" of "+zipSize(uint64(p.Total)), tx, y+83, 11, 400, c.p.Sub)
		} else if p.Read > 0 {
			c.opticalText(zipSize(uint64(p.Read))+" read", tx, y+72, 11, 400, c.p.Sub)
		}
		return
	}
	c.bloomAction(model.Rect{X: tx, Y: y + 64, W: min(122, tw), H: 36}, "notes:retry-load", "Try again", "refresh-cw", c.p.Active, utilityOn(noteOn(c.s.Dark), c.s, c.p.Active))
}
func (c *canvas) notesSide(r model.Rect) {
	w := &c.s.NoteSpace
	x, y := r.X+8, r.Y+10
	width := r.W - 20
	sx0 := x
	if c.s.Panel == "Notes sidebar" && NoteWorkspaceLayout(c.windowRect().W, c.windowRect().H).Sidebar.W == 0 {
		c.button(model.Rect{X: x, Y: y, W: 36, H: 43}, "notes:sidebar", "", "menu", noteChip(c.s.Dark))
		sx0 += 42
	}
	sr := model.Rect{X: sx0, Y: y, W: width - 52 - (sx0 - x), H: 43}
	c.rr(sr.X, sr.Y, sr.W, sr.H, 23, c.p.Paper)
	c.icon("search", sr.X+12, sr.Y+13, 17, c.p.Sub)
	query := w.Query
	ink := c.p.Ink
	if query == "" {
		query = "Find a note"
		ink = c.p.Sub
	}
	if c.s.Focus == "notes-search" {
		c.editText(w.Query, sr.X+37, c.opticalBaseline(sr.Y+21.5, 13, 400), sr.W-79, 13, c.p.Ink, c.p.Active, true)
	} else {
		c.opticalText(c.ellipsis(query, sr.W-80, 13, 400), sr.X+37, sr.Y+21.5, 13, 400, ink)
	}
	c.hit(sr, "focus:notes-search", "Find a note")
	if w.Query != "" {
		c.button(model.Rect{X: sr.Right() - 39, Y: sr.Y + 5, W: 32, H: 33}, "notes:clear-search", "", "x", "")
	} else if sr.W > 150 {
		c.rr(sr.Right()-45, sr.Y+12, 36, 19, 5, noteChip(c.s.Dark))
		c.opticalCentered("Ctrl K", sr.Right()-27, sr.Y+21.5, 11, 400, c.p.Sub)
	}
	finishNew := c.beginPress(model.Rect{X: sr.Right() + 6, Y: y, W: 46, H: 43}, "notes:new")
	c.rr(sr.Right()+6, y, 46, 43, 15, c.p.Active)
	c.icon("plus", sr.Right()+18.5, y+11, 21, utilityOn(noteOn(c.s.Dark), c.s, c.p.Active))
	finishNew()
	c.hit(model.Rect{X: sr.Right() + 6, Y: y, W: 46, H: 43}, "notes:new", "New note")
	y += 55
	filters := []string{"All notes", "Pinned", "Trash"}
	fw := (width - 8) / 3
	for i, v := range filters {
		q := model.Rect{X: x + float64(i)*(fw+4), Y: y, W: fw, H: 35}
		finish := c.beginPress(q, "notes:filter:"+v)
		fill, ink := c.p.Soft, c.p.Sub
		if w.Filter == v {
			fill = noteChip(c.s.Dark)
			ink = c.p.Ink
		}
		if w.Filter == v {
			c.rr(q.X, q.Y, q.W, q.H, 19, fill)
		} else {
			tl, tr, br, bl := 8., 8., 8., 8.
			if i == 0 {
				tl, bl = 19, 19
			}
			if i == 2 {
				tr, br = 19, 19
			}
			c.roundCorners(q, tl, tr, br, bl, fill)
		}
		c.opticalCentered(v, q.X+q.W/2, q.Y+q.H/2, 13, 400, ink)
		finish()
		c.hit(q, "notes:filter:"+v, v)
	}
	y += 47
	rows := w.Rows()
	foot := r.Bottom() - 52
	group := ""
	groupFor := func(n model.LibraryNote) string {
		if w.Filter == "Trash" {
			return "Recently deleted"
		}
		if n.Pinned {
			return "Pinned"
		}
		return "Notes"
	}
	contentHeight := 0
	prevGroup := ""
	for i, n := range rows {
		g := groupFor(n)
		if g != prevGroup && w.Filter == "All notes" {
			contentHeight += 31
		}
		prevGroup = g
		contentHeight += 60
		if i+1 < len(rows) && groupFor(rows[i+1]) == g {
			contentHeight += 3
		}
	}
	view := model.Rect{X: x, Y: y, W: width, H: max(0, foot-y)}
	limit := max(0, contentHeight-int(view.H))
	scroll := max(0, min(w.Scroll, limit))
	c.scrolls = append(c.scrolls, ScrollRegion{view, "@notes", limit})
	if len(rows) == 0 {
		label := "No matching notes"
		if w.Query == "" {
			label = "Nothing here yet"
		}
		c.center(label, x+width/2, y+38, 13, 400, c.p.Sub)
	}
	c.clipViewport(view, func() {
		y -= float64(scroll)
		for i := 0; i < len(rows); i++ {
			n := rows[i]
			g := groupFor(n)
			if g != group && w.Filter == "All notes" {
				if y+31 > view.Y && y < view.Bottom() {
					c.txt(g, x+10, y+19, 12, 620, c.p.Sub)
				}
				y += 31
				group = g
			}
			if y >= foot {
				break
			}
			last := i == len(rows)-1 || groupFor(rows[i+1]) != g
			if y+60 <= view.Y {
				y += 60
				if !last {
					y += 3
				}
				continue
			}
			q := model.Rect{X: x, Y: y, W: width, H: 60}
			finish := c.beginPress(q, "notes:select:"+n.ID)
			first := i == 0 || groupFor(rows[i-1]) != g
			color, ink, muted := c.p.Soft, c.p.Ink, c.p.Sub
			if n.ID == w.Current {
				color, ink, muted = c.p.Active, utilityOn(noteOn(c.s.Dark), c.s, c.p.Active), blendColor(utilityOn(noteOn(c.s.Dark), c.s, c.p.Active), c.p.Active, .27)
				c.rr(q.X, q.Y, q.W, q.H, 17, color)
			} else {
				tl, tr, br, bl := 8., 8., 8., 8.
				if first {
					tl, tr = 18, 18
				}
				if last {
					bl, br = 18, 18
				}
				if c.s.Hover == "notes:select:"+n.ID {
					color = noteChip(c.s.Dark)
				}
				c.roundCorners(q, tl, tr, br, bl, color)
			}
			c.opticalText(c.ellipsis(n.Name(), q.W-26, 14, 620), q.X+13, q.Y+19, 14, 620, ink)
			snippet := n.Preview()
			if snippet == "" {
				snippet = "Empty note"
			}
			if n.ID == w.Current && w.Dirty {
				snippet = model.NotePreview(w.DraftBody)
			}
			c.opticalText(c.ellipsis(snippet, q.W-26, 12, 400), q.X+13, q.Y+42, 12, 400, muted)
			finish()
			c.hit(q, "notes:select:"+n.ID, n.Name())
			y += 60
			if !last {
				y += 3
			}
		}
	})
	c.opticalText(fmt.Sprintf("%d notes", len(rows)), x+8, r.Bottom()-24, 12, 400, c.p.Sub)
	c.button(model.Rect{X: x + width/2 - 15, Y: r.Bottom() - 40, W: 30, H: 32}, "notes:theme", "", map[bool]string{true: "sun", false: "moon"}[c.s.Dark], "")
	order := w.Order
	if order == "Modified" {
		order = "Recent"
	}
	sw := c.measure(order, 12, 400) + 29
	sx := x + width - sw - 8
	finishSort := c.beginPress(model.Rect{X: sx - 4, Y: r.Bottom() - 31, W: sw + 8, H: 30}, "notes:sort-next")
	c.opticalText(order, sx, r.Bottom()-24, 12, 400, c.p.Sub)
	c.icon("arrow-down-narrow-wide", sx+c.measure(order, 12, 400)+6, r.Bottom()-31, 14, c.p.Sub)
	finishSort()
	c.hit(model.Rect{X: sx - 4, Y: r.Bottom() - 31, W: sw + 8, H: 30}, "notes:sort-next", "Sort notes")
}
func (c *canvas) notesToolbar(r model.Rect) {
	w := &c.s.NoteSpace
	x, y := r.X+13, r.Y+10.5
	if NoteWorkspaceLayout(c.windowRect().W, c.windowRect().H).Sidebar.W == 0 {
		c.button(model.Rect{X: x, Y: y, W: 32, H: 33}, "notes:sidebar", "", "menu", "")
		x += 38
	}
	label := w.Style
	if label == "" {
		label = "Text"
	}
	qtype := model.Rect{X: x, Y: y, W: 78, H: 33}
	finishType := c.beginPress(qtype, "notes:format-menu")
	if c.s.Hover == "notes:format-menu" {
		c.rr(qtype.X, qtype.Y, qtype.W, qtype.H, 9, noteChip(c.s.Dark))
	}
	text := c.ellipsis(label, 49, 13, 620)
	c.opticalText(text, x+9, y+16.5, 13, 620, c.p.Sub)
	c.icon("chevron-down", x+14+c.measure(text, 13, 620), y+9.5, 14, c.p.Sub)
	finishType()
	c.hit(qtype, "notes:format-menu", "Text style")
	x += 88
	c.line(x, r.Y+16, x, r.Bottom()-24, noteLine(c.s.Dark))
	x += 10
	n, ok := w.CurrentNote()
	trash := ok && !n.Trashed.IsZero()
	for _, v := range []struct {
		id, icon string
		active   bool
	}{{"bold", "bold", w.Bold}, {"italic", "italic", w.Italic}, {"underline", "underline", w.Underline}, {"bullet", "list", w.Numbering == 1}, {"numbered", "list-ordered", w.Numbering == 2}, {"checklist", "list-checks", false}} {
		q := model.Rect{X: x, Y: y, W: 34, H: 33}
		finish := c.beginPress(q, "notes:"+v.id)
		if v.active {
			c.rr(q.X, q.Y, q.W, q.H, 16, noteChip(c.s.Dark))
		} else if c.s.Hover == "notes:"+v.id {
			c.rr(q.X, q.Y, q.W, q.H, 9, noteChip(c.s.Dark))
		}
		ink := c.p.Sub
		if v.active {
			ink = c.p.Ink
		}
		c.icon(v.icon, q.X+8, q.Y+7.5, 18, ink)
		finish()
		if !trash {
			c.hit(q, "notes:"+v.id, v.id)
		}
		x += 36
	}
	if trash {
		c.button(model.Rect{X: r.Right() - 94, Y: y, W: 42, H: 33}, "notes:restore", "", "archive-restore", "")
		c.button(model.Rect{X: r.Right() - 48, Y: y, W: 34, H: 33}, "notes:delete", "", "trash-2", "")
	} else {
		fill := ""
		if ok && n.Pinned {
			fill = noteChip(c.s.Dark)
		}
		c.button(model.Rect{X: r.Right() - 86, Y: y, W: 34, H: 33}, "notes:pin", "", "pin", fill)
		c.button(model.Rect{X: r.Right() - 48, Y: y, W: 34, H: 33}, "notes:trash", "", "trash-2", "")
	}
}

// Draw dropdown after the fallback editor/title/body and attachment. Native
// child editors are hidden while this popup is active, so they cannot bleed
// through the opaque topmost menu. Shield its full surface from stale hits.
func (c *canvas) notesFormatPopup(r model.Rect) {
	if c.s.Panel != "Notes format" {
		return
	}
	if n, ok := c.s.NoteSpace.CurrentNote(); !ok || !n.Trashed.IsZero() {
		return
	}
	x := r.X + 13
	if NoteWorkspaceLayout(c.windowRect().W, c.windowRect().H).Sidebar.W == 0 {
		x += 38
	}
	menu := model.Rect{X: x, Y: r.Y + 49, W: 142, H: 144}
	c.rr(menu.X, menu.Y, menu.W, menu.H, 14, c.p.Chrome)
	c.hit(menu, "noop", "Text style menu")
	for i, name := range []string{"Text", "Heading", "Subheading", "Quote"} {
		fill := ""
		if c.s.NoteSpace.Style == name {
			fill = noteChip(c.s.Dark)
		}
		c.rowButton(model.Rect{X: menu.X + 5, Y: menu.Y + 5 + float64(i)*33, W: menu.W - 10, H: 32}, "notes:style:"+name, name, "", fill)
	}
}

func NotesFixture(now time.Time) model.NoteWorkspace {
	w := model.NewNoteWorkspace()
	w.Ready = true
	w.Loading = false
	selected := ""
	for _, v := range []struct {
		title, body, when string
		pin               bool
	}{
		{"Things to refine", "Make the small things feel as intentional as the big ones. WinGo should feel calm, even when there is a lot happening on screen.", "2026-12-31T21:42:00", true},
		{"A quieter desktop", "Less chrome, more room to think.\n\nKeep the typography clear and let the active state carry the accent.", "2026-12-31T18:15:00", true},
		{"New year, new experiments", "Build things that would make me happy to use every day.", "2026-12-31T16:08:00", false},
		{"Reading list", "Designing for the everyday.\n\nRead a little, write a little, build something useful.", "2026-12-31T10:20:00", false},
		{"Weekend errands", "Pick up a notebook Back up project files", "2026-12-30T19:11:00", false},
		{"Ideas for the workspace", "Make window groups easier to revisit. Try combining context and action in the same control.", "2026-12-29T13:45:00", false},
	} {
		t, _ := time.ParseInLocation("2006-01-02T15:04:05", v.when, now.Location())
		id, _ := w.Library.NewNote(t)
		_ = w.Library.Edit(id, v.title, v.body, "", t)
		w.Library.Pin(id, v.pin)
		if v.title == "A quieter desktop" {
			selected = id
		}
	}
	w.Select(selected)
	return w
}

// Protect the title's actual native font metrics at unusual DPIs/fonts.
// Move the body instead of clipping descenders or reducing typography.
func AdjustNoteTitleHeight(title, body model.Rect, required float64) (model.Rect, model.Rect) {
	if required <= title.H || body.H <= 1 {
		return title, body
	}
	extra := min(required-title.H, body.H-1)
	title.H += extra
	body.Y += extra
	body.H -= extra
	return title, body
}
