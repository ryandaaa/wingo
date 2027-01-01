package ui

import (
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
	"math"
	"path/filepath"
	"strings"
)

func bytesLabel(v uint64) string {
	if v >= 1<<30 {
		return fmt.Sprintf("%.2f GB", float64(v)/(1<<30))
	}
	if v >= 1<<20 {
		return fmt.Sprintf("%.1f MB", float64(v)/(1<<20))
	}
	if v >= 1<<10 {
		return fmt.Sprintf("%.1f KB", float64(v)/(1<<10))
	}
	return fmt.Sprintf("%d B", v)
}
func diskPalette(dark bool) Palette {
	if dark {
		return Palette{Chrome: "#2b2c30", Paper: "#1e1f22", Ink: "#f3f2f6", Sub: "#babbc3", Soft: "#292a2e", Active: "#cfbaff", Primary: "#cfbaff", Pop: "#c8b6f6"}
	}
	return Palette{Chrome: "#efedf4", Paper: "#ffffff", Ink: "#25242a", Sub: "#63616b", Soft: "#f3f2f6", Active: "#62449e", Primary: "#62449e", Pop: "#c8b6f6"}
}

var diskColors = []string{"#c8b6f6", "#8ed5be", "#f3cb80", "#96c5ec", "#f5aa96", "#d3d59a", "#bdbcc7", "#c3dafa"}

