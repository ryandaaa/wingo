package ui

import (
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
	"path/filepath"
	"strings"
)

func NoteEditorRect(w, h float64) model.Rect {
	return model.Rect{X: 24, Y: 69, W: max(1, w-48), H: max(1, h-117)}
}

func (c *canvas) notes() {
	if c.s.NoteSpace.Active {
		c.noteWorkspace()
		return
	}
	r := c.windowRect()
	n := c.s.Note
	c.appFrame(r, 24, c.p.Chrome)
	title := "Untitled"
	if n.Path != "" {
		title = filepath.Base(n.Path)
	}
	if n.Dirty {
		title += " *"
	}
	c.txt(c.ellipsis(title, r.W-318, 17, 620), r.X+20, r.Y+28, 17, 620, c.p.Ink)
	actions := []struct {
		action, name, icon string
		w                  float64
	}{{"note:new", "New", "plus", 86}, {"note:open", "Open", "folder-open", 96}, {"note:save", "Save as", "download", 116}}
	x := r.Right() - 322
	for _, a := range actions {
		c.button(model.Rect{X: x, Y: r.Y + 8, W: a.w, H: 35}, a.action, a.name, a.icon, c.p.Paper)
		x += a.w + 4
	}
	area := NoteEditorRect(r.W, r.H)
	area.X += r.X
	area.Y += r.Y
	c.rr(area.X-8, area.Y-9, area.W+16, area.H+18, 16, c.p.Paper)
	if !c.s.NativeMode {
		lines := strings.Split(n.Text, "\n")
		for i, line := range lines {
			if float64(i)*25+20 > area.H {
				break
			}
			c.txt(c.ellipsis(line, area.W-8, 15, 400), area.X+2, area.Y+19+float64(i)*25, 15, 400, c.p.Ink)
		}
	}
	c.txt(n.Encoding+"     "+n.Newline, r.X+18, r.Bottom()-15, 12, 400, c.p.Sub)
	if c.s.Status != "" {
		c.txt(c.ellipsis(c.s.Status, r.W-260, 12, 400), r.X+154, r.Bottom()-15, 12, 400, c.p.Sub)
	}
	c.txt(fmt.Sprintf("%d characters", len([]rune(n.Text))), r.Right()-135, r.Bottom()-15, 12, 400, c.p.Sub)
}
