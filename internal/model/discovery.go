package model

import (
	"strings"
	"time"
)

// DiscoveryGate coalesces bursty WinEvents into at most one in-flight
// discovery and one pending refresh. A monotonic start gap limits churn.
type DiscoveryGate struct {
	Active, Pending bool
	LastStart       time.Time
}

func (g *DiscoveryGate) Request(now time.Time, gap time.Duration) (start bool, wait time.Duration) {
	if g.Active {
		g.Pending = true
		return false, 0
	}
	if !g.LastStart.IsZero() {
		if remaining := gap - now.Sub(g.LastStart); remaining > 0 {
			g.Pending = true
			return false, remaining
		}
	}
	g.Active = true
	g.Pending = false
	g.LastStart = now
	return true, 0
}
func (g *DiscoveryGate) Done() bool { g.Active = false; return g.Pending }

type AppIconRequest struct{ Name, Path, AUMID string }

// CacheKey is not a launch target; package identities stay separate from paths.
func (r AppIconRequest) CacheKey() string {
	if r.Path != "" && r.AUMID == "" {
		return r.Path
	}
	if r.Path == "" && ValidPackageAUMID(r.AUMID) {
		return "package:" + r.AUMID
	}
	return ""
}

func PlanAppIcons(ordered []string, apps []App, cached map[string]string, limit int) (map[string]string, []AppIconRequest) {
	limit = max(0, min(limit, 128))
	byName := make(map[string]AppIconRequest, len(apps))
	for _, a := range apps {
		key := strings.ToLower(a.Name)
		if _, ok := byName[key]; !ok {
			byName[key] = AppIconRequest{Name: a.Name, Path: a.Path, AUMID: a.AUMID}
		}
	}
	desired := map[string]string{}
	var req []AppIconRequest
	for _, name := range ordered {
		if len(desired) >= limit {
			break
		}
		if _, ok := desired[name]; ok {
			continue
		}
		r := byName[strings.ToLower(name)]
		r.Name = name
		path := r.CacheKey()
		if path == "" {
			continue
		}
		desired[name] = path
		if !strings.EqualFold(cached[name], path) {
			req = append(req, r)
		}
	}
	return desired, req
}
func CanExpandInitialPins(pins, dock []string, loaded, edited bool) bool {
	return !loaded && !edited && len(pins) == 2 && len(dock) == 2 && pins[0] == "Files" && pins[1] == "Studio" && dock[0] == "Files" && dock[1] == "Studio"
}