func diskPct(v, total uint64) float64 {
	if total == 0 {
		return 0
	}
	return min(100., 100*float64(v)/float64(total))
}
func (c *canvas) diskUsage() {
	r := c.windowRect()
	s := c.s
	d := s.Disk
	old := c.p
	c.p = utilityPalette(diskPalette(s.Dark), c.s)
	defer func() { c.p = old }()
	c.appFrame(r, 24, c.p.Chrome)
	c.hit(r, "noop", "Disk Usage")
	c.previewTitleHit(r)
	cy := r.Y + 35
	top, headerModeX, searchStart, mainY := 16., 123., 286., 70.
	if c.s.IndependentWindow() {
		cy = r.Y + 27
		top = 8
		headerModeX = 14
		searchStart = 14
		mainY = 54
	} else {
		c.trackedText("Disk Usage", r.X+22, c.opticalBaseline(cy, 18, 640), 18, 640, -.6, c.p.Ink)
	}
	if !c.s.IndependentWindow() {
		for i, v := range []struct {
			a, label string
			on       bool
		}{{"disk:drive", "Drive", !s.DiskPathMode}, {"disk:path", "Path", s.DiskPathMode}} {
			q := model.Rect{X: r.X + headerModeX + float64(i)*72, Y: r.Y + top, W: 68, H: 38}
			fill, ink := blendColor(c.p.Chrome, c.p.Ink, .06), c.p.Ink
			if v.on {
				fill = c.p.Active
				ink = c.p.Paper
			}
			rad := 7.
			if v.on {
				rad = 20
			}
			c.rr(q.X, q.Y, q.W, q.H, rad, fill)
			c.fixedLabelCentered(v.label, q.X+q.W/2, cy, 14, 400, ink)
			c.hit(q, v.a, v.label)
		}
	}
	searchX := r.X + searchStart
	searchR := r.Right() - 209
	scanX := r.Right() - 181
	if c.s.IndependentWindow() {
		searchR = r.Right() - 137
		scanX = r.Right() - 121
	}
	if searchR-searchX >= 58 {
		q := model.Rect{X: searchX, Y: r.Y + top - 2, W: max(1, searchR-searchX), H: 42}
		c.rr(q.X, q.Y, q.W, q.H, 22, c.p.Paper)
		c.icon("search", q.X+15, q.Y+12, 18, c.p.Ink)
		v := s.DiskQuery
		if v == "" {
			v = "Find files and folders"
		}
		if s.Focus == "disk-search" {
			c.editText(s.DiskQuery, q.X+44, c.opticalBaseline(cy, 14, 400), max(1, q.W-map[bool]float64{true: 44, false: 95}[q.W <= 200]), 14, c.p.Ink, c.p.Active, true)
		} else {
			c.opticalText(c.ellipsis(v, max(1, q.W-map[bool]float64{true: 44, false: 95}[q.W <= 200]), 14, 400), q.X+44, cy, 14, 400, c.p.Sub)
		}
		if q.W > 200 {
			for i, key := range []string{"Ctrl", "F"} {
				w := 31.
				x := q.Right() - 69 + float64(i)*35
				if i == 1 {
					w = 20
				}
				c.rr(x, q.Y+11, w, 21, 6, c.p.Soft)
				c.fixedLabelCentered(key, x+w/2, cy, 12, 400, c.p.Sub)
			}
		}
		c.hit(q, "focus:disk-search", "Find files and folders")
	}
	scanA, scanLabel, scanIcon := "disk:scan", "Rescan", "refresh-cw"
	if s.DiskLoading {
		scanA, scanLabel, scanIcon = "disk:cancel", "Cancel", "x"
	}
	c.bloomAction(model.Rect{X: scanX, Y: r.Y + top, W: 107, H: 38}, scanA, scanLabel, scanIcon, c.p.Chrome, c.p.Ink)
	if !c.s.IndependentWindow() {
		c.button(model.Rect{X: r.Right() - 64, Y: r.Y + top, W: 40, H: 38}, "disk:theme", "", map[bool]string{true: "sun", false: "moon"}[s.Dark], "")
	}
	main := model.Rect{X: r.X + 14, Y: r.Y + mainY, W: r.W - 28, H: r.H - mainY - 38}
	sideW := min(450., max(324., r.W*.29))
	if r.W < 850 {
		sideW = max(240., r.W*.36)
	}
	left := model.Rect{X: main.X, Y: main.Y, W: main.W - sideW - 10, H: main.H}
	right := model.Rect{X: left.Right() + 10, Y: main.Y, W: sideW, H: main.H}
	if r.W < 620 {
		left.W = main.W
		left.H = max(132, min(main.H*.45, main.H-186))
		right = model.Rect{X: main.X, Y: left.Bottom() + 8, W: main.W, H: main.Bottom() - left.Bottom() - 8}
	}
	c.rr(left.X, left.Y, left.W, left.H, 26, c.p.Paper)
	c.rr(right.X, right.Y, right.W, right.H, 26, c.p.Paper)
	x := left.X + 21
	y := left.Y + 21
	w := left.W - 42
	root := d.Root
	if root == "" {
		root = s.Explorer.Root
	}
	label := filepath.Base(root)
	if label == "." || label == "" || label == string(filepath.Separator) || strings.HasSuffix(root, ":\\") {
		label = root
	}
	if strings.HasSuffix(root, ":\\") {
		label = "Local Disk (" + strings.TrimSuffix(root, "\\") + ")"
	}
	if root == "Local Disk (C:)" {
		label = root
	}
	nested := d.Root != "" && s.DiskOrigin != "" && d.Root != s.DiskOrigin
	if nested {
		c.button(model.Rect{X: x, Y: y, W: 34, H: 36}, "disk:up", "", "arrow-up", "")
		x += 39
		w -= 39
	}
	// Logical/allocated measurement is one compact segmented control, separate
	// from the original Drive/Path view selection.
	modeW := 154.
	homeW := 0.
	if nested {
		homeW = 42
	}
	modeX := left.Right() - 21 - homeW - modeW
	extraY := 0.
	if modeX-x < 100 {
		extraY = 42
		modeX = left.X + 21
	}
	labelW := modeX - x - 8
	if extraY > 0 {
		labelW = left.Right() - 21 - homeW - x
	}
	c.opticalText(c.ellipsis(label, max(20, labelW-20), 14, 630), x+6, y+18, 14, 630, c.p.Ink)
	if !s.DiskLoading {
		c.hit(model.Rect{X: x, Y: y, W: max(1, labelW), H: 36}, "disk:choose", "Choose a drive or folder")
		if labelW > 32 {
			labelText := c.ellipsis(label, max(20, labelW-20), 14, 630)
			c.icon("chevron-down", min(x+labelW-18, x+12+c.measure(labelText, 14, 630)), y+10, 16, c.p.Sub)
		}
	}
	if nested {
		c.button(model.Rect{X: left.Right() - 59, Y: y, W: 38, H: 36}, "disk:root", "", "home", "")
	}
	c.rr(modeX, y+extraY, modeW, 36, 17, c.p.Soft)
	for i, v := range []struct {
		action, label string
		on            bool
	}{{"disk:logical", "Logical", !d.Allocated}, {"disk:allocated", "Allocated", d.Allocated}} {
		q := model.Rect{X: modeX + 3 + float64(i)*74, Y: y + 3 + extraY, W: 74, H: 30}
		finish := c.beginPress(q, v.action)
		ink := c.p.Sub
		if v.on {
			c.rr(q.X, q.Y, q.W, q.H, 15, c.p.Active)
			ink = c.p.Paper
		}
		c.fixedLabelCentered(v.label, q.X+q.W/2, q.Y+q.H/2, 12, 530, ink)
		finish()
		if !s.DiskLoading {
			c.hit(q, v.action, v.label+" file size")
		}
	}
	x = left.X + 25
	w = left.W - 50
	y = left.Y + 74 + extraY
	amount, unit := diskValue(d.Bytes)
	allocationUnknown := d.Allocated && d.UnknownAllocation > 0 && d.UnknownAllocation == d.Files && d.Bytes == 0
	if !d.Allocated && d.Capacity > 0 && (strings.HasSuffix(root, ":\\") || root == "Local Disk (C:)") && !s.DiskPathMode {
		amount, unit = diskValue(d.Capacity - d.Available)
		unit += " used"
	} else {
		if d.Allocated {
			unit += " allocated"
		} else {
			unit += " measured"
		}
	}
	if allocationUnknown {
		amount, unit = "Unknown", ""
	}
	c.trackedText(amount, x, c.opticalBaseline(y+24, 42, 560), 42, 560, -1.7, c.p.Ink)
	nx := x + c.measure(amount, 42, 560) - float64(len(amount))*1.4 + 10
	c.opticalText(unit, nx, y+31, 17, 560, c.p.Sub)
	bx := max(x+215, nx+c.measure(unit, 17, 560)+24)
	bw := left.Right() - 25 - bx
	if bw > 70 && d.Capacity > 0 && !allocationUnknown {
		c.opticalText(fmt.Sprintf("%.1f%% of drive", diskPct(d.Bytes, d.Capacity)), bx, y+6, 12, 400, c.p.Sub)
		if !d.Allocated && (strings.HasSuffix(root, ":\\") || root == "Local Disk (C:)") && !s.DiskPathMode {
			c.rr(bx, y-3, bw*.58, 19, 4, c.p.Paper)
			c.opticalText(fmt.Sprintf("%.1f%% of drive", diskPct(d.Capacity-d.Available, d.Capacity)), bx, y+6, 12, 400, c.p.Sub)
		}
		c.rightText(diskFormat(d.Available)+" free", bx+bw, c.opticalBaseline(y+6, 12, 400), 12, 400, c.p.Sub)
		c.rr(bx, y+22, bw, 18, 9, c.p.Soft)
		used := d.Bytes
		if !d.Allocated && (strings.HasSuffix(root, ":\\") || root == "Local Disk (C:)") && !s.DiskPathMode {
			used = d.Capacity - d.Available
		}
		usedW := bw * diskPct(used, d.Capacity) / 100
		freeR := model.Rect{X: bx + usedW + 3, Y: y + 22, W: max(0, bw-usedW-6), H: 18}
		if !d.Allocated {
			c.clipViewport(freeR, func() {
				for xx := freeR.X - 18; xx < freeR.Right()+18; xx += 9 {
					c.line(xx, y+40, xx+18, y+22, blendColor(c.p.Soft, c.p.Sub, .16))
					c.line(xx+1, y+40, xx+19, y+22, blendColor(c.p.Soft, c.p.Sub, .16))
				}
			})
		}
		c.rr(bx, y+22, usedW, 18, 8, c.p.Active)
	} else if bw > 70 && !allocationUnknown {
		c.opticalText(fmt.Sprintf("%d files", d.Files), bx, y+7, 12, 400, c.p.Sub)
		c.rr(bx, y+22, bw, 18, 9, c.p.Soft)
		if d.Bytes > 0 {
			offset := bx
			for i, v := range d.Items {
				tw := bw * float64(v.Bytes) / float64(d.Bytes)
				c.rr(offset, y+22, max(0, tw-2), 18, 4, diskColors[i%len(diskColors)])
				offset += tw
			}
		}
	}
	area := model.Rect{X: left.X + 21, Y: left.Y + 140 + extraY, W: left.W - 42, H: main.H - 162 - extraY}
	if left.H != main.H {
		area.H = left.H - 162 - extraY
	}
	if area.H < 55 && area.H > 0 && d.Bytes > 0 && !s.DiskLoading {
		for _, t := range model.DiskTiles(d.Items, area) {
			c.diskTile(t)
		}
	} else if s.DiskLoading || d.Finished.IsZero() || d.Err != "" || d.Bytes == 0 {
		c.diskEmpty(area, d)
	} else if s.DiskPathMode {
		yy := area.Y + 6
		c.opticalText(c.ellipsis(label, area.W-150, 14, 630), area.X+8, yy+16, 14, 630, c.p.Ink)
		c.rightText(diskFormat(d.Bytes), area.Right()-8, c.opticalBaseline(yy+16, 13, 400), 13, 400, c.p.Sub)
		yy += 35
		off := area.X + 3
		for i, v := range d.Items {
			tw := (area.W - 6) * float64(v.Bytes) / float64(d.Bytes)
			if tw < 1 {
				off += tw
				continue
			}
			q := model.Rect{X: off, Y: yy, W: max(1, tw-4), H: 64}
			c.rr(q.X, q.Y, q.W, q.H, 12, diskColors[i%8])
			if q.W > 54 {
				c.opticalCentered(c.ellipsis(v.Name, q.W-12, 14, 630), q.X+q.W/2, q.Y+22, 14, 630, "#22222c")
				c.opticalCentered(c.ellipsis(diskFormat(v.Bytes), q.W-12, 13, 400), q.X+q.W/2, q.Y+43, 13, 400, "#22222c")
			}
			c.hit(q, "disk:go:"+v.Path, v.Name)
			off += tw
		}
		c.opticalText("Select a folder to inspect its contents", area.X+8, yy+94, 13, 400, c.p.Sub)
	} else {
		for _, t := range model.DiskTiles(d.Items, area) {
			c.diskTile(t)
		}
	}
	c.diskList(right, d)
	footerY := r.Bottom() - 17
	status := "Read-only scan of logical file sizes"
	if d.Allocated {
		status = fmt.Sprintf("Read-only allocation (%d shared links, %d unknown, %d skipped)", d.SharedLinks, d.UnknownAllocation, d.Skipped)
	}
	if root == "Local Disk (C:)" {
		status = "Design fixture (sample values)"
	}
	if d.Partial || d.Skipped > 0 {
		if d.Allocated {
			status = fmt.Sprintf("Partial allocation (%d shared, %d unknown, %d skipped)", d.SharedLinks, d.UnknownAllocation, d.Skipped)
		} else {
			status = fmt.Sprintf("Partial scan (%d entries skipped)", d.Skipped)
		}
	}
	if d.IndexLimited {
		status += ", search index limited"
	}
	if c.s.Hover != "" && strings.HasPrefix(c.s.Hover, "disk:go:") {
		p := strings.TrimPrefix(c.s.Hover, "disk:go:")
		for _, v := range d.Visible(s.DiskQuery, false, false) {
			if v.Path == p {
				status = v.Name + "   " + diskFormat(v.Bytes)
				break
			}
		}
	}
	c.icon("hard-drive", r.X+23, footerY-9, 17, c.p.Sub)
	c.opticalText(c.ellipsis(status, r.W-235, 12, 400), r.X+50, footerY, 12, 400, c.p.Sub)
	if !d.Finished.IsZero() {
		c.rightText("Last scan   "+d.Finished.Format("15:04:05"), r.Right()-23, c.opticalBaseline(footerY, 12, 400), 12, 400, c.p.Sub)
	}
}
func diskValue(v uint64) (string, string) {
	if v >= 1e9 {
		return fmt.Sprintf("%.1f", float64(v)/1e9), "GB"
	}
	if v >= 1e6 {
		return fmt.Sprintf("%.1f", float64(v)/1e6), "MB"
	}
	if v >= 1e3 {
		return fmt.Sprintf("%.1f", float64(v)/1e3), "KB"
	}
	return fmt.Sprint(v), "B"
}
func diskFormat(v uint64) string { a, b := diskValue(v); return a + " " + b }
func (c *canvas) diskTile(t model.DiskTile) {
	q := t.Rect
	q.X += 3
	q.Y += 3
	q.W -= 6
	q.H -= 6
	if q.W < 1 || q.H < 1 {
		return
	}
	color := diskColors[t.Color%8]
	rad := min(20., math.Round(min(q.W, q.H)/5))
	c.rr(q.X, q.Y, q.W, q.H, rad, color)
	act := "disk:go:" + t.Item.Path
	if c.s.Hover == act {
		c.stroke(q.X+2, q.Y+2, q.W-4, q.H-4, rad, "#ffffff")
	}
	pad := min(20., max(4., math.Floor(min(q.W, q.H)*.086)))
	width := q.W - pad*2 - 2
	height := q.H - pad*2
	if width < 12 || height < 12 {
		c.hit(q, act, t.Item.Name)
		return
	}
	area := math.Sqrt(q.W * q.H)
	title := min(44., min(area*.14, height*.32))
	size := min(60., min(area*.178, height*.36))
	name := t.Item.Name
	label := diskFormat(t.Item.Bytes)
	var lines []string
	for px := math.Round(title); px >= 10; px-- {
		title = px
		if c.measure(name, px, 640)-float64(len([]rune(name)))*px*.03 <= width {
			lines = []string{name}
			break
		}
		parts := strings.Fields(name)
		if len(parts) == 2 && c.measure(parts[0], px, 640) <= width && c.measure(parts[1], px, 640) <= width && px*2.24 < height {
			lines = parts
			break
		}
	}
	if len(lines) > 0 {
		for i, v := range lines {
			c.trackedText(v, q.X+pad, c.opticalBaseline(q.Y+pad+title*.56+3+float64(i)*title*1.12, title, 640), title, 640, -title*.04, "#22222c")
		}
	}
	for size = math.Round(size); size >= 12; size-- {
		if c.measure(label, size, 550)-float64(len(label))*size*.025 <= width {
			break
		}
	}
	if size >= 12 && float64(len(lines))*title*1.12+size*1.12+5 <= height {
		c.trackedText(label, q.X+pad, c.opticalBaseline(q.Bottom()-pad-size*.56+3, size, 550), size, 550, -size*.038, "#22222c")
	}
	c.hit(q, act, t.Item.Name+" — "+label)
}
func (c *canvas) diskEmpty(q model.Rect, d model.DiskReport) {
	if q.H < 40 {
		return
	}
	label, sub, icon, act, btn := "Choose what to scan", "Measure a drive or a specific folder.", "hard-drive", "disk:choose", "Choose folder"
	if c.s.DiskLoading {
		label = "Measuring storage"
		sub = "Reading file and folder metadata."
		icon = "refresh-cw"
		act = "disk:cancel"
		btn = "Cancel scan"
		if c.s.DiskCancelRequested {
			label = "Finishing scan"
		}
	}
	if d.Err != "" {
		label = "Couldn't scan this location"
		sub = d.Err
		icon = "folder-open"
		btn = "Choose another folder"
	} else if !d.Finished.IsZero() && !c.s.DiskLoading {
		label = "Nothing takes up space here"
		sub = "No measurable regular files"
		if d.Allocated && d.UnknownAllocation > 0 {
			label = "Allocation unavailable"
			sub = fmt.Sprintf("%d files could not be measured", d.UnknownAllocation)
			if d.UnknownAllocation == 1 {
				sub = "One file could not be measured"
			}
			act, btn = "disk:scan", "Retry scan"
		} else if d.Allocated && d.Files > 0 {
			label = "No allocated bytes measured"
			sub = "Files may be empty or share existing storage."
		}
		icon = "folder-open"
		if !(d.Allocated && d.UnknownAllocation > 0) {
			act = "disk:choose"
			btn = "Choose folder"
		}
	}
	cx, cy := q.X+q.W/2, q.Y+q.H/2
	if q.W >= 350 {
		contentW := min(q.W-30, 440.)
		px := cx - contentW/2
		c.icon(icon, px+4, cy-25, 45, c.p.Active)
		tx := px + 65
		c.opticalText(c.ellipsis(label, contentW-73, 18, 640), tx, cy-12, 18, 640, c.p.Ink)
		c.opticalText(c.ellipsis(sub, contentW-73, 13, 400), tx, cy+12, 13, 400, c.p.Sub)
		c.bloomAction(model.Rect{X: tx, Y: cy + 32, W: min(contentW-65, 176.), H: 36}, act, btn, "", c.p.Active, c.p.Paper)
	} else {
		c.icon(icon, cx-19, cy-66, 38, c.p.Active)
		c.opticalCentered(c.ellipsis(label, q.W-12, 17, 640), cx, cy-11, 17, 640, c.p.Ink)
		c.opticalCentered(c.ellipsis(sub, q.W-16, 12, 400), cx, cy+14, 12, 400, c.p.Sub)
		width := min(q.W-16, 180.)
		c.bloomAction(model.Rect{X: cx - width/2, Y: cy + 35, W: width, H: 36}, act, btn, "", c.p.Active, c.p.Paper)
	}

}
func (c *canvas) diskList(q model.Rect, d model.DiskReport) {
	if q.H < 100 {
		return
	}
	compact := q.H < 250
	margin := 21.
	if compact {
		margin = 14
	}
	x, y, w := q.X+margin, q.Y+margin, q.W-margin*2
	rows := d.Visible(c.s.DiskQuery, c.s.DiskByName, c.s.DiskReverse)
	title := "Contents"
	if c.s.DiskQuery != "" {
		title = "Search results"
	}
	if c.s.DiskSelected != "" {
		title = "Details"
	}
	c.trackedText(title, x, c.opticalBaseline(y+11, 18, 640), 18, 640, -.6, c.p.Ink)
	if c.s.DiskLoading {
		title := "Scanning"
		if c.s.DiskCancelRequested {
			title = "Stopping scan"
		}
		c.rr(x, y+34, w, min(90, q.Bottom()-y-48), 15, c.p.Soft)
		c.opticalText(title, x+12, y+50, 13, 630, c.p.Ink)
		c.rightText(fmt.Sprintf("%d skipped", d.Skipped), x+w-12, c.opticalBaseline(y+50, 12, 400), 12, 400, c.p.Sub)
		c.opticalText(fmt.Sprintf("%d files", d.Files), x+12, y+75, 12, 400, c.p.Sub)
		c.rightText(fmt.Sprintf("%d folders", d.Dirs), x+w-12, c.opticalBaseline(y+75, 12, 400), 12, 400, c.p.Sub)
		return
	}
	if c.s.DiskSelected == "" {
		count := fmt.Sprintf("%d items", len(rows))
		if len(rows) == 1 {
			count = "1 item"
		}
		c.rightText(count, q.Right()-margin, c.opticalBaseline(y+11, 12, 400), 12, 400, c.p.Sub)
	}
	if compact {
		y += 27
	} else {
		y += 39
	}
	if sel := c.s.DiskSelected; sel != "" {
		candidates := d.Items
		if len(d.Nodes) > 0 {
			candidates = d.Nodes
		}
		for _, v := range candidates {
			if v.Path == sel {
				if compact {
					val := diskFormat(v.Bytes)
					if v.UnknownAllocation > 0 {
						val = "Unknown"
					} else if v.SharedLinks > 0 {
						val = "Counted elsewhere"
					}
					c.opticalText(c.ellipsis(v.Name, w*.58, 15, 630), x+6, y+10, 15, 630, c.p.Ink)
					c.rightText(val, x+w-6, c.opticalBaseline(y+10, 13, 630), 13, 630, c.p.Ink)
					if d.Allocated {
						c.opticalText("Logical size", x+6, y+33, 12, 400, c.p.Sub)
						c.rightText(diskFormat(v.LogicalBytes), x+w-6, c.opticalBaseline(y+33, 12, 400), 12, 400, c.p.Sub)
					}
					c.bloomAction(model.Rect{X: x + 6, Y: y + 48, W: min(w-12, 180.), H: 31}, "disk:clear-detail", "Back to contents", "arrow-left", c.p.Soft, c.p.Ink)
					return
				}
				c.opticalText(c.ellipsis(v.Name, w-12, 18, 630), x+6, y+20, 18, 630, c.p.Ink)
				y += 45
				label := "Logical size"
				if d.Allocated {
					label = "Allocated bytes"
				}
				value := diskFormat(v.Bytes)
				if d.Allocated && v.UnknownAllocation > 0 && v.Bytes == 0 {
					value = "Unknown"
				}
				if d.Allocated && v.SharedLinks > 0 && v.Bytes == 0 {
					value = "Counted elsewhere"
				}
				c.rr(x, y, w, 58, 16, c.p.Soft)
				c.opticalText(label, x+14, y+17, 12, 400, c.p.Sub)
				c.opticalText(c.ellipsis(value, w-28, 19, 630), x+14, y+40, 19, 630, c.p.Ink)
				y += 70
				if d.Allocated {
					c.opticalText("Logical size", x+6, y+14, 12, 400, c.p.Sub)
					c.rightText(diskFormat(v.LogicalBytes), x+w-6, c.opticalBaseline(y+14, 13, 620), 13, 620, c.p.Ink)
					y += 35
				}
				if v.UnknownAllocation == 0 && v.SharedLinks == 0 {
					c.opticalText("Share of measured files", x+6, y+12, 12, 400, c.p.Sub)
					c.rightText(fmt.Sprintf("%.1f%%", diskPct(v.Bytes, d.Bytes)), x+w-6, c.opticalBaseline(y+12, 13, 630), 13, 630, c.p.Ink)
					c.rr(x+6, y+29, w-12, 10, 5, c.p.Soft)
					c.rr(x+6, y+29, (w-12)*diskPct(v.Bytes, d.Bytes)/100, 10, 5, c.p.Active)
				} else if v.UnknownAllocation > 0 {
					c.opticalText("Allocation could not be measured.", x+6, y+15, 12, 400, c.p.Sub)
				} else {
					c.opticalText("Hard link to allocation counted elsewhere.", x+6, y+15, 12, 400, c.p.Sub)
				}
				c.bloomAction(model.Rect{X: x + 6, Y: y + 53, W: w - 12, H: 38}, "disk:clear-detail", "Back to contents", "arrow-left", c.p.Soft, c.p.Ink)

				return
			}
		}
	}
	c.opticalText("Name", x+5, y+20, 12, 400, c.p.Sub)
	sizeHeader := "Size"
	if d.Allocated {
		sizeHeader = "Allocated"
	}
	c.rightText(sizeHeader, q.Right()-47, c.opticalBaseline(y+20, 12, 400), 12, 400, c.p.Sub)
	if c.s.DiskByName {
		c.icon(map[bool]string{true: "arrow-down", false: "arrow-up"}[c.s.DiskReverse], x+42, y+12, 15, c.p.Sub)
	} else {
		c.icon(map[bool]string{true: "arrow-up", false: "arrow-down"}[c.s.DiskReverse], q.Right()-40, y+12, 15, c.p.Sub)
	}
	c.hit(model.Rect{X: x, Y: y, W: w * .6, H: 39}, "disk:name", "Sort by name")
	c.hit(model.Rect{X: x + w*.6, Y: y, W: w * .4, H: 39}, "disk:size", "Sort by size")
	rowH := 58.
	if compact {
		y += 33
		rowH = 36
	} else {
		y += 49
	}
	footer := q.Bottom() - 54
	if compact {
		footer = q.Bottom() - 32
	}
	cap := max(0, int((footer-y)/rowH))
	limit := max(0, len(rows)-cap)
	start := min(max(0, c.s.DiskScroll), limit)
	c.scrolls = append(c.scrolls, ScrollRegion{model.Rect{X: x, Y: y, W: w, H: max(0, footer-y)}, "@disk", limit})
	if len(rows) == 0 && c.s.DiskQuery != "" {
		c.opticalText("No matching files or folders", x+8, y+27, 13, 400, c.p.Sub)
		c.bloomAction(model.Rect{X: x + 8, Y: y + 46, W: 140, H: 36}, "disk:clear", "Clear search", "x", c.p.Soft, c.p.Ink)
	}
	colors := map[string]string{}
	for i, v := range d.Items {
		colors[v.Path] = diskColors[i%8]
	}
	for i := start; i < min(len(rows), start+cap); i++ {
		v := rows[i]
		yy := y + float64(i-start)*rowH
		act := "disk:go:" + v.Path
		if c.s.Hover == act {
			c.rr(x, yy, w, rowH-2, 14, c.p.Soft)
		}
		val := diskFormat(v.Bytes)
		if d.Allocated && v.Bytes == 0 && v.UnknownAllocation > 0 {
			val = "Unknown"
		} else if d.Allocated && v.Bytes == 0 && v.SharedLinks > 0 {
			val = "Shared link"
		}
		vw := max(80, c.measure(val, 13, 620)+12)
		nw := max(20, w-vw-18)
		rowCy := 17.
		if compact {
			rowCy = 11
		}
		c.opticalText(c.ellipsis(v.Name, nw, 14, 400), x+8, yy+rowCy, 14, 400, c.p.Ink)
		c.rightText(val, x+w-8, c.opticalBaseline(yy+rowCy, 13, 620), 13, 620, c.p.Ink)
		p := diskPct(v.Bytes, d.Bytes)
		barY := yy + 32
		if compact {
			barY = yy + 24
		}
		if compact {
			if v.UnknownAllocation > 0 {
				c.rightText("Partial", x+w-8, c.opticalBaseline(yy+25, 10, 400), 10, 400, c.p.Sub)
			}
		} else if v.UnknownAllocation > 0 {
			c.rightText("Partial", x+w-8, c.opticalBaseline(yy+33, 12, 400), 12, 400, c.p.Sub)
		} else if v.SharedLinks == 0 || v.Bytes > 0 {
			c.rightText(fmt.Sprintf("%.1f%%", p), x+w-8, c.opticalBaseline(yy+33, 12, 400), 12, 400, c.p.Sub)
		}
		col := colors[v.Path]
		if col == "" {
			col = c.p.Active
		}
		c.rr(x+8, barY, nw, 5, 3, c.p.Soft)
		if p > 0 {
			c.rr(x+8, barY, max(2, nw*p/100), 5, 3, col)
		}
		c.hit(model.Rect{X: x, Y: yy, W: w, H: rowH - 2}, act, v.Name)
	}
	c.line(x, footer+1, x+w, footer+1, c.p.Soft)
	label, value := "Measured files", diskFormat(d.Bytes)
	if d.Capacity > 0 {
		label, value = "Drive capacity", diskFormat(d.Capacity)
	}
	footerCy := footer + 24
	if compact {
		footerCy = footer + 15
	}
	c.opticalText(label, x, footerCy, 12, 400, c.p.Sub)
	c.rightText(value, x+w, c.opticalBaseline(footerCy, 14, 620), 14, 620, c.p.Ink)
}
