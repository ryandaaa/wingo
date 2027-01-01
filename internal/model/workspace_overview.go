package model

import (
	"sort"
	"strings"
)

// The temporary shell has no Windows virtual-desktop service. Its overview
// is an actual list of discovered app windows, never invented desktop cards.
func (s *State) TemporaryWindowOverview() ([]WindowRef, bool) {
	keys := make([]string, 0, len(s.WindowGroups))
	for key := range s.WindowGroups {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool { return strings.ToLower(keys[i]) < strings.ToLower(keys[j]) })
	rows := make([]WindowRef, 0, min(128, len(keys)*2))
	seen := map[uint64]bool{}
	for _, key := range keys {
		for _, w := range s.WindowGroups[key] {
			if w.ID == 0 || w.Token == "" || seen[w.ID] {
				continue
			}
			if len(rows) == 128 {
				return rows, true
			}
			seen[w.ID] = true
			rows = append(rows, w)
		}
	}
	sort.SliceStable(rows, func(i, j int) bool { return s.WindowNeedsAttention(rows[i]) && !s.WindowNeedsAttention(rows[j]) })
	return rows, false
}
