package ui

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/ryandaaa/wingo/internal/model"
)

func mediaTime(ticks int64) string {
	sec := max(int64(0), ticks/model.MediaTicksPerSecond)
	if sec >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", sec/3600, (sec/60)%60, sec%60)
	}
	return fmt.Sprintf("%d:%02d", sec/60, sec%60)
}

func (c *canvas) quickMedia(r model.Rect) {
	m := c.s.Devices.Media
	fill, buttonFill := "#d7c6ff", "#185243"
	if c.s.Dark {
		buttonFill = "#34353a"
	}
	if c.s.EffectiveAccent() != "" && c.s.EffectiveAccent() != "#185243" {
		fill = blendColor(c.s.EffectiveAccent(), "#ffffff", .70)
		buttonFill = c.s.EffectiveAccent()
	}
	const ink = "#102f28"
	const subInk = "#465850"
	c.rr(r.X, r.Y, r.W, r.H, 25, fill)
	timeline := m.Active && m.Timeline.Valid() && r.H >= 76
	topH := r.H
	if timeline {
		topH = r.H - 27
	}
	cy := r.Y + topH/2
	c.icon("music-2", r.X+16, cy-11, 22, ink)
	type button struct {
		act, icon, label string
		primary          bool
	}
	buttons := []button{}
	action, icon, label := "play", "play", "Play"
	if m.Playing {
		action, icon, label = "pause", "pause", "Pause"
	}
	if m.Can("previous") && r.W >= 260 {
		buttons = append(buttons, button{"previous", "skip-back", "Previous track", false})
	}
	if m.Can(action) {
		buttons = append(buttons, button{action, icon, label, true})
	}
	if m.Can("next") && r.W >= 260 {
		buttons = append(buttons, button{"next", "skip-forward", "Next track", false})
	}
	primarySize := min(44., topH-8)
	if timeline {
		primarySize = 36
	}
	skipSize := min(30., primarySize)
	gap := 3.
	controlsW := 0.
	for i, b := range buttons {
		if i > 0 {
			controlsW += gap
		}
		if b.primary {
			controlsW += primarySize
		} else {
			controlsW += skipSize
		}
	}
	controlsX := r.Right() - 9 - controlsW
	title, sub := "No active media", ""
	if m.Active {
		title = m.Title
		if title == "" {
			title = "Media session"
		}
		sub = m.Artist
	}
	if m.Status != "" {
		sub = m.Status
		if !m.Active && m.Status == "Reading media session…" {
			title = "Checking media"
			sub = ""
		}
	}
	left := r.X + 49
	tw := max(20., controlsX-left-8)
	if topH >= 48 && sub != "" {
		c.opticalText(c.ellipsis(title, tw, 14, 620), left, cy-8, 14, 620, ink)
		c.opticalText(c.ellipsis(sub, tw, 12, 400), left, cy+10, 12, 400, subInk)
	} else {
		c.opticalText(c.ellipsis(title, tw, 14, 620), left, cy, 14, 620, ink)
	}
	xx := controlsX
	for _, b := range buttons {
		size := skipSize
		if b.primary {
			size = primarySize
		}
		q := model.Rect{X: xx, Y: cy - size/2, W: size, H: size}
		a := "media:" + b.act
		finish := c.beginPress(q, a)
		color := ink
		hover := c.hoverLevel(a)
		if b.primary {
			col := buttonFill
			if m.Busy {
				col = blendColor(buttonFill, fill, .42)
			} else {
				col = blendColor(buttonFill, ink, hover*.12)
			}
			c.rr(q.X, q.Y, q.W, q.H, size/2, col)
			color = "#fcfff9"
		} else if hover > 0 && !m.Busy {
			c.rr(q.X, q.Y, q.W, q.H, 12, blendColor(fill, ink, .10*hover))
		}
		if m.Busy && !b.primary {
			color = subInk
		}
		ico := 19.
		if b.primary {
			ico = 21
		}
		c.icon(b.icon, q.X+(size-ico)/2, q.Y+(size-ico)/2, ico, color)
		finish()
		if !m.Busy {
			c.hit(q, a, b.label)
		}
		xx += size + gap
	}
	if !timeline {
		return
	}
	t := m.Timeline
	position := t.PositionAt(c.s.Now, m.Playing)
	if c.s.SliderPreview.Active && c.s.SliderPreview.Prefix == "media:seek:" {
		fraction := min(1., max(0., c.s.SliderPreview.Fraction))
		seek := t.Start + int64(float64(t.End-t.Start)*fraction)
		position = max(t.MinSeek, min(t.MaxSeek, seek))
	}
	ratio := float64(position-t.Start) / float64(t.End-t.Start)
	ratio = min(1., max(0., ratio))
	timeY := r.Bottom() - 14
	elapsed, duration := mediaTime(position-t.Start), mediaTime(t.End-t.Start)
	lx, rx := r.X+16, r.Right()-16
	c.opticalText(elapsed, lx, timeY, 11, 500, subInk)
	c.rightText(duration, rx, c.opticalBaseline(timeY, 11, 500), 11, 500, subInk)
	// Keep track endpoints fixed while digits change during a drag.
	digits := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return '8'
		}
		return r
	}, duration)
	timeRoom := max(c.measure(digits, 11, 500), c.measure(duration, 11, 500))
	leftTrack := lx + timeRoom + 10
	rightTrack := rx - timeRoom - 10
	trackW := rightTrack - leftTrack
	if trackW < 20 {
		return
	}
	c.rr(leftTrack, timeY-3, trackW, 6, 3, blendColor(fill, ink, .20))
	if ratio > 0 {
		c.rr(leftTrack, timeY-3, trackW*ratio, 6, 3, buttonFill)
	}
	if m.Can("seek:0") && !m.Busy {
		c.rr(leftTrack+ratio*trackW-4, timeY-6, 8, 12, 4, buttonFill)
		// Contiguous physical hit segments share the exact visible range.
		for i := 0; i <= 100; i++ {
			start := leftTrack + trackW*math.Max(0, (float64(i)-.5)/100)
			end := leftTrack + trackW*math.Min(1, (float64(i)+.5)/100)
			c.hit(model.Rect{X: start, Y: timeY - 12, W: end - start, H: 24}, "media:seek:"+strconv.Itoa(i), "Seek "+mediaTime(int64(float64(t.End-t.Start)*float64(i)/100)))
		}
	}
}
