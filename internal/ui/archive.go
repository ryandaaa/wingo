package ui

import (
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
	"path"
	"path/filepath"
	"strings"
	"time"
)

func zipPalette(dark bool) Palette {
	if dark {
		return Palette{Chrome: "#29292d", Paper: "#202024", Ink: "#f3f2f6", Sub: "#aaa9b2", Soft: "#2a2a2e", Active: "#d5c2fa", Primary: "#d5c2fa", Pop: "#b5a1dc"}
	}
	return Palette{Chrome: "#eeedf2", Paper: "#faf9fc", Ink: "#28262e", Sub: "#696774", Soft: "#efedf3", Active: "#e0cdfa", Primary: "#e0cdfa", Pop: "#b5a1dc"}
}
func zipOn(dark bool) string {
	if dark {
		return "#302143"
	}
	return "#36224d"
}
func zipLine(dark bool) string {
	if dark {
		return "#2c2c30"
	}
	return "#eae8ef"
}
func zipControl(dark bool) string {
	if dark {
		return "#39383f"
	}
	return "#e6e3ec"
}
func zipSize(v uint64) string {
	if v >= 1000000000 {
		return fmt.Sprintf("%.1f GB", float64(v)/1000000000)
	}
	if v >= 1000000 {
		return fmt.Sprintf("%.1f MB", float64(v)/1000000)
	}
	if v >= 10000 {
		return fmt.Sprintf("%.0f KB", float64(v)/1000)
	}
	if v >= 1000 {
		return fmt.Sprintf("%.1f KB", float64(v)/1000)
	}
	return fmt.Sprintf("%d B", v)
}
func (c *canvas) archive() {
	r := c.windowRect()
	a := &c.s.Archive
	old := c.p
	c.p = utilityPalette(zipPalette(c.s.Dark), c.s)
	defer func() { c.p = old }()
	c.appFrame(r, 26, c.p.Chrome)
	c.hit(r, "noop", "Archive")
	c.previewTitleHit(r)
	name := "Archives"
	if a.Path != "" {
		name = filepath.Base(a.Path)
	}
	x, y := r.X+12, r.Y+61
	end := r.Right() - 12
	themeY := r.Y + 13
	if c.s.IndependentWindow() {
		y = r.Y + 10
		end -= 44
		themeY = y + 4
	} else {
		c.trackedText(c.ellipsis(name, r.W-130, 17, 630), r.X+18, c.opticalBaseline(r.Y+30.5, 17, 630), 17, 630, -.45, c.p.Ink)
	}
	c.button(model.Rect{X: r.Right() - 47, Y: themeY, W: 35, H: 35}, "archive:theme", "", map[bool]string{true: "sun", false: "moon"}[c.s.Dark], "")
	for i, v := range []struct {
		act, icon string
		enabled   bool
	}{{"archive:back", "arrow-left", len(a.Back) > 0}, {"archive:forward", "arrow-right", len(a.Forward) > 0}, {"archive:up", "arrow-up", a.Folder != ""}} {
		q := model.Rect{X: x + float64(i)*42, Y: y + 1.5, W: 36, H: 40}
		if v.enabled {
			c.button(q, v.act, "", v.icon, "")
		} else {
			c.icon(v.icon, q.X+9, q.Y+11, 18, blendColor(c.p.Chrome, c.p.Sub, .42))
		}
	}
	pathX := x + 126
	searchW := min(235., max(100., r.W*.26))
	pathW := end - searchW - 6 - pathX
	addr := model.Rect{X: pathX, Y: y, W: max(1, pathW), H: 43}
	c.rr(addr.X, addr.Y, addr.W, addr.H, 23, c.p.Paper)
	parts := []string{name}
	if a.Folder != "" {
		parts = append(parts, strings.Split(a.Folder, "/")...)
	}
	px := addr.X + 18
	trail := ""
	for i, label := range parts {
		if i > 0 {
			c.icon("chevron-right", px-2, y+14.5, 14, c.p.Sub)
			px += 17
			trail = path.Join(trail, label)
		}
		w := min(c.measure(label, 13, 500)+12, max(0., addr.Right()-px-4))
		if w < 20 {
			break
		}
		ink := c.p.Sub
		weight := 500
		if i == len(parts)-1 {
			ink = c.p.Ink
			weight = 600
		}
		c.opticalText(c.ellipsis(label, w-8, 13, weight), px+4, y+21.5, 13, weight, ink)
		c.hit(model.Rect{X: px, Y: y + 5, W: w, H: 33}, "archive:go:"+trail, label)
		px += w + 3
	}
	sr := model.Rect{X: end - searchW, Y: y, W: searchW, H: 43}
	c.rr(sr.X, sr.Y, sr.W, sr.H, 23, c.p.Paper)
	c.icon("search", sr.X+13, y+13, 17, c.p.Sub)
	if c.s.Focus == "archive-search" {
		c.editText(a.Query, sr.X+39, c.opticalBaseline(y+21.5, 13, 400), sr.W-50, 13, c.p.Ink, c.p.Active, true)
	} else {
		q := a.Query
		if q == "" {
			q = "Search archive"
		}
		c.opticalText(c.ellipsis(q, sr.W-50, 13, 400), sr.X+39, y+21.5, 13, 400, c.p.Sub)
	}
	c.hit(sr, "focus:archive-search", "Search archive")
	main := model.Rect{X: r.X + 10, Y: y + 53, W: r.W - 20, H: r.Bottom() - y - 63}
	sheet := main
	panelW := 313.
	if r.W < 830 {
		panelW = 270
	}
	if a.ExtractPanel && r.W > 620 {
		sheet.W -= panelW + 8
	}
	c.rr(sheet.X, sheet.Y, sheet.W, sheet.H, 21, c.p.Paper)
	if a.Busy || a.Error != "" || a.Path == "" {
		c.zipWait(sheet, name)
		return
	}
	toolbar := model.Rect{X: sheet.X, Y: sheet.Y, W: sheet.W, H: 63}
	c.line(sheet.X, toolbar.Bottom(), sheet.Right(), toolbar.Bottom(), zipLine(c.s.Dark))
	c.bloomAction(model.Rect{X: sheet.X + 15, Y: sheet.Y + 12, W: 113, H: 39}, "archive:extract", "Extract all", "archive-restore", c.p.Active, utilityOn(zipOn(c.s.Dark), c.s, c.p.Active))
	enabled := len(a.SelectedPaths()) > 0
	bx := sheet.X + 133
	if enabled {
		c.bloomAction(model.Rect{X: bx, Y: sheet.Y + 12, W: 158, H: 39}, "archive:extract-selected", "Extract selected", "download", zipControl(c.s.Dark), c.p.Ink)
	} else {
		c.icon("download", bx+12, sheet.Y+23, 17, blendColor(c.p.Paper, c.p.Sub, .42))
		c.opticalText("Extract selected", bx+36, sheet.Y+31.5, 13, 400, blendColor(c.p.Paper, c.p.Sub, .42))
	}
	rows := a.Visible()
	// Real data table follows Astra's column ratios. Hide Date modified only
	// at the specified narrow breakpoint, not when an empty cell is present.
	rowX := sheet.X + 11
	rowW := sheet.W - 22
	dateVisible := r.W > 830 && rowW >= 550
	gap := 12.
	if !dateVisible {
		gap = 8
	}
	weights := []float64{1.8, .7}
	headings := []string{"Name", "Size"}
	sortKeys := []string{"name", "size"}
	packedCol, dateCol := -1, -1
	if a.PackedEntriesKnown() {
		packedCol = len(weights)
		weights = append(weights, .7)
		headings = append(headings, "Packed")
		sortKeys = append(sortKeys, "packed")
	}
	if dateVisible {
		dateCol = len(weights)
		weights = append(weights, .8)
		headings = append(headings, "Date modified")
		sortKeys = append(sortKeys, "date")
	} else {
		weights[0] = 1.7
	}
	total := 0.
	for _, v := range weights {
		total += v
	}
	cw := make([]float64, len(weights))
	xs := make([]float64, len(weights))
	available := rowW - 24 - float64(len(weights)-1)*gap
	xx := rowX + 12
	for i, v := range weights {
		cw[i] = max(1, available*v/total)
		xs[i] = xx
		xx += cw[i] + gap
	}
	headerY := toolbar.Bottom()
	for i := range weights {
		label := headings[i]
		if i != 0 && a.Sort == sortKeys[i] {
			if a.Descending {
				label += " ↓"
			} else {
				label += " ↑"
			}
		}
		if i == 1 || i == packedCol {
			c.rightText(label, xs[i]+cw[i], c.opticalBaseline(headerY+21, 12, 400), 12, 400, c.p.Sub)
		} else {
			c.opticalText(label, xs[i], headerY+21, 12, 400, c.p.Sub)
		}
		if i == 0 && (a.Sort == sortKeys[i] || a.Sort == "") {
			icon := "chevron-down"
			if a.Descending {
				icon = "chevron-up"
			}
			c.icon(icon, xs[i]+c.measure(label, 12, 400)+6, headerY+14, 14, c.p.Sub)
		}
		c.hit(model.Rect{X: xs[i], Y: headerY, W: cw[i], H: 42}, "archive:sort:"+sortKeys[i], headings[i])
	}
	footer := sheet.Bottom() - 44
	top := headerY + 42
	cap := max(1, int((footer-top-8)/44))
	limit := max(0, len(rows)-cap)
	start := min(a.Scroll, limit)
	c.scrolls = append(c.scrolls, ScrollRegion{model.Rect{X: rowX, Y: top, W: rowW, H: max(1, footer-top)}, "@archive", limit})
	for i := start; i < min(len(rows), start+cap); i++ {
		v := rows[i]
		yy := top + float64(i-start)*44
		q := model.Rect{X: rowX, Y: yy, W: rowW, H: 41}
		act := "archive:select:" + v.Name
		finish := c.beginPress(q, act)
		selected := a.Selected[path.Join(a.Folder, v.Name)]
		ink, meta := c.p.Ink, c.p.Sub
		if selected {
			c.rr(q.X, q.Y, q.W, q.H, 14, c.p.Active)
			ink = utilityOn(zipOn(c.s.Dark), c.s, c.p.Active)
			meta = blendColor(ink, c.p.Active, .2)
		} else if c.s.Hover == act {
			c.rr(q.X, q.Y, q.W, q.H, 10, c.p.Soft)
		}
		if v.Directory {
			c.folder(xs[0], yy+8, 25, "")
		} else {
			c.icon("file-text", xs[0]+2.5, yy+10.5, 20, meta)
		}
		c.opticalText(c.ellipsis(v.Name, cw[0]-35, 13, 400), xs[0]+35, yy+20.5, 13, 400, ink)
		c.rightText(zipSize(v.Size), xs[1]+cw[1], c.opticalBaseline(yy+20.5, 12, 400), 12, 400, meta)
		if packedCol >= 0 {
			c.rightText(zipSize(v.Compressed), xs[packedCol]+cw[packedCol], c.opticalBaseline(yy+20.5, 12, 400), 12, 400, meta)
		}
		if dateCol >= 0 {
			value := "—"
			if !v.Modified.IsZero() {
				value = v.Modified.Format("02/01/2006")
			}
			c.opticalText(value, xs[dateCol]+8, yy+20.5, 12, 400, meta)
		}
		finish()
		c.hit(q, act, v.Name)
	}
	if len(rows) == 0 {
		c.line(rowX+12, top+15, rowX+rowW-12, top+15, zipLine(c.s.Dark))
		label := "This archive folder is empty."
		if a.Query != "" {
			label = "No matching items in this folder."
		}
		c.opticalCentered(label, sheet.X+sheet.W/2, top+44, 13, 400, c.p.Sub)
	}
	c.line(sheet.X, footer, sheet.Right(), footer, zipLine(c.s.Dark))
	count := fmt.Sprintf("%d items", len(rows))
	if n := len(a.SelectedPaths()); n > 0 {
		count = fmt.Sprintf("%d selected", n)
	}
	c.opticalText(count, sheet.X+16, footer+22, 12, 400, c.p.Sub)
	rw := sheet.Right() - 16
	orig := zipSize(a.Total)
	packed := zipSize(a.Compressed)
	if !dateVisible {
		c.rightText("Original  "+orig, rw, c.opticalBaseline(footer+22, 12, 400), 12, 400, c.p.Sub)
	} else if !a.PackedEntriesKnown() {
		c.rightText("Archive file  "+packed, rw, c.opticalBaseline(footer+22, 12, 400), 12, 400, c.p.Sub)
		rw -= c.measure("Archive file  "+packed, 12, 400) + 20
		c.rightText("Original  "+orig, rw, c.opticalBaseline(footer+22, 12, 400), 12, 400, c.p.Sub)
	} else {
		rw -= 64
		c.rr(rw, footer+16.5, 64, 11, 5, c.p.Soft)
		if a.Total > 0 {
			c.rr(rw, footer+16.5, 64*min(1., float64(a.Compressed)/float64(a.Total)), 11, 5, c.p.Pop)
		}
		rw -= 14
		c.rightText("Compressed  "+packed, rw, c.opticalBaseline(footer+22, 12, 400), 12, 400, c.p.Sub)
		rw -= c.measure("Compressed  "+packed, 12, 400) + 14
		c.rightText("Original  "+orig, rw, c.opticalBaseline(footer+22, 12, 400), 12, 400, c.p.Sub)
	}
	if a.ExtractPanel {
		panel := model.Rect{X: main.Right() - panelW, Y: main.Y, W: panelW, H: main.H}
		c.zipExtractPanel(panel)
	}
}
func (c *canvas) zipWait(r model.Rect, name string) {
	a := &c.s.Archive
	title, detail, count, unit, action, label := "Open an archive", "Browse ZIP, TAR, TAR.GZ or 7z.", 0, "", "archive:open", "Open"
	if a.Busy {
		title = "Reading " + name
		p := a.Progress
		detail = p.Stage
		if detail == "" {
			detail = "Checking archive structure and safe entry paths."
		}
		count = p.Done
		unit = "entries read"
		if p.Count > 0 {
			unit = fmt.Sprintf("of %d entries", p.Count)
		}
		action = "archive:cancel"
		label = "Cancel"
		if a.CancelRequested {
			title = "Canceling archive read"
			detail = "Closing the current archive reader."
			action = ""
		}
	} else if a.Error != "" {
		title = "Archive could not be opened"
		detail = a.Error
		label = "Open"
	}
	c.systemWait(r, title, detail, count, unit, action, label)

}
func (c *canvas) zipExtractPanel(r model.Rect) {
	a := &c.s.Archive
	c.rr(r.X, r.Y, r.W, r.H, 21, c.p.Paper)
	c.hit(r, "noop", "Extraction")
	x, y, w := r.X+16, r.Y+17, r.W-32
	title := "Extract archive"
	if a.ExtractSelectedOnly {
		title = "Extract selected"
	}
	if a.Extracting {
		title = "Extracting"
	} else if a.Extracted != "" {
		title = "Extraction complete"
	}
	c.opticalText(c.ellipsis(title, w-37, 17, 620), x, y+15.5, 17, 620, c.p.Ink)
	c.button(model.Rect{X: r.Right() - 47, Y: y, W: 31, H: 31}, "archive:cancel", "", "x", "")
	y += 52
	if a.Extracting {
		p := a.Progress
		if p.TotalBytes > 0 && p.Stage == "Extracting into new folder" {
			pct := 100 * float64(min(p.Bytes, p.TotalBytes)) / float64(p.TotalBytes)
			c.txt(fmt.Sprintf("%.0f%%", pct), x, y+26, 30, 600, c.p.Ink)
			y += 43
			c.rr(x, y, w, 11, 6, c.p.Soft)
			if pct > 0 {
				c.rr(x, y, w*pct/100, 11, 6, c.p.Pop)
			}
			y += 25
		}
		stage := p.Stage
		if stage == "" {
			stage = "Preparing archive"
		}
		if a.CancelRequested {
			stage = "Cancelling and cleaning up"
		}
		c.txt(c.ellipsis(stage, w, 14, 620), x, y+17, 14, 620, c.p.Ink)
		y += 38
		if p.Count > 0 {
			c.txt(fmt.Sprintf("%d of %d entries", p.Done, p.Count), x, y+15, 13, 400, c.p.Sub)
			y += 25
		}
		if p.TotalBytes > 0 {
			c.txt(zipSize(p.Bytes)+" of "+zipSize(p.TotalBytes), x, y+15, 13, 400, c.p.Sub)
			y += 30
		}
		c.txt("Destination", x, y+16, 12, 400, c.p.Sub)
		c.txt(c.ellipsis(a.ExtractParent, w, 13, 400), x, y+40, 13, 400, c.p.Ink)
		c.bloomAction(model.Rect{X: x, Y: r.Bottom() - 62, W: w, H: 44}, "archive:cancel", "Cancel", "", zipControl(c.s.Dark), c.p.Ink)
		return
	}
	if a.Extracted != "" {
		c.icon("circle-check", x, y, 25, c.p.Pop)
		c.opticalText(fmt.Sprintf("%d files extracted", a.ExtractCount), x+35, y+12, 14, 620, c.p.Ink)
		y += 52
		c.txt("Destination", x, y+15, 12, 400, c.p.Sub)
		c.txt(c.ellipsis(a.Extracted, w, 13, 400), x, y+39, 13, 400, c.p.Ink)
		c.bloomAction(model.Rect{X: x, Y: r.Bottom() - 112, W: w, H: 44}, "archive:destination", "Open folder", "folder-open", zipControl(c.s.Dark), c.p.Ink)
		c.bloomAction(model.Rect{X: x, Y: r.Bottom() - 62, W: w, H: 44}, "archive:cancel", "Done", "", c.p.Active, utilityOn(zipOn(c.s.Dark), c.s, c.p.Active))
		return
	}
	c.txt("Extract to", x, y+13, 12, 400, c.p.Sub)
	y += 22
	c.rr(x, y, w, 44, 13, c.p.Chrome)
	c.icon("folder-open", x+11, y+13.5, 17, c.p.Sub)
	if c.s.Focus == "archive-dest" {
		c.editText(a.ExtractParent, x+37, c.opticalBaseline(y+22, 13, 400), w-44, 13, c.p.Ink, c.p.Active, true)
	} else {
		base := model.ArchiveBase(a.Path)
		parent := a.ExtractParent
		if parent != "" && base != "" {
			parent += " > " + base
		}
		c.opticalText(c.ellipsis(parent, w-44, 13, 400), x+37, y+22, 13, 400, c.p.Ink)
	}
	c.hit(model.Rect{X: x, Y: y, W: 34, H: 44}, "archive:pick-destination", "Choose destination parent")
	c.hit(model.Rect{X: x + 34, Y: y, W: w - 34, H: 44}, "focus:archive-dest", "Destination parent folder")
	y += 64
	count, total, packed := a.SelectionTotals()
	c.rr(x, y, w, 96, 15, c.p.Soft)
	c.opticalText(fmt.Sprintf("%d files", count), x+13, y+19, 14, 550, c.p.Ink)
	c.rightText(zipSize(total)+" required", x+w-13, c.opticalBaseline(y+19, 12, 400), 12, 400, c.p.Sub)
	if a.PackedEntriesKnown() {
		c.rr(x+13, y+42, w-26, 11, 6, zipControl(c.s.Dark))
		if total > 0 {
			c.rr(x+13, y+42, (w-26)*min(1., float64(packed)/float64(total)), 11, 6, c.p.Pop)
		}
		c.opticalText("Packed  "+zipSize(packed), x+13, y+75, 12, 400, c.p.Sub)
		c.rightText("Original  "+zipSize(total), x+w-13, c.opticalBaseline(y+75, 12, 400), 12, 400, c.p.Sub)
	} else {
		c.opticalText("Archive file", x+13, y+62, 12, 400, c.p.Sub)
		c.rightText(zipSize(a.Compressed), x+w-13, c.opticalBaseline(y+62, 12, 400), 12, 550, c.p.Ink)
	}
	y += 115
	check := model.Rect{X: x, Y: y, W: 17, H: 17}
	c.stroke(check.X, check.Y, check.W, check.H, 5, c.p.Sub)
	if a.OpenAfter {
		c.rr(check.X, check.Y, 17, 17, 6, c.p.Pop)
		c.icon("check", check.X+2.5, check.Y+2.5, 12, utilityOn(zipOn(c.s.Dark), c.s, c.p.Active))
	}
	c.opticalText("Open folder when finished", x+27, y+8.5, 13, 400, c.p.Ink)
	c.hit(model.Rect{X: x, Y: y - 6, W: w, H: 30}, "archive:toggle-open", "Open folder when finished")
	y += 36
	c.txt("Destination preview", x, y+13, 12, 400, c.p.Sub)
	y += 28
	base := model.ArchiveBase(a.Path)
	c.folder(x, y, 22, "")
	c.opticalText(c.ellipsis(base, w-30, 13, 620), x+32, y+11, 13, 620, c.p.Ink)
	y += 29
	var preview []string
	dirs := map[string]bool{}
	for _, e := range a.Entries {
		parts := strings.Split(e.Name, "/")
		for j := 1; j < len(parts); j++ {
			dirs[strings.Join(parts[:j], "/")] = true
		}
		if e.Directory {
			dirs[e.Name] = true
		}
	}
	if a.ExtractSelectedOnly {
		preview = a.SelectedPaths()
	} else {
		copyA := *a
		copyA.Folder = ""
		copyA.Query = ""
		for _, v := range copyA.Visible() {
			preview = append(preview, v.Name)
		}
	}
	shown := 0
	for i, p := range preview {
		if i >= 2 || y+24 > r.Bottom()-85 {
			break
		}
		if dirs[p] {
			c.folder(x+21, y+2, 18, "")
		} else {
			c.icon("file-text", x+22, y+3, 17, c.p.Sub)
		}
		c.opticalText(c.ellipsis(path.Base(p), w-52, 12, 400), x+47, y+12, 12, 400, c.p.Sub)
		y += 24
		shown++
	}
	if len(preview) > shown && y+20 < r.Bottom()-55 {
		c.opticalText(fmt.Sprintf("%d more items", len(preview)-shown), x+21, y+12, 12, 400, c.p.Sub)
	}
	if a.ExtractError != "" {
		c.txt(c.ellipsis(a.ExtractError, w, 12, 400), x, r.Bottom()-75, 12, 400, c.p.Sub)
	}
	bw := (w - 5) / 2
	c.bloomAction(model.Rect{X: x, Y: r.Bottom() - 48, W: bw, H: 44}, "archive:cancel", "Cancel", "", zipControl(c.s.Dark), c.p.Ink)
	c.bloomAction(model.Rect{X: x + bw + 5, Y: r.Bottom() - 48, W: bw, H: 44}, "archive:start-extract", "Extract", "", c.p.Active, utilityOn(zipOn(c.s.Dark), c.s, c.p.Active))
}

