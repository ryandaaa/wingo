//go:build windows

package native

import (
	"encoding/base64"
	"github.com/ryandaaa/wingo/internal/model"
	"strconv"
	"strings"
	"time"
)

type sliderDrag struct {
	Prefix, Session string
	Left, Right     float64
	Start, Value    int
	Active          bool
	Live            model.LiveSliderGate
	MediaExpected   model.MediaSession
	PlayerExpected  uint64
}

func sliderPrefix(action string) (string, int, bool) {
	i := strings.LastIndexByte(action, ':')
	if i < 0 {
		return "", 0, false
	}
	prefix := action[:i+1]
	if prefix != "volume:" && prefix != "brightness:" && prefix != "media:seek:" && prefix != "player:seek:" && prefix != "player:volume:" && !strings.HasPrefix(prefix, "mix:") {
		return "", 0, false
	}
	n, err := strconv.Atoi(action[i+1:])
	return prefix, n, err == nil && n >= 0 && n <= 100
}
func (h *host) beginSlider(x, y float64) bool {
	if h.frame.Image == nil || h.frame.Scale <= 0 {
		return false
	}
	a := h.frame.HitAt(x, y)
	prefix, _, ok := sliderPrefix(a)
	if !ok {
		return false
	}
	d := sliderDrag{Prefix: prefix, Active: true, Left: 1e9, Right: -1}
	switch prefix {
	case "volume:":
		d.Start = h.state.Devices.Volume
	case "brightness:":
		d.Start = h.state.Devices.Brightness
	case "player:seek:":
		p := &h.state.Player
		if p.Loading || p.Error != "" || !p.Snapshot.PositionKnown || !p.Snapshot.DurationKnown || p.Snapshot.Duration <= 0 {
			return false
		}
		d.Start = int(100 * float64(p.Snapshot.Position) / float64(p.Snapshot.Duration))
		d.PlayerExpected = p.Generation
	case "player:volume:":
		p := &h.state.Player
		if p.Loading || p.Error != "" || !p.Snapshot.VolumeKnown {
			return false
		}
		d.Start = int(p.Snapshot.Volume*100 + .5)
		d.PlayerExpected = p.Generation
	case "media:seek:":
		d.MediaExpected = h.state.Devices.Media
		if d.MediaExpected.Busy || !d.MediaExpected.Can("seek:0") {
			return false
		}
		t := d.MediaExpected.Timeline
		d.Start = int((t.Position - t.Start) * 100 / (t.End - t.Start))
	default:
		token := strings.TrimSuffix(strings.TrimPrefix(prefix, "mix:"), ":")
		id, e := base64.RawURLEncoding.DecodeString(token)
		if e != nil {
			return false
		}
		d.Session = string(id)
		found := false
		for _, s := range h.state.Devices.AudioDetails.Sessions {
			if s.ID == d.Session {
				d.Start = s.Volume
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	for _, hit := range h.frame.Hits {
		p, _, ok := sliderPrefix(hit.Action)
		if ok && p == prefix {
			d.Left = min(d.Left, hit.Rect.X*h.frame.Scale)
			d.Right = max(d.Right, hit.Rect.Right()*h.frame.Scale)
		}
	}
	if d.Right <= d.Left {
		return false
	}
	d.Value = model.SliderValue(x, d.Left, d.Right)
	h.slider = d
	h.state.SliderPreview = model.SliderPreview{Prefix: d.Prefix, Fraction: model.SliderRatio(x, d.Left, d.Right), Active: true}
	pCapture.Call(h.hwnd)
	h.setSliderPreview(d.Value)
	if prefix == "volume:" && h.smoke == nil {
		h.applyLiveVolume(false)
		pSetTimer.Call(h.hwnd, 11, 33, 0)
	}
	h.redraw(h.hwnd)
	return true
}
func (h *host) setSliderPreview(v int) {
	switch h.slider.Prefix {
	case "volume:", "brightness:", "media:seek:", "player:seek:", "player:volume:":
		// The UI previews the pointer separately from observed device state.
	default:
		for i, s := range h.state.Devices.AudioDetails.Sessions {
			if s.ID == h.slider.Session {
				h.state.Devices.AudioDetails.Sessions[i].Volume = v
				break
			}
		}
	}
}
func (h *host) updateSlider(x float64) bool {
	if !h.slider.Active {
		return false
	}
	fraction := model.SliderRatio(x, h.slider.Left, h.slider.Right)
	v := model.SliderValue(x, h.slider.Left, h.slider.Right)
	if fraction != h.state.SliderPreview.Fraction || v != h.slider.Value {
		h.state.SliderPreview.Fraction = fraction
		h.slider.Value = v
		h.setSliderPreview(v)
		h.applyLiveVolume(false)
		h.redraw(h.hwnd)
	}
	return true
}
func (h *host) applyLiveVolume(final bool) bool {
	if !h.slider.Active || h.slider.Prefix != "volume:" || h.smoke != nil {
		return false
	}
	now := time.Now()
	v := h.slider.Value
	if !h.slider.Live.ShouldWrite(now, v, final) {
		return false
	}
	ok := h.audio.set(v)
	h.slider.Live.Record(now, v, ok)
	if ok {
		h.state.Devices.Volume = v
		h.state.Devices.AudioAvailable = true
	} else {
		h.state.Status = "Could not change output volume"
	}
	return true
}
func (h *host) endSlider(x float64) bool {
	if !h.slider.Active {
		return false
	}
	v := model.SliderValue(x, h.slider.Left, h.slider.Right)
	h.slider.Value = v
	d := h.slider
	if d.Prefix == "volume:" {
		h.applyLiveVolume(true)
		pKillTimer.Call(h.hwnd, 11)
	}
	h.slider = sliderDrag{}
	h.state.SliderPreview = model.SliderPreview{}
	pReleaseCapture.Call()
	if d.Prefix == "volume:" {
		if h.smoke == nil {
			h.refreshDevice()
		}
	} else if d.Prefix == "media:seek:" {
		if h.state.Devices.Media.SameTimeline(d.MediaExpected) && !h.state.Devices.Media.Busy {
			h.requestMedia("seek:" + strconv.Itoa(v))
		} else {
			h.state.Status = "Player changed; seek again"
		}
	} else if strings.HasPrefix(d.Prefix, "player:") {
		if h.state.Player.Generation == d.PlayerExpected {
			h.systemAction(d.Prefix + strconv.Itoa(v))
		}
	} else {
		h.systemAction(d.Prefix + strconv.Itoa(v))
	}
	h.redraw(h.hwnd)
	return true
}
func (h *host) cancelSlider() {
	if h.slider.Active {
		volume := h.slider.Prefix == "volume:"
		if volume {
			pKillTimer.Call(h.hwnd, 11)
		} else {
			h.setSliderPreview(h.slider.Start)
		}
		h.slider = sliderDrag{}
		h.state.SliderPreview = model.SliderPreview{}
		// Volume was already changed intentionally during the live drag.
		// Capture loss must not silently undo that accepted device state.
		if volume && h.smoke == nil {
			h.refreshDevice()
		}
		h.redraw(h.hwnd)
	}
}
