package model

import (
	"crypto/sha256"
	"encoding/hex"
	"slices"
	"sort"
	"strings"
)

// SearchRow identity includes the exact source path, so a later discovery
// cannot silently launch a replacement with the same display name.
type SearchRow struct {
	App    App
	File   bool
	Action string
}

const SearchCalcAction = "search-calc:copy"

func searchAction(a App, file bool) string {
	kind := "app"
	if file {
		kind = "file"
	}
	digest := sha256.Sum256([]byte(kind + "\x00" + a.Name + "\x00" + a.Path + "\x00" + a.AUMID))
	return "search-result:" + hex.EncodeToString(digest[:])
}
func (s *State) IsSearchPanel() bool {
	switch s.Panel {
	case "Start", "Search", "All apps", "Recent":
		return true
	}
	return false
}
func (s *State) SearchResultsActive() bool {
	return s.IsSearchPanel() && strings.TrimSpace(s.Query) != ""
}
func (s *State) SearchRows() []SearchRow {
	if !s.SearchResultsActive() {
		return nil
	}
	files := s.SearchFiles()
	// The frame loop may draw the same query dozens of times per second.
	// Reuse immutable rows only while both input snapshots still match.
	if s.searchRowsQuery == s.Query && slices.Equal(s.Apps, s.searchRowsApps) && slices.Equal(files, s.searchRowsFiles) {
		return s.searchRowsCache
	}
	apps := s.Search()
	rows := make([]SearchRow, 0, len(apps)+len(files))
	for _, a := range apps {
		rows = append(rows, SearchRow{a, false, searchAction(a, false)})
	}
	for _, a := range files {
		rows = append(rows, SearchRow{a, true, searchAction(a, true)})
	}
	s.searchRowsQuery = s.Query
	s.searchRowsApps = append(s.searchRowsApps[:0], s.Apps...)
	s.searchRowsFiles = append(s.searchRowsFiles[:0], files...)
	s.searchRowsCache = rows
	return rows
}
func (s *State) ResolveSearchRow(action string) (SearchRow, bool) {
	if !strings.HasPrefix(action, "search-result:") {
		return SearchRow{}, false
	}
	for _, r := range s.SearchRows() {
		if r.Action == action {
			return r, true
		}
	}
	return SearchRow{}, false
}

func (s *State) ResetSearchCursor() {
	s.SearchCursor = ""
	s.SearchCursorQuery = ""
	s.PanelScroll = 0
}

// SearchSelection does not replace an explicit choice that has disappeared.
// The user's next arrow or edit chooses again, protecting against async refresh.
func (s *State) SearchSelection(rows []SearchRow, calc bool) string {
	if !s.SearchResultsActive() {
		return ""
	}
	if s.SearchCursorQuery == s.Query && s.SearchCursor != "" {
		if calc && s.SearchCursor == SearchCalcAction {
			return SearchCalcAction
		}
		for _, r := range rows {
			if r.Action == s.SearchCursor {
				return r.Action
			}
		}
		return ""
	}
	if calc {
		return SearchCalcAction
	}
	if len(rows) > 0 {
		return rows[min(max(0, s.PanelScroll), len(rows)-1)].Action
	}
	return ""
}
func (s *State) StepSearch(delta, visible int) {
	if !s.SearchResultsActive() || delta == 0 {
		return
	}
	rows := s.SearchRows()
	_, calc := SearchCalculation(s.Query)
	low := 0
	if calc {
		low = -1
	}
	high := len(rows) - 1
	if high < low {
		return
	}
	current := s.SearchSelection(rows, calc)
	pos := low
	found := current == SearchCalcAction && calc
	for i, r := range rows {
		if r.Action == current {
			pos = i
			found = true
			break
		}
	}
	if found {
		pos = max(low, min(high, pos+delta))
	} else if delta < 0 {
		pos = high
	}
	if pos < 0 {
		s.SearchCursor = SearchCalcAction
		s.PanelScroll = 0
	} else {
		s.SearchCursor = rows[pos].Action
		if visible > 0 {
			if pos < s.PanelScroll {
				s.PanelScroll = pos
			}
			if pos >= s.PanelScroll+visible {
				s.PanelScroll = pos - visible + 1
			}
			s.PanelScroll = min(max(0, len(rows)-visible), max(0, s.PanelScroll))
		}
	}
	s.SearchCursorQuery = s.Query
}

func rankedAppSearch(apps []App, query string) []App {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return nil
	}
	type match struct {
		app  App
		rank int
		name string
	}
	found := make([]match, 0)
	for _, a := range apps {
		name := strings.ToLower(a.Name)
		if !strings.Contains(name, q) {
			continue
		}
		rank := 3
		if name == q {
			rank = 0
		} else if strings.HasPrefix(name, q) {
			rank = 1
		} else {
			for _, part := range strings.FieldsFunc(name, func(r rune) bool { return r == ' ' || r == '-' || r == '_' || r == '.' }) {
				if strings.HasPrefix(part, q) {
					rank = 2
					break
				}
			}
		}
		found = append(found, match{a, rank, name})
	}
	sort.SliceStable(found, func(i, j int) bool {
		if found[i].rank != found[j].rank {
			return found[i].rank < found[j].rank
		}
		if found[i].name != found[j].name {
			return found[i].name < found[j].name
		}
		if found[i].app.Path != found[j].app.Path {
			return found[i].app.Path < found[j].app.Path
		}
		return found[i].app.AUMID < found[j].app.AUMID
	})
	out := make([]App, len(found))
	for i, m := range found {
		out[i] = m.app
	}
	return out
}
