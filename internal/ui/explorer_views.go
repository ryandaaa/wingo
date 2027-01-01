package ui

import (
	"github.com/ryandaaa/wingo/internal/model"
	xdraw "golang.org/x/image/draw"
	"image"
	"image/draw"
	"path/filepath"
	"strings"
)

func (c *canvas) folder(x, y, size float64, mark string) {
	c.bloomArt("folder-base", model.Rect{X: x, Y: y, W: size, H: size})
	if mark != "" {
		c.icon(mark, x+size*.32, y+size*.407, size*.36, "#9b6417")
	}
}
func (c *canvas) entryIcon(v model.Entry, x, y, size float64) {
	if v.Dir {
		c.folder(x, y, size, "")
		return
	}
	if size >= 44 {
		if thumb, ok := c.s.Explorer.Thumbnails.GetOrRequest(c.s.Explorer.Root, v, c.s.Explorer.Async, c.s.NativeMode); ok && thumb.Image != nil {
			c.drawThumbnail(thumb.Image, model.Rect{X: x, Y: y, W: size, H: size})
			return
		}
	}
	c.fileKindIcon(v.Name, x, y, size)
}

func (c *canvas) fileKindIcon(name string, x, y, size float64) {
	if c.s.Window == "Files" {
		switch strings.ToLower(filepath.Ext(name)) {
		case ".md", ".txt", ".docx", ".doc", ".pdf", ".pptx", ".ppt", ".rtf", ".odt":
			c.icon("file-text", x, y, size, c.p.Sub)
			return
		}
	}
	if c.s.NativeMode && c.s.Explorer.Async && !model.PreferSemanticFileIcon(name) {
		if icon := c.s.Explorer.TypeIcons.GetOrRequest(name, true); icon != nil {
			e := min(size, 32.)
			c.drawThumbnail(icon, model.Rect{X: x + (size-e)/2, Y: y + (size-e)/2, W: e, H: e})
			return
		}
	}
	c.icon(model.FileKindIcon(name), x, y, size, c.p.Sub)
}
func (c *canvas) drawThumbnail(im image.Image, r model.Rect) {
	b := im.Bounds()
	if b.Empty() || r.W <= 0 || r.H <= 0 {
		return
	}
	z := min(r.W/float64(b.Dx()), r.H/float64(b.Dy()))
	w, h := float64(b.Dx())*z, float64(b.Dy())*z
	dst := image.Rect(int((r.X+(r.W-w)/2)*c.scale), int((r.Y+(r.H-h)/2)*c.scale), int((r.X+(r.W+w)/2)*c.scale), int((r.Y+(r.H+h)/2)*c.scale))
	xdraw.BiLinear.Scale(c.im, dst, im, b, draw.Over, nil)
}
func (c *canvas) columns(r model.Rect) {
	ex := &c.s.Explorer
	t := ex.Tab()
	trail := t.Trail
	if len(trail) == 0 {
		trail = []model.Location{{Path: t.Current.Path}}
	}
	// Split the available workspace evenly. Keep the deepest three
	// columns, or fewer when the physical viewport cannot fit readable rows.
	if r.W <= 0 || r.H <= 0 {
		return
	}
	count := min(len(trail), min(3, max(1, int(r.W/213.))))
	trail = trail[len(trail)-count:]
	const gap = 10.
	cw := (r.W - gap*float64(count-1)) / float64(count)
	for j, loc := range trail {
		x := r.X + float64(j)*(cw+gap)
		width := cw
		if j == count-1 {
			width = r.Right() - x
		}
		col := model.Rect{X: x, Y: r.Y, W: width, H: r.H}
		if j > 0 {
			c.line(x-gap/2, r.Y, x-gap/2, r.Bottom(), c.p.Soft)
		}
		entries, err := ex.Read(loc.Path, "")
		if len(entries) == 0 || err != nil {
			c.columnEmpty(col, err, loc.Path, loc.Path == t.Current.Path)
			continue
		}
		scroll := loc.Scroll
		if loc.Path == t.Current.Path {
			scroll = t.Current.Scroll
		}
		maxScroll := max(0, len(entries)-max(1, int(col.H/36)))
		scroll = min(scroll, maxScroll)
		if loc.Path == t.Current.Path && c.s.InlineRenameValid() {
			scroll = renameReveal(entries, c.s.RenameTarget, scroll, max(1, int(col.H/36)), maxScroll)
		}
		c.scrolls = append(c.scrolls, ScrollRegion{col, loc.Path, maxScroll})
		for i := min(scroll, len(entries)); i < len(entries); i++ {
			v := entries[i]
			yy := col.Y + float64(i-scroll)*36
			if yy+34 > col.Bottom() {
				break
			}
			act := "select:" + v.Path
			if v.Dir {
				act = "go:" + v.Path
			}
			selected := v.Path == loc.Selected || t.IsSelected(v.Path)
			press := c.pressLevel(act)
			hover := c.s.Hover == act
			// Direct hover and a tiny press inset leave the row geometry and
			// hit target unchanged; selected folders retain their active fill.
			if selected || hover || press > 0 {
				fill := blendColor(c.p.Paper, c.p.Ink, .075)
				if selected {
					fill = c.p.Active
				}
				inset := 1.6 * press
				c.rr(col.X+inset, yy+inset/2, col.W-2*inset, 34-inset, 10, fill)
			}
			if v.Dir && v.Path == c.s.FilesDropTarget {
				c.stroke(col.X+1, yy+1, col.W-2, 32, 10, map[bool]string{true: c.p.Pop, false: c.p.Primary}[c.s.Dark])
			}
			c.entryIcon(v, col.X+8+.5*press, yy+8+.5*press, 20-press)
			c.fileName(v, col.X+34, yy+22, col.W-60, 13)
			if v.Dir {
				c.icon("chevron-right", col.Right()-25, yy+9, 16, c.p.Sub)
			}
			if c.s.InlineRenameValid() && v.Path == c.s.RenameTarget {
				act = "noop"
			}
			c.hit(model.Rect{X: col.X, Y: yy, W: col.W, H: 34}, act, v.Name)
		}
	}
}

