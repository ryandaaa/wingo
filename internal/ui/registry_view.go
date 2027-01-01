package ui

import (
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
	"strings"
)

func (c *canvas) registryViewer() {
	s := c.s
	d := &s.Registry
	r := c.windowRect()
	c.appFrame(r, 26, c.p.Chrome)
	c.hit(r, "noop", "Registry Editor")
	c.previewTitleHit(r)
	if !c.s.IndependentWindow() {
		c.opticalText("Registry Editor", r.X+22, r.Y+27, 20, 650, c.p.Ink)
	}
	compact := r.W < 640
	sw := min(365., max(120., r.W-500))
	search := model.Rect{X: r.Right() - 235 - sw, Y: r.Y + 9, W: sw, H: 37}
	if compact {
		search = model.Rect{X: r.X + 20, Y: r.Y + 54, W: r.W - 40, H: 37}
		sw = search.W
	}
	if c.s.IndependentWindow() {
		right := 235.
		if compact {
			right = 108
		}
		search = model.Rect{X: r.X + 14, Y: r.Y + 9, W: max(50, r.W-right-14), H: 37}
		sw = search.W
	}
	c.rr(search.X, search.Y, search.W, search.H, 19, c.p.Paper)
	c.icon("search", search.X+12, search.Y+10, 18, c.p.Sub)
	if s.Focus == "registry-search" {
		c.stroke(search.X+1, search.Y+1, search.W-2, search.H-2, 18, c.p.Pop)
		c.editText(d.Query, search.X+39, c.opticalBaseline(search.Y+18.5, 13, 400), sw-50, 13, c.p.Ink, c.p.Active, true)
	} else {
		v := d.Query
		if v == "" {
			v = "Find a key or value"
		}
		c.opticalText(c.ellipsis(v, sw-48, 13, 400), search.X+39, search.Y+18.5, 13, 400, c.p.Sub)
	}
	c.hit(search, "focus:registry-search", "Find a key or value")
	if compact {
		c.button(model.Rect{X: r.Right() - 96, Y: r.Y + 9, W: 36, H: 37}, "registry:windows", "", "external-link", c.p.Soft)
	} else {
		c.bloomAction(model.Rect{X: r.Right() - 218, Y: r.Y + 9, W: 158, H: 37}, "registry:windows", "Windows editor", "external-link", c.p.Soft, c.p.Ink)
	}
	c.button(model.Rect{X: r.Right() - 54, Y: r.Y + 9, W: 36, H: 37}, "registry:refresh", "", "refresh-cw", c.p.Soft)
	y := r.Y + 55
	if compact && !c.s.IndependentWindow() {
		y += 45
	}
	for i, v := range []struct {
		act, ico string
		on       bool
	}{{"registry:back", "arrow-left", len(d.Back) > 0}, {"registry:forward", "arrow-right", len(d.Forward) > 0}, {"registry:up", "arrow-up", true}} {
		q := model.Rect{X: r.X + 20 + float64(i)*40, Y: y, W: 36, H: 38}
		if v.on {
			c.button(q, v.act, "", v.ico, c.p.Soft)
		} else {
			c.rr(q.X, q.Y, q.W, q.H, 18, c.p.Paper)
			c.icon(v.ico, q.X+10, q.Y+11, 16, c.p.Sub)
		}
	}
	addr := model.Rect{X: r.X + 145, Y: y, W: r.W - 165, H: 38}
	c.rr(addr.X, addr.Y, addr.W, addr.H, 19, c.p.Paper)
	c.hit(addr, "focus:registry-address", "Registry address")
	if s.Focus == "registry-address" {
		c.stroke(addr.X+1, addr.Y+1, addr.W-2, addr.H-2, 18, c.p.Pop)
		c.editText(d.Address, addr.X+13, c.opticalBaseline(addr.Y+19, 13, 400), addr.W-64, 13, c.p.Ink, c.p.Active, true)
		c.button(model.Rect{X: addr.Right() - 40, Y: addr.Y + 3, W: 35, H: 32}, "registry:go", "", "arrow-right", c.p.Soft)
	} else {
		loc, e := model.ParseRegistryLocation(d.Key)
		if e == nil {
			labels := append([]string{loc.Hive}, loc.Parts...)
			indices := make([]int, len(labels))
			fullWidth := 0.
			for i, v := range labels {
				indices[i] = i
				fullWidth += c.measure(v, 13, 500) + 32
			}
			// Keep the current key visible even on deep addresses. The omitted
			// ancestors remain reachable through the editable address.
			if fullWidth > addr.W-26 && len(labels) > 2 {
				indices = []int{0, -1, len(labels) - 1}
			}
			tx := addr.X + 13
			for j, i := range indices {
				room := addr.Right() - tx - 12
				if room < 14 {
					break
				}
				v, target, act := "…", "", "focus:registry-address"
				if i >= 0 {
					v = labels[i]
					target = loc.Hive
					if i > 0 {
						target += "\\" + strings.Join(loc.Parts[:i], "\\")
					}
					act = "registry:crumb:" + target
				}
				available := room
				if j < len(indices)-1 {
					available = max(12, room-32)
					if len(indices) == 3 && indices[1] == -1 && j == 0 {
						available = min(available, room*.32)
					}
				}
				width := min(c.measure(v, 13, 500), available)
				c.opticalText(c.ellipsis(v, width, 13, 500), tx, addr.Y+19, 13, 500, c.p.Ink)
				c.hit(model.Rect{X: tx - 3, Y: addr.Y + 3, W: width + 6, H: 32}, act, v)
				tx += width + 10
				if j < len(indices)-1 && tx+16 < addr.Right()-8 {
					c.icon("chevron-right", tx, addr.Y+12, 14, c.p.Sub)
					tx += 22
				}
			}
		}
	}
	body := model.Rect{X: r.X + 13, Y: y + 50, W: r.W - 26, H: r.Bottom() - y - 76}
	leftW := min(330., max(145., body.W*.28))
	left := model.Rect{X: body.X, Y: body.Y, W: leftW, H: body.H}
	right := model.Rect{X: left.Right() + 8, Y: body.Y, W: body.Right() - left.Right() - 8, H: body.H}
	c.rr(left.X, left.Y, left.W, left.H, 20, c.p.Paper)
	c.rr(right.X, right.Y, right.W, right.H, 20, c.p.Paper)
	// Distinct hive selector and actual subkey list. User can inspect only the chosen key.
	x, ly := left.X+13, left.Y+12
	c.opticalText("Registry hives", x, ly+12, 14, 650, c.p.Ink)
	ly += 30
	loc, _ := model.ParseRegistryLocation(d.Key)
	for _, hive := range model.RegistryHives {
		q := model.Rect{X: left.X + 6, Y: ly, W: left.W - 12, H: 32}
		fill := c.p.Paper
		if loc.Hive == hive {
			fill = c.p.Active
		} else if s.Hover == "registry:hive:"+hive {
			fill = c.p.Soft
		}
		c.rr(q.X, q.Y, q.W, q.H, 10, fill)
		c.icon("layers", q.X+10, q.Y+8, 16, c.p.Ink)
		c.opticalText(hive, q.X+35, q.Y+16, 13, 550, c.p.Ink)
		c.hit(q, "registry:hive:"+hive, hive)
		ly += 35
	}
	ly += 10
	c.opticalText("Subkeys", x, ly+12, 14, 650, c.p.Ink)
	ly += 27
	kids := d.Children()
	keyRows := max(1, int((left.Bottom()-ly-8)/33))
	keyLimit := max(0, len(kids)-keyRows)
	ko := min(d.KeyScroll, keyLimit)
	c.scrolls = append(c.scrolls, ScrollRegion{Rect: model.Rect{X: left.X, Y: ly, W: left.W, H: max(1, left.Bottom()-ly)}, Path: "@registry-keys", Limit: keyLimit})
	if d.Loading {
		c.opticalText("Reading subkeys…", x, ly+13, 12, 400, c.p.Sub)
	} else if len(kids) == 0 {
		c.opticalText("No subkeys", x, ly+13, 12, 400, c.p.Sub)
	} else {
		for i, name := range kids[ko:min(len(kids), ko+keyRows)] {
			q := model.Rect{X: left.X + 6, Y: ly + float64(i)*33, W: left.W - 12, H: 32}
			a := "registry:child:" + name
			if s.Hover == a {
				c.rr(q.X, q.Y, q.W, q.H, 10, c.p.Soft)
			}
			c.icon("folder-open", q.X+9, q.Y+8, 17, c.p.Sub)
			c.opticalText(c.ellipsis(name, q.W-55, 12, 500), q.X+34, q.Y+16, 12, 500, c.p.Ink)
			c.icon("chevron-right", q.Right()-23, q.Y+9, 14, c.p.Sub)
			c.hit(q, a, name)
		}
	}
	rx, ry, rw := right.X+16, right.Y+15, right.W-32
	if d.Loading || d.Snapshot.Error != "" {
		label, sub := "Reading registry key", d.Key
		count, action := d.Progress, ""
		if !d.Loading {
			label = "Registry key unavailable"
			sub = d.Snapshot.Error
			count = 0
			action = "registry:refresh"
		}
		c.systemWait(right, label, sub, count, "entries inspected", action, "Refresh")
		return
	}
	values := d.Values()
	c.opticalText("Values", rx, ry+15, 20, 650, c.p.Ink)
	c.rightText(fmt.Sprintf("%d values", len(values)), rx+rw, c.opticalBaseline(ry+15, 12, 400), 12, 400, c.p.Sub)
	ry += 41
	nameW := rw * .52
	kindW := rw * .30
	c.opticalText("Name", rx+9, ry+10, 12, 400, c.p.Sub)
	c.opticalText("Type", rx+nameW, ry+10, 12, 400, c.p.Sub)
	c.rightText("Size", rx+rw-8, c.opticalBaseline(ry+10, 12, 400), 12, 400, c.p.Sub)
	ry += 25
	selected, has := d.SelectedValue()
	detailH := 0.
	compactValue := false
	if has {
		detailH = 190
		compactValue = rw >= 420 && selected.Size <= 128 && !strings.ContainsAny(d.Detail.Text, "\r\n") && (selected.Kind == 1 || selected.Kind == 2 || selected.Kind == 4 || selected.Kind == 11)
		if compactValue {
			detailH = 124
		}
	}
	endY := right.Bottom() - detailH - 10
	vis := max(1, int((endY-ry)/38))
	limit := max(0, len(values)-vis)
	off := min(d.ValueScroll, limit)
	c.scrolls = append(c.scrolls, ScrollRegion{Rect: model.Rect{X: rx, Y: ry, W: rw, H: max(1, endY-ry)}, Path: "@registry-values", Limit: limit})
	if len(values) == 0 {
		area := model.Rect{X: right.X, Y: ry, W: right.W, H: max(1, endY-ry)}
		title, detail, action, label := "No values in this key", "Open a subkey to inspect its values.", "", ""
		if d.Query != "" {
			title = "No matching values"
			detail = "Try a different value name."
			action = "registry:clear-search"
			label = "Clear search"
		}
		c.systemWait(area, title, detail, 0, "", action, label)
	} else {
		for i, v := range values[off:min(len(values), off+vis)] {
			q := model.Rect{X: rx, Y: ry + float64(i)*38, W: rw, H: 36}
			a := "registry:value:" + v.ID
			if v.ID == d.Selected {
				c.rr(q.X, q.Y, q.W, q.H, 10, c.p.Active)
			} else if s.Hover == a {
				c.rr(q.X, q.Y, q.W, q.H, 10, c.p.Soft)
			}
			c.icon("file-text", q.X+9, q.Y+9, 18, c.p.Sub)
			c.opticalText(c.ellipsis(v.DisplayName(), nameW-44, 13, 520), q.X+36, q.Y+18, 13, 520, c.p.Ink)
			kind := model.RegistryTypeName(v.Kind)
			size := fmt.Sprintf("%d B", v.Size)
			if !v.Known {
				kind = "Unknown"
				size = "—"
			}
			c.opticalText(c.ellipsis(kind, kindW-9, 12, 400), q.X+nameW, q.Y+18, 12, 400, c.p.Sub)
			c.rightText(size, q.Right()-8, c.opticalBaseline(q.Y+18, 12, 400), 12, 400, c.p.Sub)
			if v.Known {
				c.hit(q, a, v.DisplayName())
			}
		}
	}
	if has {
		card := model.Rect{X: rx, Y: right.Bottom() - detailH, W: rw, H: detailH - 12}
		c.rr(card.X, card.Y, card.W, card.H, 18, c.p.Soft)
		if compactValue {
			// Scalar values deserve a compact single field, not a large
			// empty generic detail card. Keep type, size and title in one row.
			titleW := card.W - 244
			c.opticalText(c.ellipsis(selected.DisplayName(), titleW, 16, 620), card.X+14, card.Y+25, 16, 620, c.p.Ink)
			c.rightText(model.RegistryTypeName(selected.Kind), card.Right()-130, c.opticalBaseline(card.Y+25, 12, 500), 12, 500, c.p.Sub)
			c.rightText(fmt.Sprintf("%d bytes", selected.Size), card.Right()-48, c.opticalBaseline(card.Y+25, 12, 400), 12, 400, c.p.Sub)
			c.button(model.Rect{X: card.Right() - 38, Y: card.Y + 10, W: 30, H: 31}, "registry:close-detail", "", "x", "")
			field := model.Rect{X: card.X + 14, Y: card.Y + 48, W: card.W - 28, H: 48}
			c.rr(field.X, field.Y, field.W, field.H, 14, c.p.Paper)
			value := d.Detail.Text
			if value == "" {
				value = "(Empty value)"
			}
			if d.DetailLoading {
				value = "Reading the selected value…"
			}
			if d.Detail.Error != "" {
				value = d.Detail.Error
			}
			canCopy := !d.DetailLoading && d.Detail.Error == "" && d.Detail.Meta.ID == selected.ID
			available := field.W - 26
			if canCopy {
				available -= 115
			}
			c.opticalText(c.ellipsis(value, available, 13, 9001), field.X+13, field.Y+24, 13, 9001, c.p.Ink)
			if canCopy {
				c.bloomAction(model.Rect{X: field.Right() - 113, Y: field.Y + 7, W: 106, H: 34}, "registry:copy", "Copy value", "copy", c.p.Soft, c.p.Ink)
			}
		} else {
			c.opticalText(c.ellipsis(selected.DisplayName(), rw-52, 16, 620), card.X+14, card.Y+25, 16, 620, c.p.Ink)
			c.button(model.Rect{X: card.Right() - 38, Y: card.Y + 10, W: 30, H: 31}, "registry:close-detail", "", "x", "")
			c.opticalText(model.RegistryTypeName(selected.Kind), card.X+14, card.Y+50, 12, 400, c.p.Sub)
			c.rightText(fmt.Sprintf("%d bytes", selected.Size), card.Right()-14, c.opticalBaseline(card.Y+50, 12, 400), 12, 400, c.p.Sub)
			if d.DetailLoading {
				c.opticalText("Reading the selected value", card.X+14, card.Y+76, 13, 500, c.p.Ink)
			} else {
				v := d.Detail
				label := v.Text
				if v.Error != "" {
					label = v.Error
				}
				if label == "" {
					label = "(Empty value)"
				}
				lines := c.wrapEventText(label, card.W-28, 12)
				maxLines := max(1, int((card.H-106)/17))
				lim := max(0, len(lines)-maxLines)
				st := min(d.DetailScroll, lim)
				c.scrolls = append(c.scrolls, ScrollRegion{Rect: model.Rect{X: card.X + 12, Y: card.Y + 64, W: card.W - 24, H: max(1, card.H-106)}, Path: "@registry-detail", Limit: lim})
				for i, line := range lines[st:min(len(lines), st+maxLines)] {
					c.opticalText(line, card.X+14, card.Y+74+float64(i)*17, 12, 400, c.p.Ink)
				}
				if v.Truncated {
					c.opticalText("Preview limited; copy includes the value.", card.X+14, card.Bottom()-20, 11, 400, c.p.Sub)
				}
				if v.Error == "" && v.Meta.ID == selected.ID {
					c.bloomAction(model.Rect{X: card.Right() - 123, Y: card.Bottom() - 39, W: 109, H: 29}, "registry:copy", "Copy value", "copy", c.p.Paper, c.p.Ink)
				}
			}
		}
	}
	status := "Read-only; value contents read only when selected"
	if d.Snapshot.Partial {
		status = "Partial key listing"
	}
	if d.Status != "" {
		status = d.Status
	}
	c.opticalText(c.ellipsis(status, r.W-44, 12, 400), r.X+22, r.Bottom()-12, 12, 400, c.p.Sub)
}
