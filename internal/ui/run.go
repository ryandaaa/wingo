package ui

import (
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
	"strings"
)

func (c *canvas) runPanel() {
	s := c.s
	h := 278. + float64(min(4, len(s.RunHistory)))*42
	if s.OverlayBrutal && len(s.RunHistory) == 0 {
		h = 222
	}
	r := c.panelRect(true, 570, h)
	c.panel(r)
	x, y, w := r.X+20, r.Y+17, r.W-40
	c.trackedText("Run", x, c.opticalBaseline(y+17, 22, 640), 22, 640, -.6, c.p.Ink)
	c.button(model.Rect{X: r.Right() - 57, Y: y, W: 36, H: 36}, "panel:Run", "", "x", "")
	y += 48
	input := model.Rect{X: x, Y: y, W: w, H: 52}
	c.rr(input.X, input.Y, input.W, input.H, 25, c.p.Paper)
	c.icon("terminal", x+15, y+15, 22, c.p.Sub)
	if s.Focus == "run" {
		c.stroke(input.X+1, input.Y+1, input.W-2, input.H-2, 25, c.p.Pop)
		c.editText(s.RunInput, x+47, c.opticalBaseline(y+26, 15, 400), w-64, 15, c.p.Ink, c.p.Active, true)
	} else {
		v := s.RunInput
		if v == "" {
			v = "Program, file, folder or address"
		}
		c.opticalText(c.ellipsis(v, w-62, 15, 400), x+47, y+26, 15, 400, c.p.Sub)
	}
	c.hit(input, "focus:run", "Run command")
	y += 62
	if s.RunStatus != "" {
		c.opticalText(c.ellipsis(s.RunStatus, w-15, 13, 400), x+5, y+14, 13, 400, c.p.Sub)
		y += 25
	} else {
		hint := "Tab completes local paths"
		if s.OverlayBrutal {
			hint = "Run explorer.exe to return to Windows."
		}
		c.opticalText(hint, x+5, y+13, 12, 400, c.p.Sub)
		y += 25
	}
	runW := 105.
	adminW := 190.
	on, fill := c.p.Ink, c.p.Active
	if s.Dark {
		on, fill = c.p.Paper, c.p.Pop
	}
	c.bloomAction(model.Rect{X: x + w - runW, Y: y, W: runW, H: 39}, "run:execute", "Run", "play", fill, on)
	if !(s.OverlayBrutal && strings.EqualFold(strings.TrimSpace(s.RunInput), "explorer.exe")) {
		c.bloomAction(model.Rect{X: x + w - runW - adminW - 6, Y: y, W: adminW, H: 39}, "run:admin", "Run as administrator", "shield-check", c.p.Paper, c.p.Ink)
	}

	y += 51
	if len(s.RunHistory) > 0 {
		c.opticalText("Recent commands", x+3, y+13, 14, 630, c.p.Ink)
		c.bloomAction(model.Rect{X: r.Right() - 94, Y: y - 4, W: 73, H: 31}, "run:clear", "Clear", "", c.p.Soft, c.p.Ink)
		y += 32
		for i, v := range s.RunHistory {
			if i >= 4 || y+40 > r.Bottom()-20 {
				break
			}
			q := model.Rect{X: x, Y: y, W: w, H: 39}
			finish := c.beginPress(q, "run:history:"+v)
			fill := c.p.Paper
			if s.RunCursor == i {
				fill = c.p.Soft
			}
			c.rr(q.X, q.Y, q.W, q.H, 12, fill)
			c.icon("terminal", x+12, y+10, 19, c.p.Sub)
			c.opticalText(c.ellipsis(v, w-64, 13, 9001), x+40, y+19.5, 13, 9001, c.p.Ink)
			finish()
			c.hit(q, "run:history:"+v, v)
			y += 42
		}
	} else if !s.OverlayBrutal {
		c.opticalText("Commands stay in this session only.", x+5, y+22, 12, 400, c.p.Sub)
	}
}
func (c *canvas) shortcutsPanel() {
	r := c.panelRect(true, 580, 515)
	c.panel(r)
	s := c.s
	x, y, w := r.X+20, r.Y+18, r.W-40
	c.trackedText("Keyboard shortcuts", x, c.opticalBaseline(y+18, 21, 640), 21, 640, -.6, c.p.Ink)
	label := "Enable"
	if s.ShortcutsEnabled {
		label = "Disable"
	}
	fill, ink := c.p.Active, c.p.Ink
	if s.Dark {
		fill, ink = c.p.Pop, c.p.Paper
	}
	c.bloomAction(model.Rect{X: r.Right() - 121, Y: y, W: 101, H: 36}, "shortcut:toggle", label, "keyboard", fill, ink)
	y += 48
	hint := "Only for this WinGo session."
	if s.OverlayBrutal {
		hint = "Recovery shortcuts stay active."
		if s.BrutalStartKey {
			hint = "Win opens Start. Recovery shortcuts stay active."
		}
	}
	c.opticalText(hint, x+2, y+14, 13, 400, c.p.Sub)
	y += 31
	rows := s.ShortcutBindings
	if len(rows) == 0 {
		rows = []model.ShortcutBinding{{Name: "Search", Requested: "Alt + Space"}, {Name: "Run", Requested: "Win + R"}, {Name: "Files", Requested: "Win + E"}, {Name: "Studio", Requested: "Win + I"}, {Name: "Screenshot", Requested: "Win + Shift + S"}, {Name: "Clipboard", Requested: "Win + V"}, {Name: "Task Manager", Requested: "Ctrl + Shift + Esc"}, {Name: "Emoji", Requested: "Win + ."}, {Name: "Show desktop", Requested: "Win + D"}, {Name: "Close window", Requested: "Win + Q"}}
	}
	visible := max(1, int((r.Bottom()-33-y)/45))
	limit := max(0, len(rows)-visible)
	off := min(s.ShortcutScroll, limit)
	c.scrolls = append(c.scrolls, ScrollRegion{Rect: model.Rect{X: x, Y: y, W: w, H: max(1, r.Bottom()-33-y)}, Path: "@shortcuts", Limit: limit})
	for _, v := range rows[off:] {
		if y+43 > r.Bottom()-33 {
			break
		}
		q := model.Rect{X: x, Y: y, W: w, H: 42}
		finish := c.beginPress(q, "shortcut:edit:"+v.Name)
		fill := c.p.Paper
		if s.ShortcutEdit == v.Name {
			fill = c.p.Soft
		}
		c.rr(q.X, q.Y, q.W, q.H, 14, fill)
		c.opticalText(v.Name, x+13, y+21, 14, 550, c.p.Ink)
		keys := v.Requested
		status := "Not active"
		if s.ShortcutsEnabled || (s.OverlayBrutal && v.Name == "Run") {
			if v.Registered {
				keys = v.Actual
				status = "Active"
				if v.Actual != v.Requested {
					status = "Alternate"
				}
			} else {
				status = "Conflict"
			}
		}
		_, customized := s.ShortcutOverrides[v.Name]
		canReset := customized && !(s.OverlayBrutal && (v.Name == "Run" || v.Name == "Task Manager")) && w >= 360
		reserve := 0.
		if canReset {
			reserve = 36
		}
		kw := min(w*.45, c.measure(keys, 12, 500)+20)
		kx := q.Right() - kw - 106 - reserve
		c.rr(kx, q.Y+9, kw, 24, 8, c.p.Soft)
		c.opticalCentered(c.ellipsis(keys, kw-12, 12, 500), kx+kw/2, q.Y+21, 12, 500, c.p.Ink)
		if s.ShortcutEdit == v.Name {
			status = "Recording…"
		}
		c.rightText(status, q.Right()-13-reserve, c.opticalBaseline(q.Y+21, 12, 400), 12, 400, c.p.Sub)
		finish()
		if !(s.OverlayBrutal && (v.Name == "Run" || v.Name == "Task Manager")) {
			editRect := q
			editRect.W -= reserve
			c.hit(editRect, "shortcut:edit:"+v.Name, "Record "+v.Name)
		}
		if canReset {
			c.button(model.Rect{X: q.Right() - 34, Y: q.Y + 5, W: 29, H: 32}, "shortcut:reset:"+v.Name, "", "refresh-cw", c.p.Soft)
		}
		y += 45
	}
	count := 0
	for _, v := range rows {
		if v.Registered {
			count++
		}
	}
	text := "Windows keeps its shortcuts until enabled."
	if s.ShortcutsEnabled {
		text = fmt.Sprintf("%d registered; conflicts are not overridden", count)
		if !s.NativeMode {
			text = "Design fixture (example shortcut registrations)"
		}
	}
	if s.ShortcutMessage != "" {
		text = s.ShortcutMessage
	}
	c.opticalText(c.ellipsis(text, w, 12, 400), x+2, r.Bottom()-20, 12, 400, c.p.Sub)
}
