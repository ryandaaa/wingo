package model

import (
	"testing"
	"time"
)

func TestTemporaryShellWatchFailOpen(t *testing.T) {
	now := time.Unix(1000, 0)
	var w TemporaryShellWatch
	if w.Observe(now, true, false, false, false, false) {
		t.Fatal("initial preflight aborted")
	}
	if w.Observe(now.Add(time.Second), true, true, false, false, false) {
		t.Fatal("active mode treated as a failure")
	}
	if w.Observe(now.Add(8*time.Second), true, true, false, false, false) {
		t.Fatal("heartbeat mode terminated")
	}
	if !w.Observe(now.Add(18*time.Second), false, true, false, false, false) {
		t.Fatal("hung dock did not fail open")
	}
	for _, cause := range []struct{ newExplorer, parentGone, stop bool }{{true, false, false}, {false, true, false}, {false, false, true}} {
		var w TemporaryShellWatch
		if !w.Observe(now, true, false, cause.newExplorer, cause.parentGone, cause.stop) {
			t.Fatal("failed recovery trigger", cause)
		}
	}
}
func TestTemporaryShellDoesNotWaitForeverForExplorerStop(t *testing.T) {
	now := time.Unix(1000, 0)
	var w TemporaryShellWatch
	w.Observe(now, true, false, false, false, false)
	if !w.Observe(now.Add(11*time.Second), true, false, false, false, false) {
		t.Fatal("Explorer never stopped; must abort")
	}
}

func TestTemporaryShellReportsExactRecoveryReason(t *testing.T) {
	now := time.Unix(1000, 0)
	for _, tc := range []struct {
		name                                             string
		after                                            time.Duration
		heartbeat, absent, newExplorer, parentGone, stop bool
		want                                             string
	}{
		{"normal", time.Second, true, true, false, false, false, ""},
		{"auto-restart before ready", time.Second, true, false, true, false, true, "Windows restarted Explorer"},
		{"user return", time.Second, true, true, false, false, true, "Return to Windows requested"},
		{"supervisor gone", time.Second, true, true, false, true, false, "WinGo supervisor exited"},
		{"hung dock", 10 * time.Second, false, true, false, false, false, "WinGo dock heartbeat timed out"},
		{"old shell remains", 11 * time.Second, true, false, false, false, false, "Explorer did not leave the desktop"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var w TemporaryShellWatch
			w.ObserveReason(now, true, false, false, false, false)
			if got := w.ObserveReason(now.Add(tc.after), tc.heartbeat, tc.absent, tc.newExplorer, tc.parentGone, tc.stop); got != tc.want {
				t.Fatalf("want %q, got %q", tc.want, got)
			}
		})
	}
}

func TestTemporaryShellFleetDetectsSilentSecondary(t *testing.T) {
	now := time.Unix(1000, 0)
	f, ok := NewTemporaryShellFleetWatch(3, now)
	if !ok {
		t.Fatal("valid display fleet rejected")
	}
	for i := 0; i < 3; i++ {
		if s := f.ObserveReason(now.Add(time.Second), i, true, false, false, false); s != "" {
			t.Fatal(s)
		}
	}
	for _, sec := range []int{2, 5, 8, 10} {
		for _, dock := range []int{0, 2} {
			if reason := f.ObserveReason(now.Add(time.Duration(sec)*time.Second), dock, true, false, false, false); reason != "" {
				t.Fatalf("%d %s", sec, reason)
			}
		}
	}
	if s := f.ObserveReason(now.Add(11*time.Second), 0, true, false, false, false); s != "WinGo dock 2 heartbeat timed out" {
		t.Fatal(s)
	}
	if s := f.ObserveReason(now.Add(12*time.Second), 0, true, true, false, false); s != "Windows restarted Explorer" {
		t.Fatal(s)
	}
	f, ok = NewTemporaryShellFleetWatch(1, now)
	if !ok || f.ObserveReason(now.Add(10*time.Second), -1, true, false, false, false) != "WinGo dock heartbeat timed out" {
		t.Fatal("single display behavior changed")
	}
	if _, ok = NewTemporaryShellFleetWatch(5, now); ok {
		t.Fatal("unsupported fleet")
	}
}
