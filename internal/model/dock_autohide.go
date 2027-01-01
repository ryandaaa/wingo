package model

import "time"

const (
	DockHideTravel   = 64.0 // 50 DIP bar + 11 DIP outer margin, entirely offscreen
	dockHideDelay    = 400 * time.Millisecond
	dockHideDuration = 170 * time.Millisecond
)

// Native cursor polling uses physical pixels and per-monitor DPI. The near
// band works across the gaps between all three dock islands; a fully hidden
// dock only reveals at the actual bottom edge, not the entire near band.
func DockEdgeRegion(work, monitor Bounds, x, y int32, scale float64) (edge, near bool) {
	if scale <= 0 {
		scale = 1
	}
	if x < work.Left || x >= work.Right || y < work.Top || y >= monitor.Bottom {
		return false, false
	}
	edge = y >= work.Bottom-int32(4*scale)
	near = y >= work.Bottom-int32(86*scale)
	return
}

type DockHideMotion struct {
	activity, started    time.Time
	from, target, offset float64
}

// Pause for a temporary unavailable input desktop (UAC, lock screen, or
// switching desktops). Never permanently disable auto-hide. Resume starts
// visible with a new grace period on the next valid cursor sample.
func (m *DockHideMotion) Pause(now time.Time) {
	*m = DockHideMotion{activity: now}
}
func (m *DockHideMotion) current(now time.Time) float64 {
	if m.started.IsZero() {
		return m.target
	}
	p := max(0., min(1., float64(now.Sub(m.started))/float64(dockHideDuration)))
	// Continuous smoothstep in both directions.
	p = p * p * (3 - 2*p)
	return m.from + (m.target-m.from)*p
}

// Step is reversible during movement. Panel/menu, pointer drag and held
// buttons pin the dock; reduced motion jumps to the same target.
func (m *DockHideMotion) Step(now time.Time, enabled, edge, near, hold, reduced bool) (offset float64, moving bool) {
	if !enabled {
		*m = DockHideMotion{activity: now}
		return 0, false
	}
	if m.activity.IsZero() {
		m.activity = now
	}
	m.offset = m.current(now)
	want := m.target
	if hold || edge || (near && m.offset < .999) {
		m.activity = now
		want = 0
	} else if now.Sub(m.activity) >= dockHideDelay {
		want = 1
	}
	if want != m.target {
		m.from = m.offset
		m.target = want
		m.started = now
	}
	if reduced {
		m.from = m.target
		m.offset = m.target
		m.started = time.Time{}
	}
	m.offset = m.current(now)
	if m.offset == m.target {
		m.started = time.Time{}
	}
	return m.offset, m.offset != m.target
}

func (s *State) DockHideTravel() float64 {
	if !s.IndependentDock() || s.DockAlwaysVisible || s.Panel != "" || len(s.Menu.Items) > 0 {
		return 0
	}
	return max(0., min(1., s.DockHideProgress)) * DockHideTravel
}
