package ui

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/ryandaaa/wingo/internal/model"
)

func groupedBinary(v string) string {
	var b strings.Builder
	for i, r := range v {
		if i > 0 && (len(v)-i)%4 == 0 {
			b.WriteByte(' ')
		}
		b.WriteRune(r)
	}
	return b.String()
}
func (c *canvas) calcProgrammer(r model.Rect, p calcColors) {
	s := c.s
	state := s.CalcProg
	c.rr(r.X, r.Y, r.W, r.H, 21, p.paper)
	pad := 13.
	if r.W < 620 {
		pad = 9
	}
	x, y, w, h := r.X+pad, r.Y+pad, r.W-2*pad, r.H-2*pad
	if w < 90 || h < 125 {
		return
	}
	displayH := min(142., max(76., h*.25))
	baseH := min(54., max(35., h*.105))
	wordH := min(36., max(26., h*.07))
	if h-displayH-baseH-wordH < 80 {
		displayH = max(58., h-baseH-wordH-80)
	}
	display := model.Rect{X: x, Y: y, W: w, H: displayH}
	c.rr(display.X, display.Y, display.W, display.H, 21, p.display)
	copyRect := model.Rect{X: display.Right() - 38, Y: y + 7, W: 30, H: 28}
	value, e := s.ProgrammerValue()
	expr := state.Input
	if expr == "" {
		expr = " "
	}
	c.editText(expr, x+12, c.opticalBaseline(y+21, 16, 400), max(20., w-58), 16, p.displayInk, blendColor(p.display, p.accent, .30), s.Focus == "calc-programmer")
	c.hit(model.Rect{X: x + 6, Y: y + 4, W: max(5., w-48), H: 34}, "focus:calc-programmer", "Programmer expression")
	if e == nil {
		finish := c.beginPress(copyRect, "calc:copy")
		c.icon("copy", copyRect.X+7, copyRect.Y+6, 16, p.displayInk)
		finish()
		c.hit(copyRect, "calc:copy", "Copy result")
	}
	result := "—"
	if e == nil {
		result = model.FormatProgrammer(value, state.Base)
	}
	if e != nil && strings.TrimSpace(state.Input) != "" {
		result = e.Error()
	}
	lines := []string{result}
	if e == nil && state.Base == 2 && len(result) > 32 {
		split := len(result) - 32
		lines = []string{groupedBinary(result[:split]), groupedBinary(result[split:])}
	}
	for i, line := range lines {
		cy := display.Y + display.H*.72
		fs := min(36., max(14., display.H*.32))
		if e != nil {
			fs = min(fs, 17)
		}
		if len(lines) > 1 {
			cy = display.Y + display.H*(.55+.27*float64(i))
			fs = min(fs, 20)
		}
		if tw := c.measure(line, fs, 620); tw > w-24 && tw > 0 {
			fs = max(10., fs*(w-24)/tw*.97)
		}
		c.rightText(c.ellipsis(line, w-24, fs, 620), display.Right()-12, c.opticalBaseline(cy, fs, 620), fs, 620, p.displayInk)
	}
	y = display.Bottom() + 7
	bases := []struct {
		label string
		value int
	}{{"HEX", 16}, {"DEC unsigned", 10}, {"OCT", 8}, {"BIN", 2}}
	bw := (w - 12) / 4
	for i, b := range bases {
		q := model.Rect{X: x + float64(i)*(bw+4), Y: y, W: bw, H: baseH}
		action := "calc:prog:base:" + strconv.Itoa(b.value)
		finish := c.beginPress(q, action)
		fill, ink := p.soft, p.ink
		if state.Base == b.value {
			fill, ink = p.accent, p.on
		}
		c.rr(q.X, q.Y, q.W, q.H, 12, fill)
		c.opticalCentered(c.ellipsis(b.label, q.W-10, 12, 550), q.X+q.W/2, q.Y+baseH*.30, 12, 550, ink)
		txt := "—"
		if e == nil {
			txt = model.FormatProgrammer(value, b.value)
		}
		c.opticalCentered(c.ellipsis(txt, q.W-12, 12, 400), q.X+q.W/2, q.Y+baseH*.71, 12, 400, ink)
		finish()
		c.hit(q, action, b.label)
	}
	y += baseH + 6
	rightW := min(108., max(64., w*.19))
	ww := (w - rightW - 5*4) / 4
	for i, bits := range []int{8, 16, 32, 64} {
		q := model.Rect{X: x + float64(i)*(ww+4), Y: y, W: ww, H: wordH}
		act := "calc:prog:bits:" + strconv.Itoa(bits)
		finish := c.beginPress(q, act)
		fill, ink := p.soft, p.ink
		if state.Bits == bits {
			fill, ink = p.accent, p.on
		}
		c.rr(q.X, q.Y, q.W, q.H, 11, fill)
		label := fmt.Sprintf("%d-bit", bits)
		c.opticalCentered(c.ellipsis(label, q.W-6, 12, 500), q.X+q.W/2, q.Y+q.H/2, 12, 500, ink)
		finish()
		c.hit(q, act, label)
	}
	buttonW := (rightW - 4) / 2
	clear := model.Rect{X: x + w - rightW, Y: y, W: buttonW, H: wordH}
	c.bloomAction(clear, "calc:prog:key:ac", "AC", "", p.fn, p.ink)
	back := model.Rect{X: clear.Right() + 4, Y: y, W: buttonW, H: wordH}
	c.bloomAction(back, "calc:prog:key:back", "", "delete", p.fn, p.ink)
	y += wordH + 7
	kh := (r.Bottom() - pad - y - 16) / 5
	kw := (w - 20) / 6
	if kh < 9 || kw < 9 {
		return
	}
	keys := [][2]string{
		{"A", "A"}, {"B", "B"}, {"C", "C"}, {"D", "D"}, {"E", "E"}, {"F", "F"},
		{"7", "7"}, {"8", "8"}, {"9", "9"}, {"AND", "&"}, {"OR", "|"}, {"XOR", "^"},
		{"4", "4"}, {"5", "5"}, {"6", "6"}, {"NOT", "not"}, {"<<", "<<"}, {">>", ">>"},
		{"1", "1"}, {"2", "2"}, {"3", "3"}, {"+", "+"}, {"−", "-"}, {"×", "*"},
		{"0", "0"}, {"(", "("}, {")", ")"}, {"÷", "/"}, {"MOD", "%"}, {"=", "eq"},
	}
	for i, k := range keys {
		q := model.Rect{X: x + float64(i%6)*(kw+4), Y: y + float64(i/6)*(kh+4), W: kw, H: kh}
		act := "calc:prog:key:" + k[1]
		enabled := true
		if len(k[1]) == 1 {
			ch := k[1][0]
			var d int = -1
			if ch >= '0' && ch <= '9' {
				d = int(ch - '0')
			} else if ch >= 'A' && ch <= 'F' {
				d = int(ch-'A') + 10
			}
			if d >= state.Base {
				enabled = false
			}
		}
		fill, ink := p.key, p.ink
		if i < 6 || i%6 >= 3 {
			fill = p.op
		}
		if k[1] == "eq" {
			fill, ink = p.accent, p.on
		}
		if !enabled {
			fill, ink = blendColor(p.paper, p.key, .50), blendColor(p.paper, p.sub, .52)
		}
		finish := c.beginPress(q, act)
		if enabled {
			fill = blendColor(fill, ink, .08*c.hoverLevel(act))
		}
		c.rr(q.X, q.Y, q.W, q.H, min(14., kh*.28), fill)
		fs := min(21., max(9., kh*.42))
		if k[0] == "AND" || k[0] == "OR" || k[0] == "XOR" || k[0] == "NOT" || k[0] == "MOD" {
			fs = min(fs, 14)
		}
		c.opticalCentered(c.ellipsis(k[0], q.W-6, fs, 500), q.X+q.W/2, q.Y+q.H/2, fs, 500, ink)
		finish()
		if enabled {
			c.hit(q, act, k[0])
		}
	}
}
