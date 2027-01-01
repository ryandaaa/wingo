package model

import (
	"testing"
	"time"
)

func TestAccessibilityVerifiedMotion(t *testing.T) {
	var a AccessibilityState
	if a.Any() || a.Feature("nonexistent").Known {
		t.Fatal("unknown feature")
	}
	a.Sticky = AccessibilityFeature{Known: true, On: true}
	if !a.Any() || !a.Feature("sticky").On {
		t.Fatal("sticky state")
	}
	n := time.Unix(0, 0)
	var m MotionController
	var d DeviceState
	d.Accessibility = a
	v, _ := m.SyncDeviceSwitches(n, d, false)
	if v[5].Position != 1 || !v[5].Known {
		t.Fatal(v)
	}
	d.Accessibility.Sticky.On = false
	v, active := m.SyncDeviceSwitches(n.Add(time.Second), d, false)
	if !active || v[5].Position != 1 {
		t.Fatal(v)
	}
	v, _ = m.SyncDeviceSwitches(n.Add(time.Second+80*time.Millisecond), d, false)
	if v[5].Position <= 0 || v[5].Position >= 1 {
		t.Fatal(v)
	}
	v, _ = m.SyncDeviceSwitches(n.Add(time.Second+90*time.Millisecond), d, true)
	if v[5].Position != 0 {
		t.Fatal(v)
	}
}
