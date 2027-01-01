package model

import (
	"testing"
	"time"
)

func TestPixelScrollRetainsWheelAndDoesNotJump(t *testing.T) {
	now := time.Unix(10, 0)
	var p PixelScroll
	p.Queue(now, 0, WheelPixels(120, 78), 1000, false)
	if v, active := p.Value(now, 1000, false); v != 0 || !active {
		t.Fatal(v, active)
	}
	v, active := p.Value(now.Add(16*time.Millisecond), 1000, false)
	if v <= 0 || v >= 39 || !active {
		t.Fatal(v, active)
	}
	p.Queue(now.Add(16*time.Millisecond), v, WheelPixels(60, 78), 1000, true)
	end, active := p.Value(now.Add(time.Second), 1000, false)
	if end != 117 || active {
		t.Fatal(end, active)
	}
	p.Queue(now, end, -1000, 1000, false)
	if v, _ := p.Value(now, 1000, true); v != 0 {
		t.Fatal(v)
	}
	p.Queue(now, 995, 100, 1000, false)
	if v, _ := p.Value(now, 998, true); v != 998 {
		t.Fatal(v)
	}
}
func TestAppPixelListHeight(t *testing.T) {
	a := SortedLauncherApps([]App{{Name: "Zulu"}, {Name: "Alpha"}, {Name: "Alpine"}})
	if got := AppListPixelHeight(a); got != 3*39+2*22 {
		t.Fatal(got)
	}
	if got := AppListPixelLimit(a, 100); got != 61 {
		t.Fatal(got)
	}
	if got := AppListPixelLimit(a, 900); got != 0 {
		t.Fatal(got)
	}
}
