package ui

import (
	"errors"
	"github.com/ryandaaa/wingo/internal/model"
	"path/filepath"
	"strings"
)

type filesEmptySpec struct {
	Title, Caption, Icon, FolderMark, Action, Button string
	ExactCenter                                      bool
}

// A full-paged workspace gets a balanced focal point. The compact inline
// version in Miller columns stays left-aligned, as in the approved mockup.
func (c *canvas) emptyFilesCenter(r model.Rect, e filesEmptySpec) {
	if r.W < 130 || r.H < 55 {
		return
	}
	if r.H < 145 {
		// Small tile: an asymmetric horizontal group centered in the actual
		// remaining pane, with the action beside the illustration.
		hasAction := e.Action != "" && r.H >= 70
		textW := max(c.measure(e.Title, 13, 620), 0)
		if hasAction {
			textW = max(textW, c.measure(e.Button, 13, 620)+34)
		}
		width := min(r.W-16, max(100., textW+45))
		x := r.X + (r.W-width)/2
		height := 30.
		if hasAction {
			height = 62
		}
		y := r.Y + (r.H-height)/2
		if e.Icon == "folder-open" {
			c.folder(x, y+(height-34)/2, 34, "")
		} else {
			c.icon(e.Icon, x+4, y+(height-26)/2, 26, c.p.Sub)
		}
		c.opticalText(c.ellipsis(e.Title, width-45, 13, 620), x+45, y+13, 13, 620, c.p.Ink)
		if hasAction {
			w := min(width-45, max(100., c.measure(e.Button, 13, 620)+34))
			c.button(model.Rect{X: x + 45, Y: y + 28, W: w, H: 31}, e.Action, e.Button, "", c.p.Active)
		}
		return
	}
	size := 66.
	caption := e.Caption
	if r.H < 245 {
		size = 46
	}
	if r.H < 205 {
		caption = ""
		size = 35
	}
	height := size + 49.
	if caption != "" {
		height += 25
	}
	if e.Action != "" {
		height += 54
	}
	cx := r.X + r.W/2
	centerY := r.Y + r.H*.44
	if e.ExactCenter {
		centerY = r.Y + r.H*.5
	}
	top := max(r.Y+8, min(r.Bottom()-height-8, centerY-height/2))
	// A contextual direct glyph, not a tiny glyph inside a yellow folder.
	// Tacto's contrast comes from a calm surface and accent used sparingly.
	icon := e.Icon
	if e.FolderMark != "" {
		icon = e.FolderMark
	}
	col := c.p.Primary
	if c.s.Dark {
		col = c.p.Pop
	}
	if icon != "folder-open" {
		c.icon(icon, cx-size/2, top, size, c.p.Sub)
	}
	if icon == "folder-open" {
		c.folder(cx-size/2, top, size, "")
	} else if icon == "image" {
		// The existing Lucide picture has a sun; tint its center only.
		c.dc.SetHexColor(col)
		c.dc.DrawCircle(cx-size*.125, top+size*.375, size*.047)
		c.dc.Fill()
	}
	y := top + size + 37
	titleSize := 23.
	if r.W < 235 {
		titleSize = 17
	}
	c.center(c.ellipsis(e.Title, r.W-20, titleSize, 750), cx, y, titleSize, 750, c.p.Ink)
	if caption != "" {
		y += 26
		c.center(c.ellipsis(caption, r.W-22, 13, 400), cx, y, 13, 400, c.p.Sub)
	}
	if e.Action != "" && y+62 <= r.Bottom() {
		icon := ""
		if e.Action == "newfolder" {
			icon = "plus"
		}
		width := max(120., c.measure(e.Button, 14, 620)+36)
		if icon != "" {
			width += 20
		}
		w := min(r.W-16, width)
		c.button(model.Rect{X: cx - w/2, Y: y + 17, W: w, H: 44}, e.Action, e.Button, icon, c.p.Active)
	}
}

func (c *canvas) emptyFilesListing(r model.Rect, err error) {
	ex := &c.s.Explorer
	t := ex.Tab()
	e := filesEmptySpec{Title: "This folder is empty", Icon: "folder-open"}
	switch {
	case errors.Is(err, model.ErrLoading):
		c.folderWait(r, t.Current.Path)
		return
	case err != nil:
		e.Title = "Unable to read this folder"
		e.Icon = "lock"
		if strings.Contains(strings.ToLower(err.Error()), "permission") {
			e.Title = "Permission denied"
		}
		e.Action = "refresh"
		e.Button = "Try again"
	case t.Query != "":
		c.emptySearchResult(r, t.Query)
		return
	case t.Special == "Gallery":
		e.Title = "No photos in this folder"
		e.Icon = "image"
		if ex.CanEdit() {
			e.Caption = "Drop photos here."
		}
	case strings.EqualFold(filepath.Base(t.Current.Path), "Recycle Bin"):
		e.Title = "Recycle Bin is empty"
		e.Icon = "trash-2"
	default:
		name := ex.DisplayName()
		if !model.SameFolderPin(t.Current.Path, ex.Root) && name != "" && name != "." {
			e.Title = name + " is empty"
		}
		switch strings.ToLower(name) {
		case "pictures", "photos":
			e.FolderMark = "image"
			e.Title = "No pictures yet"
		case "downloads":
			e.FolderMark = "download"
		case "music":
			e.FolderMark = "music"
		case "videos":
			e.FolderMark = "play"
		case "documents":
			e.FolderMark = "book-open"
		case "archive":
			e.FolderMark = "file-archive"
		}
		if ex.CanEdit() && !c.s.FileJob.Active {
			e.Caption = "Drop files here."
			if e.FolderMark == "image" {
				e.Caption = "Drop images to add them."
			}
			e.Action = "newfolder"
			e.Button = "New folder"
		}
	}
	c.emptyFilesCenter(r, e)
}

