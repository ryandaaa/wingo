package model

import (
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type RecentFile struct {
	Path      string
	Opened    time.Time
	Size      int64
	InfoKnown bool
}

// nil is the default on a fresh Windows installation. A machine/user policy
// prohibiting history takes precedence over either user-facing toggle.
func WindowsRecentAllowed(track, show *uint64, policies ...*uint64) bool {
	for _, v := range []*uint64{track, show} {
		if v != nil && *v == 0 {
			return false
		}
	}
	for _, v := range policies {
		if v != nil && *v != 0 {
			return false
		}
	}
	return true
}

func RecentRows(root string, rows []RecentFile, limit int) []RecentFile {
	rows = append([]RecentFile(nil), rows...)
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].Opened.After(rows[j].Opened) })
	seen := map[string]bool{}
	out := make([]RecentFile, 0, min(max(0, limit), len(rows)))
	for _, r := range rows {
		if len(out) >= limit {
			break
		}
		if r.Path == "" || !filepath.IsAbs(r.Path) || !Inside(root, r.Path) || r.Opened.IsZero() || r.Size < 0 {
			continue
		}
		key := strings.ToLower(filepath.Clean(r.Path))
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, r)
	}
	return out
}

func (s *State) ApplyWindowsRecent(allowed bool, rows []RecentFile, imported bool) {
	s.RecentManaged = true
	s.RecentAllowed = allowed
	s.RecentLoading = false
	if !allowed {
		s.Recent = nil
		s.RecentMeta = nil
		return
	}
	if !imported {
		return
	}
	s.Recent = nil
	s.RecentMeta = map[string]RecentFile{}
	for _, r := range RecentRows(s.Explorer.Root, rows, 8) {
		s.Recent = append(s.Recent, r.Path)
		s.RecentMeta[r.Path] = r
	}
}

func (s *State) RecordRecent(p string, opened time.Time, size int64, known bool) {
	if p == "" || !Inside(s.Explorer.Root, p) || (s.RecentManaged && !s.RecentAllowed) {
		return
	}
	out := []string{p}
	if s.RecentMeta == nil {
		s.RecentMeta = map[string]RecentFile{}
	}
	s.RecentMeta[p] = RecentFile{p, opened, max(0, size), known}
	for _, old := range s.Recent {
		if !strings.EqualFold(filepath.Clean(old), filepath.Clean(p)) && len(out) < 8 {
			out = append(out, old)
		} else if old != p {
			delete(s.RecentMeta, old)
		}
	}
	s.Recent = out
}

func (s *State) RecentAction(path string) string {
	if s.RecentManaged {
		return "recentfile:" + path
	}
	return "searchfile:" + path
}
func (s *State) CanOpenRecent(path string) bool {
	if !s.RecentManaged || !s.RecentAllowed || !Inside(s.Explorer.Root, path) {
		return false
	}
	for _, p := range s.Recent {
		if p == path {
			return true
		}
	}
	return false
}
