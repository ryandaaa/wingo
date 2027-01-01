package ui

import (
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
	"strings"
	"time"
)

func clipPalette(dark bool) Palette {
	if dark {
		return Palette{Chrome: "#29292e", Paper: "#202025", Ink: "#f1f0f4", Sub: "#b0aeb9", Soft: "#34343b", Active: "#d6c2fa", Primary: "#d6c2fa", Pop: "#b8a1e9"}
	}
	return Palette{Chrome: "#eeedf2", Paper: "#faf9fc", Ink: "#28252d", Sub: "#66646f", Soft: "#e5e3eb", Active: "#e1d0fa", Primary: "#e1d0fa", Pop: "#714f9f"}
}
func (c *canvas) clipHistory() {
	r := c.windowRect()
	if !c.s.IndependentWindow() {
		w, h := min(412., r.W), min(570., r.H)
		r = model.Rect{X: r.Right() - w, Y: r.Y, W: w, H: h}
	}
	v := &c.s.ClipHistory
	old := c.p
	c.p = utilityPalette(clipPalette(c.s.Dark), c.s)
	defer func() { c.p = old }()
	on := utilityOn(map[bool]string{true: "#302343", false: "#36254e"}[c.s.Dark], c.s, c.p.Active)
	ctrl := map[bool]string{true: "#3d3c44", false: "#dedbe6"}[c.s.Dark]
	c.rr(r.X, r.Y, r.W, r.H, 27, c.p.Chrome)
	c.stroke(r.X+.5, r.Y+.5, r.W-1, r.H-1, 27, blendColor(c.p.Chrome, c.p.Ink, .08))
	c.hit(r, "noop", "Clipboard")
	x, y, w := r.X+16, r.Y+16, r.W-32
	c.trackedText("Clipboard", x, c.opticalBaseline(y+16.5, 19, 630), 19, 630, -.6, c.p.Ink)
	c.button(model.Rect{X: r.Right() - 50, Y: y, W: 33, H: 33}, "clip:close", "", "x", "")
	if v.Active {
		q := model.Rect{X: r.Right() - 151, Y: y, W: 95, H: 33}
		hasRecent := false
		for _, e := range v.Entries {
			if !e.Pinned {
				hasRecent = true
				break
			}
		}
		ink := c.p.Ink
		act := "clip:clear"
		if !hasRecent {
			ink = blendColor(ctrl, c.p.Sub, .5)
			act = "noop"
		}
		finish := c.beginPress(q, act)
		c.rr(q.X, q.Y, q.W, q.H, 18, ctrl)
		c.opticalCentered("Clear recent", q.X+q.W/2, q.Y+16.5, 12, 550, ink)
		finish()
		if hasRecent {
			c.hit(q, act, "Clear recent")
		}
	}
	if !v.Active {
		c.clipOff(model.Rect{X: x, Y: r.Y + 65, W: w, H: r.H - 81}, on)
		return
	}
	y += 45
	sr := model.Rect{X: x, Y: y, W: w, H: 43}
	c.rr(sr.X, sr.Y, sr.W, sr.H, 24, c.p.Paper)
	c.icon("search", sr.X+12, sr.Y+13, 17, c.p.Sub)
	if c.s.Focus == "clip" {
		c.editText(v.Query, sr.X+41, c.opticalBaseline(sr.Y+21.5, 13, 400), w-76, 13, c.p.Ink, c.p.Active, true)
	} else {
		q := v.Query
		if q == "" {
			q = "Search clipboard"
		}
		c.opticalText(c.ellipsis(q, w-70, 13, 400), sr.X+41, sr.Y+21.5, 13, 400, c.p.Sub)
	}
	c.hit(sr, "focus:clip", "Search clipboard")
	if v.Query != "" {
		c.button(model.Rect{X: sr.Right() - 34, Y: sr.Y + 7, W: 29, H: 29}, "clip:clear-search", "", "x", "")
	}
	y += 56
	if v.ConfirmClear {
		q := model.Rect{X: x, Y: y, W: w, H: 43}
		c.rr(q.X, q.Y, q.W, q.H, 14, c.p.Paper)
		c.opticalText("Clear unpinned items?", q.X+10, q.Y+21.5, 12, 400, c.p.Sub)
		c.bloomAction(model.Rect{X: q.Right() - 135, Y: q.Y + 6, W: 61, H: 31}, "clip:clear-confirm", "Clear", "", c.p.Active, on)
		c.bloomAction(model.Rect{X: q.Right() - 70, Y: q.Y + 6, W: 65, H: 31}, "clip:clear-cancel", "Cancel", "", c.p.Paper, c.p.Ink)
		y += 50
	}
	rows := v.Visible()
	selected, _ := v.SelectedEntry()
	bottom := r.Bottom() - 53
	limit := max(0, len(rows)-1)
	start := min(limit, max(0, v.Scroll))
	c.scrolls = append(c.scrolls, ScrollRegion{model.Rect{X: x, Y: y, W: w, H: max(1, bottom-y)}, "@clip", limit})
	if len(rows) == 0 {
		area := model.Rect{X: x, Y: y, W: w, H: bottom - y}
		c.clipEmpty(area, v.Query != "", on)
	} else {
		prevPinned := false
		for i := start; i < len(rows); i++ {
			row := rows[i]
			if i == start || row.Pinned != prevPinned {
				if i != start {
					y += 7
				}
				label := "Recent"
				if row.Pinned {
					label = "Pinned"
				}
				c.opticalText(label, x+8, y+12, 12, 560, c.p.Sub)
				y += 26
				prevPinned = row.Pinned
			}
			kind := row.Kind()
			fs, weight := 13., 400
			if kind == "path" {
				fs = 12
			}
			if kind == "code" {
				fs, weight = 12, 9001
			}
			available := w - 79
			lines := c.clipLines(row.Text, available, fs, weight)
			h := 60.
			if row.Pinned && row.Image == nil {
				h = 43
				if len(lines) > 1 {
					h = 64
				}
			} else if row.Image != nil {
				h = 79
			} else if len(lines) > 1 {
				h = 81
			}
			if y+h > bottom {
				break
			}
			q := model.Rect{X: x, Y: y, W: w, H: h}
			active := row.ID == selected.ID
			fill, ink, sub := c.p.Paper, c.p.Ink, c.p.Sub
			act := fmt.Sprintf("clip:select:%d", row.ID)
			if active {
				fill, ink, sub = c.p.Active, on, blendColor(on, c.p.Active, .28)
			} else if c.s.Hover == act {
				fill = c.p.Soft
			}
			first := i == 0 || rows[i-1].Pinned != row.Pinned
			last := i == len(rows)-1 || rows[i+1].Pinned != row.Pinned
			if active || first && last {
				c.rr(q.X, q.Y, q.W, q.H, 17, fill)
			} else if first {
				c.roundCorners(q, 18, 18, 9, 9, fill)
			} else if last {
				c.roundCorners(q, 9, 9, 18, 18, fill)
			} else {
				c.rr(q.X, q.Y, q.W, q.H, 9, fill)
			}
			if row.Image != nil {
				thumb := model.Rect{X: q.X + 10, Y: q.Y + 9, W: 107, H: 61}
				c.rr(thumb.X, thumb.Y, thumb.W, thumb.H, 9, "#16161b")
				c.drawThumbnail(row.Image, model.Rect{X: thumb.X + 2, Y: thumb.Y + 2, W: thumb.W - 4, H: thumb.H - 4})
				c.opticalText("Screenshot", thumb.Right()+11, q.Y+29, 13, 520, ink)
				b := row.Image.Bounds()
				c.opticalText(fmt.Sprintf("%d × %d px", b.Dx(), b.Dy()), thumb.Right()+11, q.Y+51, 11, 400, sub)
			} else {
				yy := q.Y + 21
				if row.Pinned && len(lines) == 1 {
					yy = q.Y + q.H/2
				}
				for j, t := range lines {
					c.opticalText(t, q.X+13, yy+float64(j)*19, fs, weight, ink)
				}
				if !row.Pinned {
					c.opticalText(clipAge(c.s.Now, row.When), q.X+13, q.Bottom()-17, 11, 400, sub)
				}
			}
			c.hit(q, act, "Select clipboard entry")
			pinColor := sub
			if row.Pinned {
				pinColor = c.p.Pop
				if active {
					pinColor = ink
				}
			}
			for j, a := range []struct{ act, icon, col string }{{fmt.Sprintf("clip:pin:%d", row.ID), "pin", pinColor}, {fmt.Sprintf("clip:remove:%d", row.ID), "x", sub}} {
				bq := model.Rect{X: q.Right() - 65 + float64(j)*30, Y: q.Y + (q.H-29)/2, W: 29, H: 29}
				finish := c.beginPress(bq, a.act)
				if c.s.Hover == a.act {
					c.rr(bq.X, bq.Y, bq.W, bq.H, 10, blendColor(fill, ink, .09))
				}
				c.icon(a.icon, bq.X+7, bq.Y+7, 15, a.col)
				finish()
				c.hit(bq, a.act, a.icon)
			}
			y += h + 4
		}
	}
	fy := r.Bottom() - 45
	cy := fy + 16.5
	status := fmt.Sprintf("%d items", len(rows))
	if c.s.Status != "" {
		status = c.s.Status
	}
	c.opticalText(c.ellipsis(status, max(36, w-203), 11, 400), x, cy, 11, 400, c.p.Sub)
	right := r.Right() - 16
	label := "Copy"
	icon := "copy"
	if v.PasteTarget {
		label, icon = "Paste", "corner-up-left"
	}
	pq := model.Rect{X: right - 79, Y: fy, W: 79, H: 33}
	finishPaste := c.beginPress(pq, "clip:paste")
	fill, ink := c.p.Active, on
	if selected.ID == 0 {
		fill, ink = c.p.Soft, c.p.Sub
	}
	c.rr(pq.X, pq.Y, pq.W, pq.H, 17, fill)
	tw := c.measure(label, 12, 550) + 20
	xx := pq.X + (pq.W-tw)/2
	c.icon(icon, xx, pq.Y+9.5, 14, ink)
	c.opticalText(label, xx+20, cy, 12, 550, ink)
	finishPaste()
	if selected.ID != 0 {
		c.hit(pq, "clip:paste", label)
	}
	q := model.Rect{X: pq.X - 119, Y: fy, W: 114, H: 33}
	c.rr(q.X, q.Y, q.W, q.H, 18, ctrl)
	for i, a := range []struct{ act, icon string }{{"clip:up", "arrow-up"}, {"clip:down", "arrow-down"}} {
		b := model.Rect{X: q.X + 2 + float64(i)*29, Y: q.Y + 2, W: 28, H: 29}
		finish := c.beginPress(b, a.act)
		if i == 0 {
			c.roundCorners(b, 15, 6, 6, 15, c.p.Paper)
		} else {
			c.roundCorners(b, 6, 15, 15, 6, c.p.Paper)
		}
		c.icon(a.icon, b.X+7, b.Y+7.5, 14, c.p.Sub)
		finish()
		c.hit(b, a.act, a.icon)
	}
	c.opticalText("Select", q.X+67, cy, 12, 400, c.p.Ink)
}
func clipAge(now, then time.Time) string {
	d := now.Sub(then)
	if now.IsZero() || d < time.Minute {
		return "Just now"
	}
	if d < time.Hour {
		return fmt.Sprintf("%d min ago", int(d/time.Minute))
	}
	if d < 24*time.Hour {
		return fmt.Sprintf("%d hr ago", int(d/time.Hour))
	}
	return then.Format("02 Jan")
}
func (c *canvas) clipLines(text string, w, size float64, weight int) []string {
	text = strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\t", "  ")
	var rows []string
	for _, p := range strings.Split(text, "\n") {
		if p == "" {
			rows = append(rows, "")
			continue
		}
		rem := []rune(p)
		for len(rem) > 0 {
			if len(rows) >= 2 {
				return rows
			}
			n := len(rem)
			if n > 256 {
				n = 256
			}
			for n > 1 && c.measure(string(rem[:n]), size, weight) > w {
				n--
			}
			if n < len(rem) && n > 3 {
				for j := n - 1; j > n/2; j-- {
					if rem[j] == ' ' {
						n = j + 1
						break
					}
				}
			}
			line := strings.TrimRight(string(rem[:n]), " ")
			if len(rows) == 1 && n < len(rem) {
				line = c.ellipsis(line+"…", w, size, weight)
			}
			rows = append(rows, line)
			rem = rem[n:]
		}
		if len(rows) >= 2 {
			break
		}
	}
	if len(rows) == 0 {
		return []string{""}
	}
	return rows
}
func (c *canvas) clipOff(q model.Rect, on string) {
	cx, cy := q.X+q.W/2, q.Y+q.H*.42
	c.rr(cx-38, cy-100, 76, 76, 25, c.p.Paper)
	c.icon("clipboard", cx-21, cy-83, 42, c.p.Pop)
	c.opticalCentered("Clipboard history is off", cx, cy+5, 20, 630, c.p.Ink)
	c.opticalCentered("Keep text and images in memory", cx, cy+37, 13, 400, c.p.Sub)
	c.opticalCentered("only while you choose to run a session.", cx, cy+57, 13, 400, c.p.Sub)
	c.bloomAction(model.Rect{X: cx - 87, Y: cy + 81, W: 174, H: 42}, "clip:start", "Start session", "clipboard", c.p.Active, on)
	c.opticalCentered("Closing the panel clears all items.", cx, cy+145, 12, 400, c.p.Sub)
}
func (c *canvas) clipEmpty(q model.Rect, search bool, on string) {
	cx, cy := q.X+q.W/2, q.Y+q.H*.44
	if search {
		c.rr(cx-30, cy-76, 60, 60, 20, c.p.Paper)
		c.icon("search", cx-16, cy-62, 32, c.p.Pop)
		c.opticalCentered("No matching items", cx, cy+9, 16, 570, c.p.Ink)
		c.bloomAction(model.Rect{X: cx - 78, Y: cy + 35, W: 156, H: 38}, "clip:clear-search", "Clear search", "x", c.p.Active, on)
		return
	}
	for i, k := range []string{"Ctrl", "C"} {
		w := 72.
		x := cx - 67 + float64(i)*76
		fill, ink := c.p.Paper, c.p.Ink
		if i == 1 {
			w = 56
			fill, ink = c.p.Active, on
		}
		c.rr(x, cy-73, w, 48, 10, c.p.Soft)
		c.rr(x, cy-77, w, 45, 10, fill)
		c.opticalCentered(k, x+w/2, cy-54, 22, 400, ink)
	}
	c.opticalCentered("Nothing copied yet", cx, cy+7, 16, 570, c.p.Ink)
	c.opticalCentered("Copy text or an image to get started.", cx, cy+33, 13, 400, c.p.Sub)
	c.bloomAction(model.Rect{X: cx - 94, Y: cy + 56, W: 188, H: 36}, "clip:current", "Add current clipboard", "clipboard", c.p.Soft, c.p.Ink)
}
