package model

import (
	"math"
	"testing"
	"time"
)

func TestMotionInterruptions(t *testing.T) {
	var m MotionController
	t0 := time.Unix(0, 0)
	m.Sync(t0, "", "", "", "", false, false)
	v, moving := m.Sync(t0, "Start", "a", "a", "a", false, false)
	if !moving || v.Panel.CurrentValue != 0 || v.Hover.CurrentValue != 0 {
		t.Fatal(v)
	}
	mid := t0.Add(50 * time.Millisecond)
	v, _ = m.Sync(mid, "Start", "a", "a", "a", false, false)
	alpha := v.Panel.CurrentValue
	if alpha <= 0 || alpha >= 1 {
		t.Fatal(alpha)
	}
	v, _ = m.Sync(mid, "", "b", "", "b", false, false)
	if math.Abs(v.Panel.PreviousValue-alpha) > 1e-6 || v.Panel.Current != "" {
		t.Fatal("closing jumped", v)
	}
	at := mid.Add(30 * time.Millisecond)
	v, _ = m.Sync(at, "", "b", "", "b", false, false)
	fade := v.Panel.PreviousValue
	v, _ = m.Sync(at, "Start", "b", "", "b", false, false)
	if math.Abs(v.Panel.CurrentValue-fade) > 1e-6 {
		t.Fatal("interrupted reversal jumped", v)
	}
	v, moving = m.Sync(at.Add(time.Second), "Start", "b", "", "b", false, false)
	if moving || v.Panel.CurrentValue != 1 || v.Panel.Previous != "" {
		t.Fatal(v)
	}
}
func TestReducedMotionImmediate(t *testing.T) {
	var m MotionController
	now := time.Now()
	m.Sync(now, "", "", "", "", false, false)
	v, active := m.Sync(now, "Quick", "x", "x", "x", true, true)
	if active || v.Panel.CurrentValue != 1 || v.Hover.CurrentValue != 1 || v.ThemePosition != 1 {
		t.Fatal(v)
	}
	v, active = m.Sync(now, "", "", "", "", false, true)
	if active || v.Panel.Previous != "" || v.ThemePosition != 0 {
		t.Fatal(v)
	}
}
func TestThemeReversal(t *testing.T) {
	var m MotionController
	n := time.Now()
	m.Sync(n, "", "", "", "", false, false)
	m.Sync(n, "", "", "", "", true, false)
	v, _ := m.Sync(n.Add(60*time.Millisecond), "", "", "", "", true, false)
	p := v.ThemePosition
	v, _ = m.Sync(n.Add(60*time.Millisecond), "", "", "", "", false, false)
	if math.Abs(v.ThemePosition-p) > 1e-6 || !v.ThemeMoving {
		t.Fatal(v)
	}
}

func TestRadioSwitchReversibleObservedState(t *testing.T) {
	var track SwitchTrack
	now := time.Unix(1, 0)
	on := RadioState{Known: true, On: true, CanChange: true}
	off := RadioState{Known: true, On: false, CanChange: true}
	if v := track.Sync(now, off, false); v.Moving || v.Position != 0 {
		t.Fatal(v)
	}
	if v := track.Sync(now, on, false); !v.Moving || v.Position != 0 {
		t.Fatal(v)
	}
	mid := now.Add(45 * time.Millisecond)
	pos := track.Sync(mid, on, false).Position
	if pos <= 0 || pos >= 1 {
		t.Fatal(pos)
	}
	if v := track.Sync(mid, off, false); math.Abs(v.Position-pos) > 1e-6 || !v.Moving {
		t.Fatal(v)
	}
	if v := track.Sync(mid.Add(time.Second), off, false); v.Moving || v.Position != 0 {
		t.Fatal(v)
	}
	if v := track.Sync(mid.Add(time.Second), on, true); v.Moving || v.Position != 1 {
		t.Fatal(v)
	}
}

func TestSidebarMotionStableEndpointsAndReversal(t *testing.T) {
	var m MotionController
	now := time.Now()
	if v, active := m.SyncSidebar(now, true, false); v != 1 || active {
		t.Fatal(v, active)
	}
	if v, active := m.SyncSidebar(now, false, false); v != 1 || !active {
		t.Fatal(v, active)
	}
	at := now.Add(60 * time.Millisecond)
	v, active := m.SyncSidebar(at, false, false)
	if v <= 0 || v >= 1 || !active {
		t.Fatal(v, active)
	}
	reverse, active := m.SyncSidebar(at, true, false)
	if math.Abs(v-reverse) > 1e-6 || !active {
		t.Fatal("sidebar jumped on reversal", v, reverse)
	}
	if v, active := m.SyncSidebar(at.Add(time.Second), true, false); v != 1 || active {
		t.Fatal(v, active)
	}
	if v, active := m.SyncSidebar(at.Add(time.Second), false, true); v != 0 || active {
		t.Fatal("reduced motion", v, active)
	}
}
