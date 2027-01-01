package model

import (
	"testing"
	"time"
)

func TestBrightnessReadbackWaitsForLateDriver(t *testing.T) {
	vals := []int{73, 73, 17}
	n := 0
	waits := 0
	got, ok := BrightnessReadback(73, true, 17, func() (int, bool) { v := vals[min(n, len(vals)-1)]; n++; return v, true }, func(time.Duration) { waits++ })
	if !ok || got != 17 || waits < 2 {
		t.Fatal(got, ok, waits)
	}
	got, ok = BrightnessReadback(73, true, 17, func() (int, bool) { return 73, true }, func(time.Duration) {})
	if ok || got != 17 {
		t.Fatal("stale observation treated as confirmed", got, ok)
	}
	got, ok = BrightnessReadback(73, true, 17, func() (int, bool) { return 20, true }, func(time.Duration) {})
	if !ok || got != 20 {
		t.Fatal("quantized hardware readback", got, ok)
	}
}
func TestLiveSliderRateLimitAndFinalWrite(t *testing.T) {
	var g LiveSliderGate
	now := time.Now()
	if !g.ShouldWrite(now, 40, false) {
		t.Fatal("first write blocked")
	}
	g.Record(now, 40, true)
	if g.ShouldWrite(now.Add(time.Millisecond), 50, false) {
		t.Fatal("unbounded writes")
	}
	if !g.ShouldWrite(now.Add(34*time.Millisecond), 50, false) {
		t.Fatal("latest value not released while held")
	}
	g.Record(now.Add(34*time.Millisecond), 50, true)
	if g.ShouldWrite(now.Add(35*time.Millisecond), 50, true) {
		t.Fatal("duplicate final")
	}
	if !g.ShouldWrite(now.Add(35*time.Millisecond), 55, true) {
		t.Fatal("final not flushed")
	}
	g.Record(now.Add(35*time.Millisecond), 55, false)
	if !g.ShouldWrite(now.Add(36*time.Millisecond), 55, true) {
		t.Fatal("failed final was marked successful")
	}
}
func TestSliderTargetsDoNotMutateObservedBrightness(t *testing.T) {
	s := New(t.TempDir())
	s.Devices.Brightness = 73
	s.Devices.BrightnessTarget = 17
	s.Devices.BrightnessChanging = true
	if s.SliderDisplayedValue("brightness:", s.Devices.Brightness) != 17 || s.Devices.Brightness != 73 {
		t.Fatal(s.Devices)
	}
	s.SliderPreview = SliderPreview{Prefix: "brightness:", Fraction: .42, Active: true}
	if s.SliderDisplayedValue("brightness:", 73) != 42 {
		t.Fatal("preview not displayed")
	}
}
