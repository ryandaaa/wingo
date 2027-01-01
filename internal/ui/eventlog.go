package ui

import (
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
	"strings"
)

func (c *canvas) eventLevelColor(e model.EventRecord) string {
	if e.Level == 1 || e.Level == 2 {
		if c.s.Dark {
			return "#ff9f9f"
		}
		return "#b33332"
	}
	if e.Level == 3 {
		if c.s.Dark {
			return "#ffc478"
		}
		return "#8c580b"
	}
	return c.p.Sub
}
func (c *canvas) eventViewer() {
	s := c.s
	d := &s.EventLog
	r := c.windowRect()
	c.appFrame(r, 26, c.p.Chrome)
	c.hit(r, "noop", "Event Viewer")
	c.previewTitleHit(r)
	if !c.s.IndependentWindow() {
		c.opticalText("Event Viewer", r.X+22, r.Y+27, 20, 650, c.p.Ink)
	}
	compact := r.W < 620
	sw := min(365., max(120., r.W-490))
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
	if s.Focus == "events" {
		c.stroke(search.X+1, search.Y+1, search.W-2, search.H-2, 18, c.p.Pop)
		c.editText(d.Query, search.X+39, c.opticalBaseline(search.Y+18.5, 13, 400), sw-50, 13, c.p.Ink, c.p.Active, true)
	} else {
		v := d.Query
		if v == "" {
			v = "Find an event"
		}
		c.opticalText(c.ellipsis(v, sw-48, 13, 400), search.X+39, search.Y+18.5, 13, 400, c.p.Sub)
	}
	c.hit(search, "focus:events", "Find an event")
	if compact {
		c.button(model.Rect{X: r.Right() - 96, Y: r.Y + 9, W: 36, H: 37}, "event:windows", "", "external-link", c.p.Soft)
	} else {
		c.bloomAction(model.Rect{X: r.Right() - 218, Y: r.Y + 9, W: 158, H: 37}, "event:windows", "Windows viewer", "external-link", c.p.Soft, c.p.Ink)
	}
	c.button(model.Rect{X: r.Right() - 54, Y: r.Y + 9, W: 36, H: 37}, "event:refresh", "", "refresh-cw", c.p.Soft)
	y := r.Y + 56
	if compact && !c.s.IndependentWindow() {
		y += 45
	}
	for i, v := range []string{"System", "Application"} {
		cw := 123.
		if compact {
			cw = min(100., (r.W-92)/5)
		}
		q := model.Rect{X: r.X + 20 + float64(i)*(cw+5), Y: y, W: cw, H: 38}
		fill := c.p.Paper
		if d.Channel == v {
			fill = c.p.Active
		}
		label := v
		if compact && v == "Warnings" {
			label = "Warn"
		}
		c.bloomAction(q, "event:"+v, label, "", fill, c.p.Ink)
	}
	for i, v := range []string{"All", "Errors", "Warnings"} {
		tw := 82.
		if compact {
			tw = min(70., (r.W-92)/5)
		}
		q := model.Rect{X: r.Right() - 20 - 3*(tw+3) + float64(i)*(tw+3), Y: y, W: tw, H: 38}
		fill := c.p.Paper
		if d.Severity == v || v == "All" && d.Severity == "" {
			fill = c.p.Active
		}
		label := v
		if compact && v == "Warnings" {
			label = "Warn"
		}
		c.bloomAction(q, "event:"+v, label, "", fill, c.p.Ink)
	}
	body := model.Rect{X: r.X + 13, Y: y + 50, W: r.W - 26, H: r.Bottom() - y - 75}
	c.rr(body.X, body.Y, body.W, body.H, 22, c.p.Paper)
	x, y, w := body.X+16, body.Y+14, body.W-32
	rows := d.Filtered()
	if d.Loading || d.Snapshot.Error != "" || d.Snapshot.Canceled && len(d.Snapshot.Events) == 0 {
		title, detail := "Reading "+d.Channel+" events", "Checking event identities and timestamps."
		count, action, label := d.Progress, "event:cancel", "Cancel"
		if d.Status == "Canceling event read" {
			title = "Canceling event read"
			detail = "Closing the current event query."
			action = ""
		}
		if d.Snapshot.Canceled && !d.Loading {
			title = "Event read canceled"
			detail = "Refresh to read the latest events."
			count = 0
			action = "event:refresh"
			label = "Refresh"
		} else if d.Snapshot.Error != "" && !d.Loading {
			title = "Event log not available"
			detail = d.Snapshot.Error
			count = 0
			action = "event:refresh"
			label = "Refresh"
		}
		c.systemWait(body, title, detail, count, "events read", action, label)
		return
	}
	c.opticalText(d.Channel+" log", x, y+15, 20, 650, c.p.Ink)
	count := fmt.Sprintf("%d events shown", len(rows))
	if d.Snapshot.Partial {
		count += " (recent only)"
	}
	c.rightText(count, x+w, c.opticalBaseline(y+15, 12, 400), 12, 400, c.p.Sub)
	y += 40
	detailH := 0.
	selected, has := d.SelectedRecord()
	if has {
		detailH = 206
	}
	endY := body.Bottom() - detailH - 12
	levelFrac := .14
	sourceFrac := .38
	if compact {
		levelFrac = .19
		sourceFrac = .33
	}
	cols := []float64{x, x + w*levelFrac, x + w*(levelFrac+sourceFrac), x + w*.66, x + w*.83}
	for i, name := range []string{"Level", "Source", "Event ID", "Date", "Time"} {
		c.opticalText(name, cols[i]+6, y+12, 12, 500, c.p.Sub)
	}
	y += 26
	if len(rows) == 0 {
		cw := min(450., body.W-32)
		cx, cy := body.X+(body.W-cw)/2, (y+endY)/2
		c.rr(cx, cy-42, cw, 84, 20, c.p.Soft)
		c.icon("search", cx+18, cy-17, 34, c.p.Sub)
		label := "No matching events"
		desc := "Try another source or severity."
		if d.Query == "" && d.Severity == "All" {
			label = "This log is empty"
			desc = "Refresh to read the latest events."
		}
		c.opticalText(c.ellipsis(label, cw-165, 15, 620), cx+64, cy-11, 15, 620, c.p.Ink)
		c.opticalText(c.ellipsis(desc, cw-165, 12, 400), cx+64, cy+12, 12, 400, c.p.Sub)
		act, button := "event:refresh", "Refresh"
		if d.Query != "" {
			act, button = "event:clear-search", "Clear search"
		} else if d.Severity != "" && d.Severity != "All" {
			act, button = "event:All", "Show all"
		}
		c.bloomAction(model.Rect{X: cx + cw - 104, Y: cy - 18, W: 93, H: 36}, act, button, "", c.p.Active, c.p.Ink)
	}
	vis := max(1, int((endY-y)/39))
	lim := max(0, len(rows)-vis)
	off := min(d.Scroll, lim)
	c.scrolls = append(c.scrolls, ScrollRegion{Rect: model.Rect{X: x, Y: y, W: w, H: max(1, endY-y)}, Path: "@events", Limit: lim})
	for i, v := range rows[off:min(len(rows), off+vis)] {
		q := model.Rect{X: x, Y: y + float64(i)*39, W: w, H: 37}
		a := "event:select:" + v.ActionID()
		if d.Selected == v.ActionID() {
			c.rr(q.X, q.Y, q.W, q.H, 11, c.p.Active)
		} else if s.Hover == a {
			c.rr(q.X, q.Y, q.W, q.H, 11, c.p.Soft)
		}
		cy := q.Y + 18.5
		level := c.eventLevelColor(v)
		icon := "info"
		if v.Level <= 2 || v.Level == 3 {
			icon = "triangle-alert"
		}
		c.icon(icon, cols[0]+6, cy-8, 16, level)
		levelName := v.LevelName()
		if compact && levelName == "Information" {
			levelName = "Info"
		}
		c.opticalText(c.ellipsis(levelName, w*levelFrac-30, 12, 550), cols[0]+28, cy, 12, 550, level)
		c.opticalText(c.ellipsis(v.Provider, w*sourceFrac-12, 13, 520), cols[1]+6, cy, 13, 520, c.p.Ink)
		c.opticalText(fmt.Sprint(v.EventID), cols[2]+6, cy, 13, 400, c.p.Ink)
		c.opticalText(c.ellipsis(v.Time.Local().Format("02 Jan 2006"), w*.17-10, 12, 400), cols[3]+6, cy, 12, 400, c.p.Sub)
		c.opticalText(c.ellipsis(v.Time.Local().Format("15:04:05"), w*.17-10, 12, 400), cols[4]+6, cy, 12, 400, c.p.Sub)
		c.hit(q, a, v.Provider)
	}
	if has {
		card := model.Rect{X: x, Y: body.Bottom() - detailH, W: w, H: detailH - 12}
		c.rr(card.X, card.Y, card.W, card.H, 18, c.p.Soft)
		c.opticalText(c.ellipsis(selected.Provider, w-64, 17, 650), card.X+14, card.Y+26, 17, 650, c.p.Ink)
		c.button(model.Rect{X: card.Right() - 38, Y: card.Y + 9, W: 30, H: 31}, "event:close-detail", "", "x", "")
		// Metadata columns: no dot separators and date/time independent.
		meta := []struct{ k, v string }{{"Event ID", fmt.Sprint(selected.EventID)}, {"Level", selected.LevelName()}, {"Date", selected.Time.Local().Format("02 Jan 2006")}, {"Time", selected.Time.Local().Format("15:04:05")}}
		for i, v := range meta {
			ww := (card.W - 28) / 4
			xx := card.X + 14 + float64(i)*ww
			c.opticalText(v.k, xx, card.Y+55, 11, 400, c.p.Sub)
			ink := c.p.Ink
			if v.k == "Level" {
				ink = c.eventLevelColor(selected)
			}
			c.opticalText(v.v, xx, card.Y+74, 13, 550, ink)
		}
		messageY := card.Y + 91
		messageW := card.W - 28
		if d.DetailLoading {
			c.opticalText("Reading the selected event message", card.X+14, messageY+14, 13, 500, c.p.Sub)
		} else {
			detail := d.Detail
			msg := detail.Message
			if msg == "" {
				msg = detail.Error
			}
			if msg == "" {
				msg = "No event message available"
			}
			for _, v := range detail.Fields {
				msg += "\n" + v.Name + ": " + v.Value
			}
			lines := c.wrapEventText(msg, messageW-8, 12)
			maxLines := max(1, int((card.Bottom()-43-messageY)/17))
			ml := max(0, len(lines)-maxLines)
			start := min(d.DetailScroll, ml)
			c.scrolls = append(c.scrolls, ScrollRegion{Rect: model.Rect{X: card.X + 13, Y: messageY, W: messageW, H: max(1, card.Bottom()-43-messageY)}, Path: "@event-detail", Limit: ml})
			for i, line := range lines[start:min(len(lines), start+maxLines)] {
				c.opticalText(line, card.X+14, messageY+8+float64(i)*17, 12, 400, c.p.Ink)
			}
			if detail.Record.Equal(selected) {
				c.bloomAction(model.Rect{X: card.Right() - 122, Y: card.Bottom() - 37, W: 108, H: 29}, "event:copy", "Copy event", "copy", c.p.Paper, c.p.Ink)
			}
		}
	}
	status := "Read-only local Windows event log"
	if d.Status != "" {
		status = d.Status
	}
	c.opticalText(c.ellipsis(status, r.W-44, 12, 400), r.X+22, r.Bottom()-12, 12, 400, c.p.Sub)
}
func (c *canvas) wrapEventText(msg string, width, size float64) []string {
	var out []string
	for _, para := range strings.Split(msg, "\n") {
		line := ""
		for _, word := range strings.Fields(para) {
			next := strings.TrimSpace(line + " " + word)
			if c.measure(next, size, 400) > width && line != "" {
				out = append(out, line)
				line = c.ellipsis(word, width, size, 400)
			} else {
				line = c.ellipsis(next, width, size, 400)
			}
			if len(out) >= 300 {
				return out
			}
		}
		if line != "" {
			out = append(out, line)
		}
	}
	return out
}
