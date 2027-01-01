package ui

import (
	"encoding/base64"
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
)

func (c *canvas) audioDetails(r model.Rect, x, y, w float64) {
	a := c.s.Devices.AudioDetails
	type entry struct {
		heading string
		device  *model.OutputDevice
		session *model.AudioSession
		master  bool
		height  float64
	}
	var rows []entry
	if a.Status != "" {
		c.txt(c.ellipsis(a.Status, w, 12, 400), x, y+13, 12, 400, c.p.Sub)
		y += 22
	}
	if len(a.Outputs) > 0 {
		rows = append(rows, entry{heading: "Output", height: 26})
		for i := range a.Outputs {
			rows = append(rows, entry{device: &a.Outputs[i], height: 36})
		}
	}
	rows = append(rows, entry{heading: "Volume", height: 26}, entry{master: true, height: 52})
	if len(a.Sessions) > 0 {
		rows = append(rows, entry{heading: "App volume", height: 26})
		for i := range a.Sessions {
			rows = append(rows, entry{session: &a.Sessions[i], height: 49})
		}
	}
	bodyH := max(1., r.Bottom()-y-49)
	// The final scroll position fits the last row(s), even with mixed row
	// heights. Keep the fixed header and Settings button outside the list.
	limit := len(rows) - 1
	tail := rows[limit].height
	for limit > 0 && tail+rows[limit-1].height <= bodyH {
		limit--
		tail += rows[limit].height
	}
	start := min(c.s.PanelScroll, limit)
	c.scrolls = append(c.scrolls, ScrollRegion{Rect: model.Rect{X: x, Y: y, W: w, H: bodyH}, Path: "@panel", Limit: limit})
	for _, row := range rows[start:] {
		if y+row.height > r.Bottom()-49 {
			break
		}
		switch {
		case row.heading != "":
			c.txt(row.heading, x, y+18, 15, 750, c.p.Ink)
		case row.device != nil:
			d := row.device
			ic := "circle"
			if d.Default {
				ic = "check"
			}
			c.icon(ic, x+5, y+8, 18, c.p.Ink)
			label, action := "Make default", "audio:default:"+base64.RawURLEncoding.EncodeToString([]byte(d.ID))
			if d.AllRolesDefault {
				label, action = "Default", "noop"
			} else if d.Default {
				label = "All roles"
			}
			if c.s.Devices.AudioChanging {
				action = "noop"
				if c.s.Devices.AudioTarget == d.ID {
					label = "Switching…"
				} else {
					label = "Wait"
				}
			}
			c.txt(c.ellipsis(d.Name, w-150, 13, 620), x+31, y+22, 13, 620, c.p.Ink)
			if action == "noop" {
				c.rightText(label, x+w-8, y+22, 12, 400, c.p.Sub)
			} else {
				c.button(model.Rect{X: x + w - 113, Y: y + 1, W: 113, H: 32}, action, label, "", c.p.Paper)
			}
		case row.master:
			c.audioSlider(x, y, w)
		case row.session != nil:
			c.sessionSlider(x, y, w, *row.session)
		}
		y += row.height
	}
	c.button(model.Rect{X: x, Y: r.Bottom() - 44, W: w, H: 34}, "system-settings:sound", "Open sound settings", "settings", c.p.Paper)
}
func (c *canvas) sessionSlider(x, y, w float64, s model.AudioSession) {
	token := base64.RawURLEncoding.EncodeToString([]byte(s.ID))
	c.txt(c.ellipsis(s.Name, w-78, 13, 620), x+36, y+14, 13, 620, c.p.Ink)
	finish := c.beginPress(model.Rect{X: x, Y: y + 12, W: 31, H: 33}, "mixmute:"+token)
	c.icon("volume-2", x, y+19, 19, c.p.Ink)
	if s.Muted {
		c.line(x+1, y+36, x+19, y+18, c.p.Primary)
	}
	finish()
	c.hit(model.Rect{X: x, Y: y + 12, W: 31, H: 33}, "mixmute:"+token, "Mute "+s.Name)
	trackX, trackW := x+36, w-84
	yy := y + 23
	c.rr(trackX, yy, trackW, 15, 7, c.p.Soft)
	f := c.s.SliderFraction("mix:"+token+":", s.Volume)
	if f > 0 {
		c.rr(trackX, yy, trackW*f, 15, 7, c.sliderFill())
	}
	c.rr(trackX+trackW*f-2, yy-5, 4, 25, 2, c.p.Ink)
	c.txt(fmt.Sprintf("%d%%", s.Volume), trackX+trackW+9, yy+12, 11, 400, c.p.Sub)
	for i := 0; i <= 100; i++ {
		c.hit(model.Rect{X: trackX + float64(i)*trackW/101, Y: yy - 5, W: trackW / 101, H: 25}, fmt.Sprintf("mix:%s:%d", token, i), "Set "+s.Name+" volume")
	}
}