// Column state uses the same visual language as the main workspace, but
// smaller and constrained to its own column. Never create in an ancestor.
func (c *canvas) columnEmpty(r model.Rect, err error, path string, current bool) {
	name := filepath.Base(path)
	e := filesEmptySpec{Title: "Nothing inside", Caption: name, Icon: "folder-open", ExactCenter: true}
	switch {
	case errors.Is(err, model.ErrLoading):
		c.folderWait(r, path)
		return
	case err != nil:
		e.Title = "Cannot read " + name
		e.Caption = "Check access, then try again."
		e.Icon = "lock"
		e.Action = "refresh"
		e.Button = "Retry"
	case strings.EqualFold(name, "Recycle Bin"):
		e.Title = "Nothing to restore"
		e.Icon = "trash-2"
	default:
		if current && c.s.Explorer.CanEdit() && !c.s.FileJob.Active {
			e.Caption = "Drop files here."
			e.Action = "newfolder"
			e.Button = "New folder"
		}
	}
	c.emptyFilesCenter(r, e)
}

// A search result is a measured outcome, not an illustration + headline
// + caption + button stack. The actual zero count and query share one
// intentionally asymmetric, editorial composition.
func (c *canvas) emptySearchResult(r model.Rect, query string) {
	if r.W < 140 || r.H < 90 {
		c.emptyFilesCenter(r, filesEmptySpec{Title: "No matching files", Icon: "search", Action: "clear:file", Button: "Clear search"})
		return
	}
	w := min(390., r.W-32)
	x := r.X + (r.W-w)/2
	cy := r.Y + r.H/2
	narrow := w < 320
	counterW := 104.
	if narrow {
		counterW = 60
	}
	// Numeric outcome anchors the left of the composition, no ornamental icon.
	accent := c.p.Primary
	if c.s.Dark {
		accent = c.p.Pop
	}
	size := 86.
	if narrow {
		size = 56
	}
	c.center("0", x+counterW/2, cy-12, size, 750, accent)
	c.center("matches", x+counterW/2, cy+44, 12, 620, c.p.Sub)
	gutter := 24.
	if narrow {
		gutter = 12
	}
	textX := x + counterW + gutter
	textW := w - counterW - gutter
	c.line(x+counterW+gutter/2, cy-53, x+counterW+gutter/2, cy+57, c.p.Soft)
	c.txt("No results for", textX, cy-29, 13, 620, c.p.Sub)
	titleSize := 25.
	if narrow {
		titleSize = 18
	}
	c.txt(c.ellipsis("“"+query+"”", textW, titleSize, 750), textX, cy+3, titleSize, 750, c.p.Ink)
	bw := max(142., c.measure("Clear search", 14, 620)+50)
	if narrow {
		bw = min(bw, textW)
	}
	if !narrow {
		c.button(model.Rect{X: textX, Y: cy + 19, W: bw, H: 38}, "clear:file", "Clear search", "x", c.p.Active)
	} else {
		c.button(model.Rect{X: textX, Y: cy + 19, W: bw, H: 32}, "clear:file", "Clear search", "", c.p.Active)
	}
}

// A real stage, plus determinate metadata work only when ReadDir returned a
// count. No fabricated percentages while opening a directory.
func (c *canvas) folderWait(r model.Rect, path string) {
	if r.W < 90 || r.H < 70 {
		return
	}
	v := c.s.Explorer.ListingProgress(path)
	cx := r.X + r.W/2
	y := max(r.Y+10, r.Y+r.H*.43-50)
	name := filepath.Base(path)
	c.icon("folder-open", cx-20, y, 40, c.p.Sub)
	c.center(c.ellipsis("Reading "+name, r.W-16, 16, 620), cx, y+60, 16, 620, c.p.Ink)
	c.center(c.ellipsis(v.Label(), r.W-16, 12, 400), cx, y+81, 12, 400, c.p.Sub)
	if v.Stage == "metadata" && v.Total > 0 {
		w := min(220., r.W-26)
		c.rr(cx-w/2, y+98, w, 7, 3.5, c.p.Soft)
		if v.Read > 0 {
			c.rr(cx-w/2, y+98, w*float64(min(v.Read, v.Total))/float64(v.Total), 7, 3.5, c.p.Primary)
		}
	}
}
