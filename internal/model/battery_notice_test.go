package model

import "testing"

func TestBatteryNoticeDischargeThresholds(t *testing.T) {
	var n BatteryNotice
	var got []int
	for p := 40; p >= 0; p-- {
		if level := n.Observe(p, 0, true, true, true); level != 0 {
			got = append(got, level)
		}
	}
	if len(got) != 2 || got[0] != 15 || got[1] != 10 {
		t.Fatal(got)
	}
	for _, p := range []int{11, 10, 15, 14, 9} {
		if n.Observe(p, 0, true, true, true) != 0 {
			t.Fatal("duplicate on wavering reading")
		}
	}
	if n.Observe(8, 1, true, true, true) != 0 || n.Observe(8, 0, true, true, true) != 10 {
		t.Fatal("plugged charge did not rearm")
	}
	if n.Observe(80, 0, true, true, true) != 0 || n.Observe(14, 0, true, true, true) != 15 {
		t.Fatal("charged during sleep did not rearm")
	}
}
func TestBatteryNoticeRefusesUnknownAndDefersBlocked(t *testing.T) {
	var n BatteryNotice
	if n.Observe(8, 255, true, true, true) != 0 || n.Observe(8, 0, false, true, true) != 0 || n.Observe(-1, 0, true, true, true) != 0 || n.Observe(8, 1, true, true, true) != 0 {
		t.Fatal("unknown or AC triggered notice")
	}
	if n.Observe(14, 0, true, false, true) != 0 {
		t.Fatal("duplicate stock Explorer warning")
	}
	if n.Observe(14, 0, true, true, false) != 0 {
		t.Fatal("blocked notice shown")
	}
	if n.Observe(9, 0, true, true, true) != 10 {
		t.Fatal("crossed thresholds should show critical only")
	}
	if n.Observe(14, 0, true, true, true) != 0 {
		t.Fatal("late lower priority notice")
	}
	if n.Observe(255, 1, true, true, true) != 0 || n.Observe(8, 0, true, true, true) != 0 {
		t.Fatal("invalid reading rearmed warning")
	}
}
