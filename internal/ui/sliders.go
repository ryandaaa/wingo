package ui

import (
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
	"math"
)

func (c *canvas) switchAt(x, y float64, a string, on bool) {
	c.switchControl(x, y, a, on, true)
}
func (c *canvas) switchControl(x, y float64, a string, on, enabled bool) {
	if enabled {
		defer c.beginPress(model.Rect{X: x, Y: y, W: 51, H: 29}, a)()
	}
	pos := 0.
	if on {
		pos = 1
	}
	stretch := 0.
	if c.s.Motion.Ready && !c.s.ReducedMotion {
		if a == "theme" && c.s.Motion.ThemeMoving {
			pos = c.s.Motion.ThemePosition
			stretch = math.Sin(c.s.Motion.ThemeProgress*math.Pi) * 2.2
		}
		switch a {
		case "radio:wifi":
			if v := c.s.Motion.DeviceSwitches[0]; v.Known {
				pos = v.Position
			}
		case "radio:bluetooth":
			if v := c.s.Motion.DeviceSwitches[1]; v.Known {
				pos = v.Position
			}
		case "power:toggle":
			if v := c.s.Motion.DeviceSwitches[2]; v.Known {
				pos = v.Position
			}
		case "access:narrator", "access:magnifier", "access:sticky", "access:filter":
			index := map[string]int{"access:narrator": 3, "access:magnifier": 4, "access:sticky": 5, "access:filter": 6}[a]
			if v := c.s.Motion.DeviceSwitches[index]; v.Known {
				pos = v.Position
			}
		}
	}
	col := blendColor(c.p.Soft, c.p.Primary, pos)
	if !enabled {
		col = blendColor(col, c.p.Soft, .22)
	}
	c.rr(x, y, 51, 29, 15, col)
	c.stroke(x, y, 51, 29, 15, c.p.Sub)
	cx := x + 5 + pos*21 - stretch/2
	knob := blendColor(c.p.Sub, "#fcfff9", pos)
	c.rr(cx, y+5, 19+stretch, 19, 10, knob)
	if pos > .75 {
		c.icon("check", cx+3+stretch/2, y+8, 13, c.p.Primary)
	}
	if enabled {
		c.hit(model.Rect{X: x, Y: y, W: 51, H: 29}, a, a)
	}
}
func (c *canvas) audioSlider(x, y, w float64) {
	v := c.s.SliderDisplayedValue("volume:", c.s.Devices.Volume)
	p := c.s.Devices.AudioAvailable
	ic := "volume-2"
	if c.s.Devices.Muted {
		ic = "volume-2"
	}
	finishMute := c.beginPress(model.Rect{X: x, Y: y, W: 32, H: 35}, "mute")
	c.icon(ic, x, y+8, 22, c.p.Ink)
	if c.s.Devices.Muted {
		c.line(x+1, y+29, x+22, y+8, c.p.Ink)
	}
	finishMute()
	if p {
		c.hit(model.Rect{X: x, Y: y, W: 32, H: 35}, "mute", "Mute or unmute")
	}
	trackX, trackW := x+40, w-90
	c.rr(trackX, y+10, trackW, 19, 7, c.p.Soft)
	c.rr(trackX+trackW-12, y+18, 4, 4, 2, c.p.Ink)
	if p {
		fraction := c.s.SliderFraction("volume:", v)
		if fraction > 0 {
			c.rr(trackX, y+10, trackW*fraction, 19, 7, c.sliderFill())
		}
		thumb := trackX + trackW*fraction
		c.rr(thumb-3, y+4, 6, 31, 3, c.p.Ink)
		c.txt(fmt.Sprintf("%d%%", v), trackX+trackW+12, y+25, 12, 400, c.p.Sub)
		for i := 0; i <= 100; i++ {
			xx := trackX + float64(i)*trackW/101
			c.hit(model.Rect{X: xx, Y: y + 1, W: trackW / 101, H: 38}, fmt.Sprintf("volume:%d", i), "Set output volume")
		}
	} else {
		c.txt("Audio unavailable", trackX, y+45, 12, 400, c.p.Sub)
	}
}

func (c *canvas) brightnessSlider(x, y, w float64) {
	c.icon("sun", x, y+8, 22, c.p.Ink)
	trackX, trackW := x+40, w-90
	c.rr(trackX, y+10, trackW, 19, 7, c.p.Soft)
	c.rr(trackX+trackW-12, y+18, 4, 4, 2, c.p.Ink)
	if c.s.Devices.BrightnessAvailable {
		v := c.s.SliderDisplayedValue("brightness:", c.s.Devices.Brightness)
		fraction := c.s.SliderFraction("brightness:", v)
		if fraction > 0 {
			c.rr(trackX, y+10, trackW*fraction, 19, 7, c.sliderFill())
		}
		thumb := trackX + trackW*fraction
		c.rr(thumb-3, y+4, 6, 31, 3, c.p.Ink)
		label := fmt.Sprintf("%d%%", v)
		if c.s.Devices.BrightnessUnconfirmed && !c.s.Devices.BrightnessChanging && !c.s.SliderPreview.Active {
			label = "~" + label
		}
		c.txt(label, trackX+trackW+12, y+25, 12, 400, c.p.Sub)
		for i := 0; i <= 100; i++ {
			xx := trackX + float64(i)*trackW/101
			c.hit(model.Rect{X: xx, Y: y + 1, W: trackW / 101, H: 38}, fmt.Sprintf("brightness:%d", i), "Set monitor brightness")
		}
	} else {
		c.txt("Open display settings", trackX, y+44, 12, 400, c.p.Sub)
		c.hit(model.Rect{X: x, Y: y, W: w, H: 50}, "system-settings:display", "Display settings")
	}
}

func (c *canvas) sliderFill() string {
	if c.s.Dark {
		return c.p.Pop
	}
	return c.p.Primary
}
