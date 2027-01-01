package model

import (
	"math"
	"time"
)

type Tween struct {
	From, To float64
	Start    time.Time
	Duration time.Duration
}

func (t Tween) Value(now time.Time) float64 {
	if t.Duration <= 0 {
		return t.To
	}
	p := max(0., min(1., float64(now.Sub(t.Start))/float64(t.Duration)))
	p = 1 - math.Pow(1-p, 3)
	return t.From + (t.To-t.From)*p
}
func (t Tween) Moving(now time.Time) bool {
	return t.Duration > 0 && now.Sub(t.Start) < t.Duration && math.Abs(t.From-t.To) > 1e-6
}
func tween(from, to float64, now time.Time, d time.Duration) Tween { return Tween{from, to, now, d} }

type MotionPair struct {
	Current, Previous           string
	CurrentValue, PreviousValue float64
}

func (p MotionPair) Level(action string) float64 {
	if action == "" {
		return 0
	}
	if action == p.Current {
		return p.CurrentValue
	}
	if action == p.Previous {
		return p.PreviousValue
	}
	return 0
}

type pairTrack struct {
	current, previous string
	in, out           Tween
}

func (p *pairTrack) reset(v string) {
	p.current = v
	p.previous = ""
	p.in = Tween{To: 1}
	p.out = Tween{}
}
func (p *pairTrack) change(v string, now time.Time, in, out time.Duration) {
	if v == p.current {
		return
	}
	from := 0.
	if v == p.previous {
		from = p.out.Value(now)
	}
	if p.current != "" {
		p.previous = p.current
		p.out = tween(p.in.Value(now), 0, now, out)
	} else if p.previous == v {
		p.previous = ""
		p.out = Tween{}
	}
	p.current = v
	p.in = tween(from, 1, now, in)
	if v == "" {
		p.in = Tween{}
	}
}
func (p *pairTrack) value(now time.Time) MotionPair {
	v := MotionPair{p.current, p.previous, p.in.Value(now), p.out.Value(now)}
	if v.PreviousValue <= 0 {
		v.Previous = ""
		p.previous = ""
	}
	if v.Current == "" {
		v.CurrentValue = 0
	}
	return v
}
func (p pairTrack) moving(now time.Time) bool {
	return p.current != "" && p.in.Moving(now) || p.previous != "" && p.out.Moving(now)
}

type MotionVisual struct {
	MenuAlpha                    float64
	Ready                        bool
	Panel, Hover, Press, Dock    MotionPair
	ThemePosition, ThemeProgress float64
	ThemeMoving                  bool
	DeviceSwitches               [7]SwitchVisual
	DetailReady                  bool
	DetailProgress               float64
	SidebarReady                 bool
	SidebarProgress              float64
}
type MotionController struct {
	menuOpen                  bool
	menuTween                 Tween
	ready, dark, reduced      bool
	panel, hover, press, dock pairTrack
	theme                     Tween
	device                    [7]SwitchTrack
	detail                    Tween
	detailReady, detailOpen   bool
	sidebar                   Tween
	sidebarReady, sidebarOpen bool
}

func (m *MotionController) SnapPanel(panel string) { m.panel.reset(panel) }

func (m *MotionController) Sync(now time.Time, panel, hover, press, dock string, dark, reduced bool) (MotionVisual, bool) {
	to := 0.
	if dark {
		to = 1
	}
	if !m.ready || reduced || m.reduced != reduced {
		m.ready = true
		m.dark = dark
		m.reduced = reduced
		m.panel.reset(panel)
		m.hover.reset(hover)
		m.press.reset(press)
		m.dock.reset(dock)
		m.theme = Tween{To: to}
	} else {
		m.panel.change(panel, now, 140*time.Millisecond, 115*time.Millisecond)
		m.hover.change(hover, now, 105*time.Millisecond, 125*time.Millisecond)
		m.press.change(press, now, 75*time.Millisecond, 110*time.Millisecond)
		m.dock.change(dock, now, 180*time.Millisecond, 150*time.Millisecond)
		if dark != m.dark {
			m.dark = dark
			m.theme = tween(m.theme.Value(now), to, now, 180*time.Millisecond)
		}
	}
	visual := MotionVisual{Ready: true, Panel: m.panel.value(now), Hover: m.hover.value(now), Press: m.press.value(now), Dock: m.dock.value(now), ThemePosition: m.theme.Value(now), ThemeMoving: m.theme.Moving(now)}
	visual.ThemeProgress = 1
	if visual.ThemeMoving {
		visual.ThemeProgress = max(0., min(1., float64(now.Sub(m.theme.Start))/float64(m.theme.Duration)))
	}
	return visual, m.panel.moving(now) || m.hover.moving(now) || m.press.moving(now) || m.dock.moving(now) || visual.ThemeMoving
}
func (s *State) DockMotionTarget() string {
	switch s.Panel {
	case "Start", "All apps", "Recent":
		return "panel:Start"
	case "Search":
		return "panel:Search"
	case "Overflow":
		return "panel:Overflow"
	case "Windows":
		if s.GroupName != "" {
			return "app:" + s.GroupName
		}
	}
	if s.Foreground != "" {
		return "app:" + s.Foreground
	}
	if n := s.WindowApp(); n != "" {
		return "app:" + n
	}
	return ""
}
func FlyoutPanel(p string) string {
	switch p {
	case "View", "Sort", "Tabs":
		return ""
	default:
		return p
	}
}

