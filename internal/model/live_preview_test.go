package model

import "testing"

func TestFitLiveThumbnail(t *testing.T) {
	for _, c := range []struct {
		w, h int32
		want Bounds
	}{{1920, 1080, Bounds{0, 44, 320, 224}}, {1080, 1920, Bounds{85, 0, 235, 268}}, {320, 268, Bounds{0, 0, 320, 268}}} {
		got, ok := FitLiveThumbnail(Bounds{0, 0, 320, 268}, c.w, c.h)
		if !ok || got != c.want {
			t.Fatalf("%d×%d: %v %v want %v", c.w, c.h, got, ok, c.want)
		}
	}
	if _, ok := FitLiveThumbnail(Bounds{}, 1, 1); ok {
		t.Fatal("empty dest")
	}
	if _, ok := FitLiveThumbnail(Bounds{0, 0, 320, 268}, 0, 10); ok {
		t.Fatal("empty source")
	}
}
