package native

import (
	"math"
	"testing"

	"github.com/ryandaaa/wingo/internal/model"
)

func TestTouchpadPhysicalAxis(t *testing.T) {
	for _, v := range []struct {
		units, exp uint32
		want       float64
	}{{0x11, 0xe, 100}, {0x13, 0xe, 254}} {
		a, ok := physicalTouchpadAxis(0, 1000, 0, 1000, v.units, v.exp)
		if !ok {
			t.Fatal(v)
		}
		at, ok := a.position(1000)
		if !ok || math.Abs(at-v.want) > 0.001 {
			t.Fatal(v, at)
		}
		if _, ok := a.position(1001); ok {
			t.Fatal("out of range")
		}
	}
	if _, ok := physicalTouchpadAxis(0, 1000, 0, 1000, 0, 0); ok {
		t.Fatal("guessed physical size")
	}
}
func TestTouchpadHybridAssembly(t *testing.T) {
	slot := func(id uint32, tip, confidence bool) touchpadSlot {
		return touchpadSlot{model.TouchpadContact{ID: id, X: 40, Y: 20}, tip, confidence}
	}
	var a touchpadFrameAssembler
	if n, e := a.begin(3, 123, 2); e != nil || n != 2 {
		t.Fatal(n, e)
	}
	if _, done, e := a.append([]touchpadSlot{slot(1, true, true), slot(2, true, true)}); e != nil || done {
		t.Fatal(done, e)
	}
	if n, e := a.begin(0, 123, 2); e != nil || n != 1 {
		t.Fatal(n, e)
	}
	if c, done, e := a.append([]touchpadSlot{slot(3, true, true)}); e != nil || !done || len(c) != 3 {
		t.Fatal(c, done, e)
	}
	// A complete all-tips-up frame is the only verified release.
	a.begin(3, 124, 3)
	if c, done, e := a.append([]touchpadSlot{slot(1, false, true), slot(2, false, true), slot(3, false, true)}); e != nil || !done || len(c) != 0 {
		t.Fatal(c, done, e)
	}
	// Lost/stray fragment and palm data never become fabricated release.
	a.begin(2, 125, 1)
	a.append([]touchpadSlot{slot(1, true, true)})
	if _, e := a.begin(0, 126, 1); e == nil {
		t.Fatal("mixed scan time")
	}
	if _, e := a.begin(0, 126, 1); e == nil {
		t.Fatal("stray continuation")
	}
	a.begin(1, 127, 1)
	if _, _, e := a.append([]touchpadSlot{slot(1, true, false)}); e == nil {
		t.Fatal("palm accepted")
	}
	a.begin(2, 128, 2)
	if _, _, e := a.append([]touchpadSlot{slot(1, true, true), slot(1, true, true)}); e == nil {
		t.Fatal("duplicate ID accepted")
	}
}
