package model

import "testing"

func TestSliderValue(t *testing.T) {
	for _, x := range []struct {
		pos  float64
		want int
	}{{-10, 0}, {10, 0}, {60, 50}, {110, 100}, {500, 100}} {
		if got := SliderValue(x.pos, 10, 110); got != x.want {
			t.Fatal(got, x.want)
		}
	}
}
