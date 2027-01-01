package model

import "testing"

func TestMaximizedTopBarCorrection(t *testing.T) {
	m := Bounds{-1920, 0, 0, 1080}
	w := Bounds{-1920, 40, 0, 1080}
	raw := Bounds{-1928, -8, 8, 1088}
	vis := m
	got, ok := MaximizedTopBarCorrection(m, w, raw, vis, 40)
	if !ok || got != (Bounds{-1928, 32, 8, 1088}) {
		t.Fatalf("got %+v, %v", got, ok)
	}
	for _, c := range []struct {
		work, raw, vis Bounds
		bar            int32
	}{
		{m, raw, vis, 40},                         // reservation not confirmed
		{w, Bounds{-1928, 32, 8, 1088}, w, 40},    // invisible border only
		{w, raw, Bounds{-1700, 0, -600, 500}, 40}, // not full-size
		{w, raw, vis, 0},                          // bar hidden
	} {
		if _, ok := MaximizedTopBarCorrection(m, c.work, c.raw, c.vis, c.bar); ok {
			t.Fatalf("unexpected override: %+v", c)
		}
	}
}
