package model

import (
	"math"
	"time"
)

// PixelScroll interpolates a wheel destination, retaining fractional wheel
// deltas and accumulating repeated inputs without snapping between rows.
type PixelScroll struct {
	From, Target float64
	Started      time.Time
}

const PixelScrollDuration = 140 * time.Millisecond

func (p *PixelScroll) Queue(now time.Time, current int, delta float64, limit int, continuing bool) {
	base := float64(current)
	if continuing {
		base = p.Target
	}
	p.From = float64(current)
	p.Target = max(0, min(float64(limit), base+delta))
	p.Started = now
}
func (p PixelScroll) Value(now time.Time, limit int, reduced bool) (int, bool) {
	target := max(0, min(float64(limit), p.Target))
	if reduced || now.Sub(p.Started) >= PixelScrollDuration {
		return int(math.Round(target)), false
	}
	t := max(0., min(1., float64(now.Sub(p.Started))/float64(PixelScrollDuration)))
	ease := 1 - math.Pow(1-t, 3)
	value := p.From + (target-p.From)*ease
	return int(math.Round(max(0, min(float64(limit), value)))), true
}
func WheelPixels(delta int, perNotch float64) float64 { return float64(delta) * perNotch / 120 }
