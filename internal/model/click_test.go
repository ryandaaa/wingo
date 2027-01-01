package model

import "testing"

func TestClickReleaseSameTargetAndNoAccidentalActivation(t *testing.T) {
	for _, v := range []struct {
		armed    bool
		down, up string
		want     bool
	}{
		{true, "panel:Start", "panel:Start", true},
		{true, "", "", true},
		{true, "panel:Start", "panel:Power", false},
		{true, "", "menu:shutdown", false},
		{true, "menu:restart", "menu:shutdown", false},
		{false, "", "", false},
		{false, "panel:Power", "panel:Power", false},
	} {
		if got := ClickReleaseMatches(v.armed, v.down, v.up); got != v.want {
			t.Fatal(v, got)
		}
	}
}
