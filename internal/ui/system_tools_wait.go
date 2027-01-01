package ui

import (
	"github.com/ryandaaa/wingo/internal/model"
	"strconv"
)

// A quiet, horizontally composed status surface. Counts are observations,
// never estimates of progress or decoration. Title bars stay text only.
func (c *canvas) systemWait(area model.Rect, title, detail string, count int, unit, action, label string) {
	w := min(570., area.W-28)
	if w < 60 {
		return
	}
	h := 108.
	if action == "" {
		h = 92
	}
	x, y := area.X+(area.W-w)/2, area.Y+(area.H-h)/2
	c.rr(x, y, w, h, 22, c.p.Soft)
	// Actual measured count, visually distinct from explanatory copy.
	rightW := 0.
	if count > 0 {
		rightW = min(126., w*.32)
	} else if action != "" {
		rightW = min(111., w*.34)
	}
	tx := x + 19
	tw := w - 38 - rightW
	fs := 18.
	if tw < 210 {
		fs = 15
	}
	c.opticalText(c.ellipsis(title, tw, fs, 650), tx, y+31, fs, 650, c.p.Ink)
	textY := y + 58
	if count > 0 && action != "" {
		textY = y + 49
	}
	for i, line := range c.wrapEventText(detail, max(20., tw), 12) {
		if i >= 2 {
			break
		}
		c.opticalText(c.ellipsis(line, tw, 12, 400), tx, textY+float64(i)*17, 12, 400, c.p.Sub)
	}
	if count > 0 {
		c.rightText(strconv.Itoa(count), x+w-20, c.opticalBaseline(y+31, 27, 630), 27, 630, c.p.Ink)
		c.rightText(c.ellipsis(unit, rightW-10, 11, 400), x+w-20, c.opticalBaseline(textY, 11, 400), 11, 400, c.p.Sub)
	}
	if action != "" {
		bw := min(96., rightW-8)
		if bw < 58 {
			bw = 58
		}
		ay := y + 36
		if count > 0 {
			ay = y + 64
		}
		c.bloomAction(model.Rect{X: x + w - bw - 13, Y: ay, W: bw, H: 32}, action, c.ellipsis(label, bw-10, 12, 550), "", c.p.Paper, c.p.Ink)
	}
}
