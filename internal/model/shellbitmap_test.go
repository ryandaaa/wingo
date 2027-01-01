package model

import (
	"image/color"
	"testing"
)

func TestShellBitmapAlpha(t *testing.T) {
	for _, v := range []struct {
		name string
		raw  []byte
		want []color.RGBA
	}{
		{"unused alpha", []byte{3, 7, 10, 0}, []color.RGBA{{10, 7, 3, 255}}},
		{"premultiplied", []byte{12, 30, 50, 100, 128, 99, 40, 0}, []color.RGBA{{50, 30, 12, 100}, {0, 0, 0, 0}}},
		{"straight", []byte{200, 100, 50, 100, 200, 100, 50, 255}, []color.RGBA{{20, 39, 78, 100}, {50, 100, 200, 255}}},
	} {
		r, e := ShellBitmap(v.raw, len(v.want), 1)
		if e != nil {
			t.Fatal(e)
		}
		for i, c := range v.want {
			if got := r.RGBAAt(i, 0); got != c {
				t.Fatalf("%s pixel %d: got %v want %v", v.name, i, got, c)
			}
		}
	}
	if _, e := ShellBitmap(nil, 193, 1); e == nil {
		t.Fatal("unbounded bitmap accepted")
	}
	if _, e := ShellBitmap([]byte{1, 2}, 1, 1); e == nil {
		t.Fatal("truncated bitmap accepted")
	}
}
