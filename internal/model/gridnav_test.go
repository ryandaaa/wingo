package model

import "testing"

func TestGridRowOffsetsAndReveal(t *testing.T) {
	if start, limit := GridOffset(13, 4, 2, 7); start != 4 || limit != 8 {
		t.Fatal(start, limit)
	}
	if start, limit := GridOffset(13, 4, 2, 100); start != 8 || limit != 8 {
		t.Fatal(start, limit)
	}
	if got := GridReveal(13, 4, 2, 0, 8); got != 4 {
		t.Fatal(got)
	}
	if got := GridReveal(13, 4, 2, 8, 3); got != 0 {
		t.Fatal(got)
	}
	if start, limit := GridOffset(3, 6, 1, 20); start != 0 || limit != 0 {
		t.Fatal(start, limit)
	}
	if got := GridReveal(13, 4, 2, 0, 12); got != 8 {
		t.Fatal(got)
	}
}
