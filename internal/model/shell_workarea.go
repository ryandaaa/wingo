package model

import "errors"

// ShellWorkAreaPlan is an exact geometric lease. Base removes only a
// reserved edge whose full-span rectangle is owned by validated Explorer;
// Desired reserves WinGo's own thin top bar on top of that base.
type ShellWorkAreaPlan struct {
	Original, Base, Desired Bounds
	Released                string // empty if there is no provably owned reserved edge
}

func PlanShellWorkArea(m BrutalMonitor, verifiedTrayRects []Bounds) (ShellWorkAreaPlan, error) {
	if !validMonitorRect(m.Bounds) || !validMonitorWork(m.Bounds, m.Work) || m.TopBarPixels < 16 || m.TopBarPixels > 160 || len(verifiedTrayRects) > 8 {
		return ShellWorkAreaPlan{}, errors.New("invalid display work area or scale")
	}
	mon, work := m.Bounds, m.Work
	plan := ShellWorkAreaPlan{Original: work, Base: work}
	tolerance := int32(max(2, min(8, m.TopBarPixels/16)))
	edge := ""
	for _, r := range verifiedTrayRects {
		if r.Right <= r.Left || r.Bottom <= r.Top {
			continue
		}
		// Full-span alignment must belong to this monitor alone. A rectangle
		// covering another display or unrelated appbar cannot release any edge.
		horizontal := r.Left <= mon.Left && r.Left >= mon.Left-tolerance && r.Right >= mon.Right && r.Right <= mon.Right+tolerance
		vertical := r.Top <= mon.Top && r.Top >= mon.Top-tolerance && r.Bottom >= mon.Bottom && r.Bottom <= mon.Bottom+tolerance
		candidate := ""
		switch {
		case horizontal && work.Bottom < mon.Bottom && r.Top == work.Bottom && r.Bottom >= mon.Bottom && r.Bottom <= mon.Bottom+tolerance:
			candidate = "bottom"
		case horizontal && work.Top > mon.Top && r.Bottom == work.Top && r.Top <= mon.Top && r.Top >= mon.Top-tolerance:
			candidate = "top"
		case vertical && work.Right < mon.Right && r.Left == work.Right && r.Right >= mon.Right && r.Right <= mon.Right+tolerance:
			candidate = "right"
		case vertical && work.Left > mon.Left && r.Right == work.Left && r.Left <= mon.Left && r.Left >= mon.Left-tolerance:
			candidate = "left"
		}
		if candidate != "" {
			if edge != "" {
				return ShellWorkAreaPlan{}, errors.New("ambiguous stock taskbar reservation")
			}
			edge = candidate
		}
	}
	switch edge {
	case "bottom":
		plan.Base.Bottom = mon.Bottom
	case "top":
		plan.Base.Top = mon.Top
	case "left":
		plan.Base.Left = mon.Left
	case "right":
		plan.Base.Right = mon.Right
	}
	plan.Released = edge
	plan.Desired = plan.Base
	plan.Desired.Top = max(plan.Desired.Top, mon.Top+m.TopBarPixels)
	// Do not use the full monitor as a fallback: it would discard unrelated
	// application desktop toolbars and misrepresent the owned work area.
	if !validMonitorWork(mon, plan.Desired) || int64(plan.Desired.Bottom)-int64(plan.Desired.Top) < 64 {
		return ShellWorkAreaPlan{}, errors.New("insufficient usable area for WinGo top bar")
	}
	return plan, nil
}

type ShellWorkAreaTarget struct {
	Monitor BrutalMonitor
	Area    ShellWorkAreaPlan
}

// Plan every active display before accepting any target. A malformed or
// ambiguous secondary display invalidates the complete session plan.
func PlanShellWorkAreaSet(monitors []BrutalMonitor, activeCount int, trays []Bounds) ([]ShellWorkAreaTarget, error) {
	topology, e := PlanBrutalMonitorTopology(monitors, activeCount, true)
	if e != nil {
		return nil, e
	}
	targets := make([]ShellWorkAreaTarget, 0, len(topology))
	for _, m := range topology {
		area, e := PlanShellWorkArea(m, trays)
		if e != nil {
			return nil, e
		}
		targets = append(targets, ShellWorkAreaTarget{Monitor: m, Area: area})
	}
	return targets, nil
}
