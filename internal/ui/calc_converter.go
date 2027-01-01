package ui

import (
	"strings"

	"github.com/ryandaaa/wingo/internal/model"
)

func (c *canvas) calcConverter(r model.Rect, p calcColors) {
	s := c.s
	u := s.CalcUnits
	cat := s.CalcUnitCategory()
	from, to := max(0, min(len(cat.Units)-1, u.From)), max(0, min(len(cat.Units)-1, u.To))
	c.rr(r.X, r.Y, r.W, r.H, 21, p.paper)
	inset := 13.
	if r.W < 600 {
		inset = 9
	}
	x, y, w, h := r.X+inset, r.Y+inset, r.W-2*inset, r.H-2*inset
	if w < 70 || h < 80 {
		return
	}
	catH := 34.
	catW := min(w, max(148., c.measure(cat.Name, 14, 500)+48))
	category := model.Rect{X: x, Y: y, W: catW, H: catH}
	c.calcUnitPicker(category, cat.Name, "calc:unit:menu:category", p.soft, p.ink)
	top := y + catH + 8
	remaining := h - catH - 8
	cardH := min(132., max(76., remaining*.38))
	if remaining-cardH < 86 {
		cardH = max(50., remaining-86)
	}
	gap := min(48., max(28., w*.12))
	cardW := (w - gap) / 2
	left := model.Rect{X: x, Y: top, W: cardW, H: cardH}
	right := model.Rect{X: left.Right() + gap, Y: top, W: cardW, H: cardH}
	c.rr(left.X, left.Y, left.W, left.H, 21, p.display)
	c.rr(right.X, right.Y, right.W, right.H, 21, p.soft)
	pad := min(15., max(7., cardW*.07))
	unitH := min(31., max(22., cardH*.30))
	titleFrom := cat.Units[from].Name + " (" + cat.Units[from].Symbol + ")"
	titleTo := cat.Units[to].Name + " (" + cat.Units[to].Symbol + ")"
	labelPad := max(0., pad-8)
	c.calcUnitPicker(model.Rect{X: left.X + labelPad, Y: left.Y + 6, W: left.W - 2*labelPad, H: unitH}, titleFrom, "calc:unit:menu:from", p.display, p.displayInk)
	c.calcUnitPicker(model.Rect{X: right.X + labelPad, Y: right.Y + 6, W: right.W - 2*labelPad, H: unitH}, titleTo, "calc:unit:menu:to", p.soft, p.ink)
	size := min(36., max(16., min(cardH*.32, cardW*.21)))
	cy := top + cardH*.71
	input := u.Input
	if input == "" {
		input = " "
	}
	base := c.opticalBaseline(cy, size, 400)
	c.editText(input, left.X+pad, base, left.W-2*pad, size, p.displayInk, blendColor(p.display, p.accent, .28), s.Focus == "calc-unit")
	c.hit(model.Rect{X: left.X + pad, Y: left.Y + unitH + 8, W: left.W - 2*pad, H: max(1., left.H-unitH-12)}, "focus:calc-unit", "Conversion input")
	result, e := s.CalcUnitResult()
	resultSize := size
	ink := p.ink
	if e != nil {
		result = "—"
		if strings.TrimSpace(u.Input) != "" {
			result = e.Error()
			resultSize = min(16., size)
			ink = p.sub
		}
	}
	limit := right.W - 2*pad
	if width := c.measure(result, resultSize, 620); width > limit && width > 0 {
		resultSize = max(11., resultSize*(limit/width)*.97)
	}
	c.opticalText(c.ellipsis(result, limit, resultSize, 620), right.X+pad, cy, resultSize, 620, ink)
	swapW := min(gap-4, 36.)
	swap := model.Rect{X: left.Right() + (gap-swapW)/2, Y: top + (cardH-swapW)/2, W: swapW, H: swapW}
	finish := c.beginPress(swap, "calc:unit:swap")
	c.rr(swap.X, swap.Y, swap.W, swap.H, swap.W/2, p.key)
	iw := min(15., swapW*.40)
	c.icon("arrow-right", swap.X+(swap.W-iw)/2, swap.Y+swap.H*.19, iw, p.ink)
	c.icon("arrow-left", swap.X+(swap.W-iw)/2, swap.Y+swap.H*.43, iw, p.ink)
	finish()
	c.hit(swap, "calc:unit:swap", "Swap units")
	keyY := top + cardH + 9
	kh := (r.Bottom() - inset - keyY - 15) / 4
	if kh < 10 {
		return
	}
	kw := (w - 15) / 4
	keys := [][2]string{{"7", "7"}, {"8", "8"}, {"9", "9"}, {"AC", "ac"}, {"4", "4"}, {"5", "5"}, {"6", "6"}, {"", "back"}, {"1", "1"}, {"2", "2"}, {"3", "3"}, {"±", "sign"}, {"0", "0"}, {".", "."}, {"Copy", "copy"}}
	for i, k := range keys {
		col, row, span := i%4, i/4, 1
		if i == 12 {
			col = 0
			row = 3
			span = 2
		} else if i == 13 {
			col = 2
			row = 3
		} else if i == 14 {
			col = 3
			row = 3
		}
		q := model.Rect{X: x + float64(col)*(kw+5), Y: keyY + float64(row)*(kh+5), W: float64(span)*kw + float64(span-1)*5, H: kh}
		act := "calc:unit:key:" + k[1]
		enabled := true
		if k[1] == "copy" {
			act = "calc:copy"
			enabled = e == nil
		}
		finish := c.beginPress(q, act)
		fill, ink := p.key, p.ink
		if col == 3 {
			fill = p.op
		}
		if k[1] == "copy" {
			if enabled {
				fill, ink = p.accent, p.on
			} else {
				fill, ink = p.soft, p.sub
			}
		}
		c.rr(q.X, q.Y, q.W, q.H, min(16., kh*.32), blendColor(fill, ink, .1*c.hoverLevel(act)))
		if k[1] == "back" {
			is := min(21., kh*.55)
			c.icon("delete", q.X+(q.W-is)/2, q.Y+(q.H-is)/2, is, ink)
		} else {
			fs := min(24., max(10., kh*.48))
			if k[1] == "copy" || k[1] == "ac" {
				fs = min(fs, 17)
			}
			c.opticalCentered(c.ellipsis(k[0], q.W-6, fs, 490), q.X+q.W/2, q.Y+q.H/2, fs, 490, ink)
		}
		finish()
		if enabled {
			c.hit(q, act, k[0])
		}
	}
}
func (c *canvas) calcUnitPicker(q model.Rect, label, action, fill, ink string) {
	finish := c.beginPress(q, action)
	c.rr(q.X, q.Y, q.W, q.H, min(12., q.H/2), blendColor(fill, ink, .08*c.hoverLevel(action)))
	is := min(15., q.H*.47)
	c.opticalText(c.ellipsis(label, max(12., q.W-is-20), 13, 500), q.X+8, q.Y+q.H/2, 13, 500, ink)
	c.icon("chevron-down", q.Right()-8-is, q.Y+(q.H-is)/2, is, ink)
	finish()
	c.hit(q, action, label)
}
