package ui

import "github.com/ryandaaa/wingo/internal/model"

func (c *canvas) noteFindStrip(r model.Rect) {
	w := &c.s.NoteSpace
	if r.W < 100 {
		return
	}
	c.rr(r.X, r.Y, r.W, r.H, 17, noteChip(c.s.Dark))
	btn := min(32., max(23., r.W*.105))
	right := r.Right() - 4
	for _, a := range []struct{ key, icon, label string }{{"notes:find-close", "x", "Close find"}, {"notes:find-next", "chevron-down", "Next match"}, {"notes:find-prev", "chevron-up", "Previous match"}} {
		q := model.Rect{X: right - btn, Y: r.Y + 2, W: btn, H: r.H - 4}
		c.button(q, a.key, "", a.icon, "")
		right -= btn + 2
	}
	statusW := 0.
	if r.W >= 260 && w.FindStatus != "" {
		statusW = min(82., c.measure(w.FindStatus, 11, 400)+10)
		c.rightText(c.ellipsis(w.FindStatus, statusW, 11, 400), right-4, c.opticalBaseline(r.Y+r.H/2, 11, 400), 11, 400, c.p.Sub)
	}
	input := model.Rect{X: r.X + 5, Y: r.Y + 2, W: max(15., right-statusW-r.X-8), H: r.H - 4}
	c.icon("search", input.X+8, input.Y+(input.H-15)/2, 15, c.p.Sub)
	if c.s.Focus == "notes-find" {
		if w.FindQuery == "" {
			c.opticalText(c.ellipsis("Find in note", input.W-32, 13, 400), input.X+28, input.Y+input.H/2, 13, 400, c.p.Sub)
		}
		c.editText(w.FindQuery, input.X+28, c.opticalBaseline(input.Y+input.H/2, 13, 400), max(5., input.W-32), 13, c.p.Ink, c.p.Active, true)
	} else {
		label, ink := w.FindQuery, c.p.Ink
		if label == "" {
			label = "Find in note"
			ink = c.p.Sub
		}
		c.opticalText(c.ellipsis(label, input.W-32, 13, 400), input.X+28, input.Y+input.H/2, 13, 400, ink)
	}
	c.hit(input, "focus:notes-find", "Find in note")
}
