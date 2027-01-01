package model

import (
	"container/heap"
	"context"
	"path/filepath"
	"sort"
	"strings"
)

// QueryFolderNames follows Files search semantics: match the actual filename
// (not ancestor names), keep nearest descendants first, and support * and ?
// wildcards. The heap bounds result memory even for millions of candidates.
func (idx FileIndex) QueryFolderNames(ctx context.Context, q string, maxItems int) ([]IndexEntry, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	q = strings.ToLower(strings.TrimSpace(q))
	if q == "" || len(q) > 2048 {
		return nil, nil
	}
	wildcard := strings.ContainsAny(q, "*?")
	pattern := []rune(q)
	if wildcard && len(pattern) > 256 {
		return nil, nil
	}
	maxItems = max(1, min(512, maxItems))
	out := make(matchHeap, 0, maxItems)
	for i, e := range idx.Entries {
		if i&255 == 0 && ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if e.Path == idx.Root {
			continue
		}
		if e.lowerName == "" {
			e.lowerName = strings.ToLower(e.Name)
		}
		matched := strings.Contains(e.lowerName, q)
		if wildcard {
			matched = matchNameWildcard(pattern, []rune(e.lowerName))
		}
		if !matched {
			continue
		}
		rel, err := filepath.Rel(idx.Root, e.Path)
		if err != nil || !filepath.IsLocal(rel) {
			continue
		}
		depth := strings.Count(filepath.ToSlash(rel), "/")
		m := indexMatch{e, -depth}
		if len(out) < maxItems {
			heap.Push(&out, m)
		} else if better(m, out[0]) {
			out[0] = m
			heap.Fix(&out, 0)
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	sort.Slice(out, func(a, b int) bool { return better(out[a], out[b]) })
	rows := make([]IndexEntry, 0, len(out))
	for _, m := range out {
		rows = append(rows, m.e)
	}
	return rows, nil
}
func matchNameWildcard(p, s []rune) bool {
	a, b, star, mark := 0, 0, -1, 0
	for b < len(s) {
		if a < len(p) && (p[a] == '?' || p[a] == s[b]) {
			a++
			b++
			continue
		}
		if a < len(p) && p[a] == '*' {
			star = a
			mark = b
			a++
			continue
		}
		if star >= 0 {
			mark++
			b = mark
			a = star + 1
			continue
		}
		return false
	}
	for a < len(p) && p[a] == '*' {
		a++
	}
	return a == len(p)
}
