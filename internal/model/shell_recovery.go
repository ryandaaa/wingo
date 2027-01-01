package model

import (
	"fmt"
	"time"
)

// The native watcher uses this policy to decide when a temporary shell has
// failed open. The precursor state is harmless while Explorer remains present.
// A different verified Explorer identity means the OS or user restored it;
// never try to terminate a replacement process.
type TemporaryShellWatch struct {
	Began, LastHeartbeat time.Time
	SawAbsent            bool
}

// ObserveReason gives the supervisor the actual recovery trigger instead of
// conflating an orderly fail-open (for example, Windows restarting Explorer)
// with an unexpected watchdog crash.
func (w *TemporaryShellWatch) ObserveReason(now time.Time, heartbeat, absent, newExplorer, parentGone, stop bool) string {
	if w.Began.IsZero() {
		w.Began = now
		w.LastHeartbeat = now
	}
	if heartbeat {
		w.LastHeartbeat = now
	}
	if absent {
		w.SawAbsent = true
	}
	switch {
	case newExplorer:
		return "Windows restarted Explorer"
	case parentGone:
		return "WinGo supervisor exited"
	case stop:
		return "Return to Windows requested"
	case now.Sub(w.LastHeartbeat) > 9*time.Second:
		return "WinGo dock heartbeat timed out"
	case !w.SawAbsent && now.Sub(w.Began) > 10*time.Second:
		return "Explorer did not leave the desktop"
	}
	return ""
}

func (w *TemporaryShellWatch) Observe(now time.Time, heartbeat, absent, newExplorer, parentGone, stop bool) bool {
	return w.ObserveReason(now, heartbeat, absent, newExplorer, parentGone, stop) != ""
}

// Each registered dock has an independent heartbeat lifetime. A healthy
// primary must not conceal a frozen secondary. Shared stock-shell and stop
// observations still take precedence exactly as in the single-display watch.
type TemporaryShellFleetWatch struct{ Docks []TemporaryShellWatch }

func NewTemporaryShellFleetWatch(count int, now time.Time) (TemporaryShellFleetWatch, bool) {
	if count < 1 || count > 4 {
		return TemporaryShellFleetWatch{}, false
	}
	f := TemporaryShellFleetWatch{Docks: make([]TemporaryShellWatch, count)}
	for i := range f.Docks {
		f.Docks[i].Observe(now, true, false, false, false, false)
	}
	return f, true
}
func (f *TemporaryShellFleetWatch) ObserveReason(now time.Time, heartbeatIndex int, absent, newExplorer, parentGone, stop bool) string {
	if len(f.Docks) < 1 || len(f.Docks) > 4 || heartbeatIndex < -1 || heartbeatIndex >= len(f.Docks) {
		return "WinGo dock heartbeat identity unavailable"
	}
	for i := range f.Docks {
		reason := f.Docks[i].ObserveReason(now, heartbeatIndex == i, absent, newExplorer, parentGone, stop)
		if reason != "" {
			if len(f.Docks) > 1 && reason == "WinGo dock heartbeat timed out" {
				return fmt.Sprintf("WinGo dock %d heartbeat timed out", i+1)
			}
			return reason
		}
	}
	return ""
}