func (m *MotionController) MenuEntrance(now time.Time, visible, reduced bool) (float64, bool) {
	if !visible {
		m.menuOpen = false
		m.menuTween = Tween{}
		return 0, false
	}
	if reduced {
		m.menuOpen = true
		m.menuTween = Tween{To: 1}
		return 1, false
	}
	if !m.menuOpen {
		m.menuOpen = true
		m.menuTween = tween(0, 1, now, 95*time.Millisecond)
	}
	return m.menuTween.Value(now), m.menuTween.Moving(now)
}

// SwitchTrack animates observed radio state only, not an optimistic click.
// First observation and reduced motion snap; later changes are reversible.
type SwitchVisual struct {
	Known, Moving bool
	Position      float64
}
type SwitchTrack struct {
	known, on bool
	motion    Tween
}

func (m *SwitchTrack) Sync(now time.Time, state RadioState, reduced bool) SwitchVisual {
	target := 0.
	if state.On {
		target = 1
	}
	if !state.Known || !m.known || reduced {
		m.motion = Tween{To: target}
	} else if m.on != state.On {
		m.motion = tween(m.motion.Value(now), target, now, 160*time.Millisecond)
	}
	m.known, m.on = state.Known, state.On
	return SwitchVisual{Known: m.known, Position: m.motion.Value(now), Moving: m.known && m.motion.Moving(now)}
}
func (m *MotionController) SyncDeviceSwitches(now time.Time, d DeviceState, reduced bool) ([7]SwitchVisual, bool) {
	power := RadioState{Known: d.Power.Chosen.Valid(), On: d.Power.Chosen == PowerEfficiency, CanChange: d.Power.CanChange}
	v := [7]SwitchVisual{m.device[0].Sync(now, d.Radios.WiFi, reduced), m.device[1].Sync(now, d.Radios.Bluetooth, reduced), m.device[2].Sync(now, power, reduced)}
	for i, feature := range []AccessibilityFeature{d.Accessibility.Narrator, d.Accessibility.Magnifier, d.Accessibility.Sticky, d.Accessibility.Filter} {
		v[i+3] = m.device[i+3].Sync(now, RadioState{Known: feature.Known, On: feature.On}, reduced)
	}
	moving := false
	for _, item := range v {
		moving = moving || item.Moving
	}
	return v, moving
}

func (m *MotionController) SyncDetail(now time.Time, open, reduced bool) (float64, bool) {
	to := 0.
	if open {
		to = 1
	}
	if reduced || !m.detailReady {
		m.detailReady = true
		m.detailOpen = open
		m.detail = Tween{To: to}
	} else if m.detailOpen != open {
		m.detailOpen = open
		d := 160 * time.Millisecond
		if !open {
			d = 140 * time.Millisecond
		}
		m.detail = tween(m.detail.Value(now), to, now, d)
	}
	return m.detail.Value(now), m.detail.Moving(now)
}

func (m *MotionController) SyncSidebar(now time.Time, open, reduced bool) (float64, bool) {
	to := 0.
	if open {
		to = 1
	}
	if reduced || !m.sidebarReady {
		m.sidebarReady = true
		m.sidebarOpen = open
		m.sidebar = Tween{To: to}
	} else if m.sidebarOpen != open {
		m.sidebarOpen = open
		m.sidebar = tween(m.sidebar.Value(now), to, now, 150*time.Millisecond)
	}
	return m.sidebar.Value(now), m.sidebar.Moving(now)
}
func (m *MotionController) ResetSidebar() { m.sidebarReady = false }
