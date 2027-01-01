package model

// SwitcherCard separates a stable, process-lifetime window identity (used only
// to rank cards) from the exact, title-bound action token in the current
// snapshot. A title change must not erase focus history or weaken activation
// validation.
type SwitcherCard struct {
	Ref WindowRef
	Key string
}

// SwitcherHistory is session-only, bounded and contains no titles, paths or
// app data. A discovery refresh keeps existing order, removes dead identities,
// and appends unknown live windows in their native enumeration order.
type SwitcherHistory struct{ recent []string }

func (h *SwitcherHistory) Reconcile(cards []SwitcherCard) {
	live := make(map[string]bool, min(len(cards), 1024))
	incoming := make([]string, 0, min(len(cards), 1024))
	for _, c := range cards {
		if c.Key == "" || c.Ref.ID == 0 || c.Ref.Token == "" || live[c.Key] {
			continue
		}
		if len(incoming) >= 1024 {
			break
		}
		live[c.Key] = true
		incoming = append(incoming, c.Key)
	}
	result := make([]string, 0, len(incoming))
	for _, key := range h.recent {
		if live[key] {
			result = append(result, key)
			delete(live, key)
		}
	}
	for _, key := range incoming {
		if live[key] {
			result = append(result, key)
			delete(live, key)
		}
	}
	h.recent = result
}

// Promote only an identity from the current reconciled window list. Native
// callers pass a verified, actually focused window, not an unconfirmed request,
// minimized animation, dock itself or a stale event.
func (h *SwitcherHistory) Promote(key string) bool {
	if key == "" {
		return false
	}
	for i, k := range h.recent {
		if k == key {
			copy(h.recent[1:i+1], h.recent[:i])
			h.recent[0] = key
			return true
		}
	}
	return false
}

// Order returns a frozen list of current exact action tokens. Anchor is the
// currently selected/focused card for this invocation; presenting it first
// does not mutate remembered history. Reverse selection can wrap from it.
func (h *SwitcherHistory) Order(cards []SwitcherCard, anchor string) ([]WindowRef, int) {
	h.Reconcile(cards)
	byKey := make(map[string]WindowRef, min(len(cards), 1024))
	for _, c := range cards {
		if len(byKey) >= 1024 {
			break
		}
		if c.Key != "" && c.Ref.ID != 0 && c.Ref.Token != "" {
			if _, ok := byKey[c.Key]; !ok {
				byKey[c.Key] = c.Ref
			}
		}
	}
	out := make([]WindowRef, 0, min(len(h.recent), 128))
	idx := -1
	if w, ok := byKey[anchor]; ok && anchor != "" {
		out = append(out, w)
		idx = 0
	}
	for _, key := range h.recent {
		if key == anchor {
			continue
		}
		if len(out) >= 128 {
			break
		}
		if w, ok := byKey[key]; ok {
			out = append(out, w)
		}
	}
	return out, idx
}