func ArchiveFixture() model.Archive {
	a := model.Archive{Path: "Bloom assets.zip"}
	for _, v := range []struct {
		name         string
		size, packed float64
	}{
		{"Fonts/Onest-Regular.ttf", 420, 254}, {"Fonts/Onest-Medium.ttf", 420, 259}, {"Fonts/Onest-SemiBold.ttf", 420, 260}, {"Fonts/OFL.txt", 4.3, 1.8},
		{"Icons/apps.svg", 224, 51}, {"Icons/folders.svg", 97, 26}, {"Icons/system.svg", 286, 66},
		{"Wallpapers/Bloom 01.png", 2840, 2610}, {"Wallpapers/Bloom 02.png", 3170, 2800}, {"Wallpapers/Bloom 03.png", 2950, 2680},
		{"Mockups/Desktop.png", 2150, 1640}, {"Mockups/Files.png", 1840, 1420}, {"Mockups/Launcher.png", 1350, 1020},
		{"Bloom guide.pdf", 1600, 1190}, {"README.md", 12.6, 4.2}, {"palette.json", 3.8, 1.6}, {"LICENSE.txt", 5.3, 2.1},
	} {
		z := model.ArchiveEntry{Name: v.name, Size: uint64(v.size * 1000), Compressed: uint64(v.packed * 1000), Modified: time.Date(2026, 12, 31, 15, 0, 0, 0, time.UTC)}
		a.Entries = append(a.Entries, z)
		a.Total += z.Size
		a.Compressed += z.Compressed
	}
	return a
}
