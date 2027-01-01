package model

import (
	"testing"
	"time"
)

func TestMinimizedSweepRetriesRapidWindowEvents(t *testing.T) {
	now := time.Unix(10, 0)
	var s MinimizedSweep
	s.Trigger(now)
	if !s.Due(now, false) {
		t.Fatal("first scan lost")
	}
	rapid := now.Add(80 * time.Millisecond)
	s.Trigger(rapid)
	if s.Due(rapid, false) {
		t.Fatal("cooldown bypassed")
	}
	if s.Due(now.Add(350*time.Millisecond), true) {
		t.Fatal("parallel scan")
	}
	if !s.Due(now.Add(525*time.Millisecond), false) {
		t.Fatal("rapid event never retried")
	}
	if !s.Due(now.Add(950*time.Millisecond), false) {
		t.Fatal("settling scan missed")
	}
	if s.Due(now.Add(2*time.Second), false) || s.Pending(now.Add(2*time.Second)) {
		t.Fatal("unbounded scanning")
	}
	s.Trigger(now.Add(3 * time.Second))
	s.Stop()
	if s.Pending(now.Add(3 * time.Second)) {
		t.Fatal("recovery did not stop timer")
	}
}
