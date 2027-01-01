package model

import (
	"strings"
	"time"
)

// IndexQueryKey ties async results to an immutable index revision and the
// current input; older results cannot flash while typing or after mutation.
type IndexQueryKey struct {
	Revision uint64
	Finished time.Time
	Query    string
}

func (s *State) InvalidateIndex() {
	s.IndexRevision++
	s.Index = FileIndex{}
	s.searchCache = nil
	s.searchQueryCache = ""
	s.searchIndexTime = time.Time{}
	s.IndexStatus = ""
	s.IndexProgress = IndexProgress{}
	s.ContentStatus = ContentProgress{}
	s.ContentStatusKey = IndexQueryKey{}
}
func (s *State) CurrentIndexQuery() (IndexQueryKey, bool) {
	q := strings.TrimSpace(s.Query)
	if q == "" || s.Index.Finished.IsZero() || s.Index.Err != "" || s.Index.Canceled || (!s.Index.Global() && !strings.EqualFold(s.Index.Root, s.Explorer.Root)) {
		return IndexQueryKey{}, false
	}
	return IndexQueryKey{s.IndexRevision, s.Index.Finished, q}, true
}
func (s *State) HasIndexQuery(k IndexQueryKey) bool {
	return s.searchQueryCache == k.Query && s.searchIndexTime.Equal(k.Finished) && s.searchRevisionCache == k.Revision
}
func (s *State) ApplyIndexQuery(k IndexQueryKey, rows []IndexEntry) bool {
	cur, ok := s.CurrentIndexQuery()
	if !ok || cur != k {
		return false
	}
	r := make([]App, 0, min(64, len(rows)))
	for _, e := range rows {
		if !s.Index.ContainsPath(e.Path) {
			continue
		}
		ic := FileKindIcon(e.Name)
		if e.Directory {
			ic = "folder-open"
		}
		r = append(r, App{Name: e.Name, Icon: ic, Color: "#a7dcc0", Path: e.Path})
		if len(r) >= 64 {
			break
		}
	}
	s.searchQueryCache = k.Query
	s.searchIndexTime = k.Finished
	s.searchRevisionCache = k.Revision
	s.searchCache = r
	return true
}
func (s *State) FileSearchPending() bool {
	if !s.NativeMode || !s.Explorer.Async {
		return false
	}
	k, ok := s.CurrentIndexQuery()
	return ok && !s.HasIndexQuery(k)
}

func (s *State) ApplyContentProgress(k IndexQueryKey, p ContentProgress) bool {
	cur, ok := s.CurrentIndexQuery()
	if !ok || cur != k || !IsContentSearch(k.Query) {
		return false
	}
	s.ContentStatus = p
	s.ContentStatusKey = k
	return true
}
func (s *State) ContentProgressCurrent() ContentProgress {
	cur, ok := s.CurrentIndexQuery()
	if ok && cur == s.ContentStatusKey {
		return s.ContentStatus
	}
	return ContentProgress{}
}
