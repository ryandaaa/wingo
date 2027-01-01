package model

import (
	"math"
	"time"
)

func SliderValue(x, left, right float64) int {
	if right <= left {
		return 0
	}
	return int(math.Round(100 * SliderRatio(x, left, right)))
}

func SliderRatio(x, left, right float64) float64 {
	if right <= left {
		return 0
	}
	return max(0., min(1., (x-left)/(right-left)))
}

type SliderPreview struct {
	Prefix   string
	Fraction float64
	Active   bool
}

func (s *State) SliderFraction(prefix string, v int) float64 {
	if s.SliderPreview.Active && s.SliderPreview.Prefix == prefix {
		return s.SliderPreview.Fraction
	}
	return max(0., min(1., float64(v)/100))
}

// A live control issues the first write immediately, at most one per
// interval during drag, and the final cursor value even inside that interval.
type LiveSliderGate struct {
	At                 time.Time
	Attempted, Applied bool
	Value              int
}

func (g *LiveSliderGate) ShouldWrite(now time.Time, value int, final bool) bool {
	if g.Applied && g.Value == value {
		return false
	}
	return final || !g.Attempted || now.Sub(g.At) >= 33*time.Millisecond
}
func (g *LiveSliderGate) Record(now time.Time, value int, success bool) {
	g.At = now
	g.Attempted = true
	if success {
		g.Value = value
		g.Applied = true
	}
}
func (s *State) SliderDisplayedValue(prefix string, observed int) int {
	if s.SliderPreview.Active && s.SliderPreview.Prefix == prefix {
		return int(math.Round(100 * s.SliderPreview.Fraction))
	}
	if prefix == "brightness:" && s.Devices.BrightnessChanging {
		return s.Devices.BrightnessTarget
	}
	return observed
}
