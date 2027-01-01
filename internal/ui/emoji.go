package ui

import (
	"github.com/ryandaaa/wingo/internal/assets"
	"github.com/ryandaaa/wingo/internal/model"
	"image"
	"image/draw"
	"strconv"
	"strings"
)

func (c *canvas) emojiGlyph(id int, r model.Rect) {
	e := c.e
	catalog := model.EmojiCatalog()
	if id < 0 || id >= len(catalog) {
		return
	}
	if e.emojiAtlas == nil {
		f, err := assets.FS.Open("emoji-atlas.png")
		if err == nil {
			e.emojiAtlas, _, _ = image.Decode(f)
			f.Close()
		}
	}
	if e.emojiAtlas == nil {
		return
	}
	atlas, ok := e.emojiAtlas.(interface {
		SubImage(image.Rectangle) image.Image
	})
	if !ok {
		return
	}
	area := image.Rect((id%32)*44, (id/32)*44, (id%32+1)*44, (id/32+1)*44)
	im := atlas.SubImage(area)
	if catalog[id].Symbol {
		tinted := image.NewRGBA(image.Rect(0, 0, 44, 44))
		draw.DrawMask(tinted, tinted.Bounds(), image.NewUniform(parseHex(c.p.Ink)), image.Point{}, im, area.Min, draw.Src)
		im = tinted
	}
	c.drawThumbnail(im, r)
}
func (c *canvas) emojiPanel() {
	s := c.s
	state := &s.Emoji
	list := state.Results()
	height := 455.
	if len(list) == 0 {
		height = 330
		if state.Category > 0 || state.Category == model.EmojiAll {
			height = 370
		}
	}
	r := c.panelRect(true, 430, height)
	c.panel(r)
	x, y, w := r.X+17, r.Y+15, r.W-34
	c.opticalText("Emoji & symbols", x, y+18, 20, 650, c.p.Ink)
	c.button(model.Rect{X: r.Right() - 51, Y: y, W: 34, H: 34}, "emoji:close", "", "x", c.p.Soft)
	y += 45
	// Tabs and the search share a compact, fixed optical rhythm.
	tabs := []struct {
		label string
		cat   int
	}{{"Emoji", model.EmojiAll}, {"Symbols", model.EmojiSymbols}, {"Recent", model.EmojiRecent}}
	tw := (w - 8) / 3
	for i, v := range tabs {
		q := model.Rect{X: x + float64(i)*(tw+4), Y: y, W: tw, H: 36}
		active := state.Category == v.cat || v.cat == model.EmojiAll && state.Category > 0
		fill := c.p.Paper
		if active {
			fill = c.p.Active
		}
		c.bloomAction(q, "emoji:category:"+strconv.Itoa(v.cat), v.label, "", fill, c.p.Ink)
	}
	y += 45
	input := model.Rect{X: x, Y: y, W: w, H: 44}
	c.rr(x, y, w, 44, 22, c.p.Paper)
	c.icon("search", x+13, y+12, 20, c.p.Sub)
	if s.Focus == "emoji" {
		c.stroke(x+1, y+1, w-2, 42, 22, c.p.Pop)
		c.editText(state.Query, x+41, c.opticalBaseline(y+22, 13, 400), w-82, 13, c.p.Ink, c.p.Active, true)
	} else if state.Query != "" {
		c.opticalText(c.ellipsis(state.Query, w-82, 13, 400), x+41, y+22, 13, 400, c.p.Ink)
	}
	if state.Query == "" {
		c.opticalText("Find an emoji or symbol", x+44, y+22, 13, 400, c.p.Sub)
	}
	c.hit(input, "focus:emoji", "Search emoji")
	if state.Query != "" {
		c.button(model.Rect{X: x + w - 36, Y: y + 5, W: 34, H: 34}, "emoji:clear-search", "", "x", "")
	}
	y += 54
	catalog := model.EmojiCatalog()
	if state.Category != model.EmojiSymbols && state.Category != model.EmojiRecent {
		catW := w / 9
		for cat := 1; cat <= 9; cat++ {
			q := model.Rect{X: x + float64(cat-1)*catW, Y: y, W: catW - 3, H: 34}
			finish := c.beginPress(q, "emoji:category:"+strconv.Itoa(cat))
			if state.Category == cat {
				c.rr(q.X, q.Y, q.W, q.H, 11, c.p.Active)
			}
			choice := -1
			reps := []string{"grinning face", "waving hand", "dog face", "red apple", "automobile", "soccer ball", "light bulb", "warning", "chequered flag"}
			for id, v := range catalog {
				if !v.Symbol && v.Category == cat {
					if choice < 0 {
						choice = id
					}
					if v.Name == reps[cat-1] {
						choice = id
						break
					}
				}
			}
			if choice >= 0 {
				c.emojiGlyph(choice, model.Rect{X: q.X + (q.W-23)/2, Y: q.Y + 5, W: 23, H: 23})
			}
			finish()
			c.hit(q, "emoji:category:"+strconv.Itoa(cat), []string{"Smileys", "People", "Animals", "Food", "Travel", "Activities", "Objects", "Symbols", "Flags"}[cat-1])
		}
		y += 43
	} else if state.Category == model.EmojiRecent && len(state.Recent) > 0 {
		c.opticalText("Recently used", x+2, y+13, 13, 600, c.p.Ink)
		c.bloomAction(model.Rect{X: r.Right() - 79, Y: y - 3, W: 62, H: 30}, "emoji:clear-recent", "Clear", "", c.p.Soft, c.p.Ink)
		y += 34
	}
	footer := r.Bottom() - 55
	cols := max(1, int(w/45))
	cellW := w / float64(cols)
	cellH := 44.
	rows := max(1, int((footer-y)/cellH))
	limit := max(0, (len(list)+cols-1)/cols-rows)
	off := min(max(0, state.Scroll), limit)
	c.scrolls = append(c.scrolls, ScrollRegion{Rect: model.Rect{X: x, Y: y, W: w, H: max(1, footer-y)}, Path: "@emoji", Limit: limit})
	if len(list) == 0 {
		cy := (y + footer) / 2
		c.rr(x, y, w, max(1, footer-y-4), 16, c.p.Paper)
		c.icon("search", x+18, cy-15, 30, c.p.Sub)
		label := "No matching emoji"
		if state.Category == model.EmojiSymbols {
			label = "No matching symbols"
		}
		if state.Category == model.EmojiRecent && state.Query == "" {
			label = "No recent emoji"
		}
		c.opticalText(label, x+61, cy-6, 15, 620, c.p.Ink)
		desc := "Try another word."
		if state.Category == model.EmojiRecent && state.Query == "" {
			desc = "Selected emoji appear here."
		}
		c.opticalText(desc, x+61, cy+16, 12, 400, c.p.Sub)
	} else {
		c.rr(x, y, w, max(1, footer-y-5), 15, c.p.Paper)
		start := off * cols
		end := min(len(list), start+rows*cols)
		for j, id := range list[start:end] {
			q := model.Rect{X: x + float64(j%cols)*cellW + 2, Y: y + float64(j/cols)*cellH + 1, W: cellW - 4, H: 42}
			a := "emoji:pick:" + strconv.Itoa(id)
			finish := c.beginPress(q, a)
			if start+j == state.Cursor || s.Hover == a {
				c.rr(q.X, q.Y, q.W, q.H, 12, c.p.Active)
			}
			c.emojiGlyph(id, model.Rect{X: q.X + (q.W-32)/2, Y: q.Y + 5, W: 32, H: 32})
			finish()
			c.hit(q, a, catalog[id].Name)
		}
	}
	if len(list) == 0 {
		if state.Query != "" {
			c.bloomAction(model.Rect{X: x + w - 117, Y: r.Bottom() - 43, W: 117, H: 32}, "emoji:clear-search", "Clear search", "x", c.p.Active, c.p.Ink)
		} else {
			c.bloomAction(model.Rect{X: x + w - 124, Y: r.Bottom() - 43, W: 124, H: 32}, "emoji:category:-1", "Browse emoji", "arrow-right", c.p.Active, c.p.Ink)
		}
		return
	}
	selected := ""
	if id, ok := state.Selected(); ok && id < len(catalog) {
		selected = catalog[id].Name
	}
	if id, ok := strings.CutPrefix(s.Hover, "emoji:pick:"); ok {
		if n, e := strconv.Atoi(id); e == nil && n >= 0 && n < len(catalog) {
			selected = catalog[n].Name
		}
	}
	if selected == "" {
		selected = "Search or choose a category"
	}
	c.opticalText(c.ellipsis(selected, w-87, 13, 600), x+2, r.Bottom()-34, 13, 600, c.p.Ink)
	status := state.Status
	if status == "" {
		status = "Copy to clipboard"
		if state.CanInsert {
			status = "Insert into " + state.TargetName
		}
	}
	c.opticalText(c.ellipsis(status, w-85, 12, 400), x+2, r.Bottom()-17, 12, 400, c.p.Sub)
	if len(list) > 0 {
		c.rr(x+w-59, r.Bottom()-43, 59, 29, 14, c.p.Soft)
		c.opticalCentered("Enter", x+w-29.5, r.Bottom()-28.5, 12, 550, c.p.Ink)
	}
}
