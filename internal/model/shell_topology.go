package model

import (
	"errors"
	"sort"
	"strings"
)

// BrutalMonitor captures only the geometry relevant to shell ownership.
// Bounds and top-bar pixels stay stable while the shell owns the session;
// Work may change through the verified temporary work-area lease.
type BrutalMonitor struct {
	Device       string
	Primary      bool
	Bounds, Work Bounds
	TopBarPixels int32
}

func validMonitorRect(b Bounds) bool {
	w, h := int64(b.Right)-int64(b.Left), int64(b.Bottom)-int64(b.Top)
	return w >= 200 && h >= 150 && w <= 16384 && h <= 16384 && w*h <= 48_000_000 && b.Left >= -1_000_000 && b.Top >= -1_000_000 && b.Right <= 1_000_000 && b.Bottom <= 1_000_000
}
func validMonitorWork(b, w Bounds) bool {
	return w.Left >= b.Left && w.Top >= b.Top && w.Right <= b.Right && w.Bottom <= b.Bottom && w.Right > w.Left && w.Bottom > w.Top
}
func monitorOverlap(a, b Bounds) bool {
	return a.Left < b.Right && b.Left < a.Right && a.Top < b.Bottom && b.Top < a.Bottom
}

// The planner is usable for multiple physical displays, but never enables
// multi-display Brutal by itself. Reject duplicate, mirrored, missing or
// unsupported geometry before any Explorer/work-area change.
func PlanBrutalMonitorTopology(in []BrutalMonitor, activeCount int, requireWork bool) ([]BrutalMonitor, error) {
	if activeCount < 1 || activeCount > 4 || len(in) != activeCount {
		return nil, errors.New("display enumeration is incomplete or unsupported")
	}
	out := append([]BrutalMonitor(nil), in...)
	total := int64(0)
	primary := 0
	seen := map[string]bool{}
	for i, m := range out {
		key := strings.ToLower(m.Device)
		if key == "" || len(key) > 32 || strings.ContainsRune(key, 0) || seen[key] || !validMonitorRect(m.Bounds) || m.TopBarPixels < 16 || m.TopBarPixels > 160 {
			return nil, errors.New("display identity, bounds or scale unavailable")
		}
		if requireWork && !validMonitorWork(m.Bounds, m.Work) {
			return nil, errors.New("display work area unavailable")
		}
		seen[key] = true
		if m.Primary {
			primary++
		}
		total += (int64(m.Bounds.Right) - int64(m.Bounds.Left)) * (int64(m.Bounds.Bottom) - int64(m.Bounds.Top))
		if total > 48_000_000 {
			return nil, errors.New("combined display area exceeds safe limit")
		}
		for j := 0; j < i; j++ {
			if monitorOverlap(m.Bounds, out[j].Bounds) {
				return nil, errors.New("overlapping or mirrored displays unsupported")
			}
		}
	}
	if primary != 1 {
		return nil, errors.New("exactly one primary display required")
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Primary != out[j].Primary {
			return out[i].Primary
		}
		return strings.ToLower(out[i].Device) < strings.ToLower(out[j].Device)
	})
	return out, nil
}
func SameBrutalMonitorTopology(a, b []BrutalMonitor) bool {
	x, e1 := PlanBrutalMonitorTopology(a, len(a), false)
	y, e2 := PlanBrutalMonitorTopology(b, len(b), false)
	if e1 != nil || e2 != nil || len(x) != len(y) {
		return false
	}
	for i, l := range x {
		r := y[i]
		if !strings.EqualFold(l.Device, r.Device) || l.Primary != r.Primary || l.Bounds != r.Bounds || l.TopBarPixels != r.TopBarPixels {
			return false
		}
	}
	return true
}
