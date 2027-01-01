package model

// Window attention is a cosmetic hint only, keyed by the exact action
// token in the current real window list. It is never an activation or a
// permission grant. Drop it when a window disappears or changes identity.
const WindowAttentionLimit = 64

func (s *State) MarkWindowAttention(w WindowRef) bool {
	if w.ID == 0 || w.Token == "" {
		return false
	}
	key := w.ActionID()
	for _, group := range s.WindowGroups {
		for _, live := range group {
			if live.ActionID() != key {
				continue
			}
			if s.WindowAttention[key] || len(s.WindowAttention) >= WindowAttentionLimit {
				return false
			}
			if s.WindowAttention == nil {
				s.WindowAttention = map[string]bool{}
			}
			s.WindowAttention[key] = true
			return true
		}
	}
	return false
}
func (s *State) ReconcileWindowAttention(foreground uint64) {
	if len(s.WindowAttention) == 0 {
		return
	}
	live := map[string]bool{}
	for _, group := range s.WindowGroups {
		for _, w := range group {
			if w.ID != foreground && s.WindowAttention[w.ActionID()] {
				live[w.ActionID()] = true
			}
		}
	}
	s.WindowAttention = live
}
func (s *State) WindowNeedsAttention(w WindowRef) bool { return s.WindowAttention[w.ActionID()] }