func (c *canvas) listing(r model.Rect) {
	ex := &c.s.Explorer
	t := ex.Tab()
	entries, err := ex.Read(t.Current.Path, t.Query)
	if len(entries) == 0 || err != nil {
		c.emptyFilesListing(r, err)
		return
	}
	if t.View == model.Grid || t.Special == "Gallery" {
		cw := max(91., r.W/6)
		rowH, preview := 89., 48.
		if t.Special == "Gallery" {
			cw = max(138., r.W/4)
			rowH = 132
			preview = 94
		}
		cols := max(1, int(r.W/cw))
		rows := max(1, int(r.H/rowH))
		offset, limit := model.GridOffset(len(entries), cols, rows, t.Current.Scroll)
		if c.s.InlineRenameValid() {
			for i, v := range entries {
				if v.Path == c.s.RenameTarget {
					offset = model.GridReveal(len(entries), cols, rows, offset, i)
					break
				}
			}
		}
		c.scrolls = append(c.scrolls, ScrollRegion{r, t.Current.Path, limit})
		for i := min(offset, len(entries)); i < len(entries); i++ {
			v := entries[i]
			idx := i - offset
			x, y := r.X+float64(idx%cols)*cw, r.Y+float64(idx/cols)*rowH
			if y+rowH-3 > r.Bottom() {
				break
			}
			if t.IsSelected(v.Path) {
				c.rr(x, y, cw-4, rowH-3, 12, c.p.Active)
			}
			if v.Dir && v.Path == c.s.FilesDropTarget {
				c.stroke(x+1, y+1, cw-6, rowH-5, 12, map[bool]string{true: c.p.Pop, false: c.p.Primary}[c.s.Dark])
			}
			c.entryIcon(v, x+(cw-preview)/2, y+4, preview)
			if c.s.InlineRenameValid() && v.Path == c.s.RenameTarget {
				c.fileName(v, x+5, y+rowH-19, cw-10, 12)
			} else {
				c.center(c.ellipsis(v.Name, cw-8, 12, 400), x+cw/2, y+rowH-22, 12, 400, c.p.Ink)
			}
			act := "select:" + v.Path
			if v.Dir {
				act = "go:" + v.Path
			}
			if c.s.InlineRenameValid() && v.Path == c.s.RenameTarget {
				act = "noop"
			}
			c.hit(model.Rect{X: x, Y: y, W: cw, H: rowH - 3}, act, v.Name)
		}
		return
	}
	detail := t.View == model.Details
	compactTable := detail && r.W < 450
	showDate := detail && (!compactTable || r.W >= 234)
	dateStart := .46
	if compactTable {
		dateStart = .64
		if r.W < 260 {
			dateStart = .58
		}
	}
	y := r.Y
	if detail {
		type column struct {
			label string
			px, w float64
		}
		headers := []column{{"Name", 0, .46}, {"Date modified", .46, .25}, {"Type", .71, .19}, {"Size", .9, .1}}
		if compactTable {
			headers = []column{{"Name", 0, 1}}
			if showDate {
				headers = []column{{"Name", 0, dateStart}, {"Date modified", dateStart, 1 - dateStart}}
			}
		}
		for _, v := range headers {
			label := v.label
			if compactTable && label == "Date modified" {
				label = "Modified"
			}
			if ex.ActiveSort() == v.label {
				if ex.SortDescending() {
					label += " ↓"
				} else {
					label += " ↑"
				}
			}
			c.txt(c.ellipsis(label, r.W*v.w-10, 12, 400), r.X+r.W*v.px+6, y+15, 12, 400, c.p.Sub)
			c.hit(model.Rect{X: r.X + r.W*v.px, Y: y, W: r.W * v.w, H: 26}, "sort:"+v.label, v.label)
		}
		y += 30
	}
	visible := max(1, int((r.Bottom()-y)/38))
	limit := max(0, len(entries)-visible)
	offset := min(t.Current.Scroll, limit)
	if c.s.InlineRenameValid() {
		offset = renameReveal(entries, c.s.RenameTarget, offset, visible, limit)
	}
	c.scrolls = append(c.scrolls, ScrollRegion{r, t.Current.Path, limit})
	for i := min(offset, len(entries)); i < len(entries); i++ {
		v := entries[i]
		yy := y + float64(i-offset)*38
		if yy+36 > r.Bottom() {
			break
		}
		if t.IsSelected(v.Path) {
			c.rr(r.X, yy, r.W, 36, 10, c.p.Active)
		}
		if v.Dir && v.Path == c.s.FilesDropTarget {
			c.stroke(r.X+1, yy+1, r.W-2, 34, 10, map[bool]string{true: c.p.Pop, false: c.p.Primary}[c.s.Dark])
		}
		c.entryIcon(v, r.X+8, yy+8, 22)
		mw := r.W - 50
		if detail {
			mw = r.W*.42 - 30
			if compactTable {
				mw = r.W - 50
				if showDate {
					mw = r.W*dateStart - 48
				}
			}
		}
		c.fileName(v, r.X+39, yy+23, mw, 13)
		if detail {
			if showDate {
				date := "—"
				if v.InfoKnown {
					date = v.Modified.Format("02/01/2006")
				}
				dateWidth := r.W*.24 - 8
				if compactTable {
					dateWidth = r.W*(1-dateStart) - 12
				}
				c.txt(c.ellipsis(date, dateWidth, 12, 400), r.X+r.W*dateStart+6, yy+23, 12, 400, c.p.Sub)
			}
			if !compactTable {
				c.txt(c.ellipsis(v.Kind(), r.W*.18-7, 12, 400), r.X+r.W*.71+6, yy+23, 12, 400, c.p.Sub)
				if !v.Dir && v.InfoKnown {
					c.txt(c.ellipsis(bytesLabel(uint64(max(0, v.Size))), r.W*.1-3, 12, 400), r.X+r.W*.9, yy+23, 12, 400, c.p.Sub)
				}
			}
		}
		act := "select:" + v.Path
		if v.Dir {
			act = "go:" + v.Path
		}
		if c.s.InlineRenameValid() && v.Path == c.s.RenameTarget {
			act = "noop"
		}
		c.hit(model.Rect{X: r.X, Y: yy, W: r.W, H: 36}, act, v.Name)
	}
}

func renameReveal(entries []model.Entry, path string, offset, visible, limit int) int {
	for i, v := range entries {
		if v.Path == path {
			if i < offset {
				return i
			}
			if i >= offset+visible {
				return min(limit, i-visible+1)
			}
			break
		}
	}
	return offset
}
func (c *canvas) fileName(v model.Entry, x, y, w, size float64) {
	if c.s.InlineRenameValid() && v.Path == c.s.RenameTarget && w > 25 {
		c.rr(x-3, y-size-4, w, size+11, 6, c.p.Paper)
		c.editText(c.s.Query, x+3, y, w-10, size, c.p.Ink, c.p.Active, true)
	} else {
		c.txt(c.ellipsis(v.Name, w, size, 400), x, y, size, 400, c.p.Ink)
	}
}
