package model

// FullscreenGate distinguishes a true fullscreen transition from stale
// maximized geometry at shell startup. A window retaining native caption/
// maximize flags is accepted only after a normal work-area observation for
// this identity. No app names, input injection or permanent settings.
type FullscreenGate struct {
	records map[string]fullscreenRecord
}
type fullscreenRecord struct {
	Armed, Confirmed, Zoomed bool
}

func (g *FullscreenGate) Observe(key string, strict, retained, normal, zoomed bool) bool {
	if key == "" {
		return false
	}
	if g.records == nil {
		g.records = map[string]fullscreenRecord{}
	}
	if len(g.records) >= 32 {
		if _, exists := g.records[key]; !exists {
			g.records = map[string]fullscreenRecord{}
		}
	}
	r := g.records[key]
	switch {
	case strict:
		r.Confirmed = true
	case retained:
		// A transition into native maximize from a normal non-maximized
		// window is not itself fullscreen, even if work-area geometry lags.
		r.Confirmed = r.Confirmed || (r.Armed && (!zoomed || r.Zoomed))
	case normal:
		r.Confirmed = false
		r.Armed = true
	default:
		r.Confirmed = false
		r.Armed = false
	}
	r.Zoomed = zoomed
	g.records[key] = r
	return r.Confirmed
}
