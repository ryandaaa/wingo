package model

import (
	"strings"
	"time"
	"unicode"
)

const typeaheadGap = time.Second

type fileTypeahead struct {
	root, folder, query, special string
	tab                          int
	generation                   uint64
	prefix                       string
	at                           time.Time
}

func (e *Explorer) typeaheadScope() fileTypeahead {
	t := e.Tab()
	return fileTypeahead{root: e.Root, folder: t.Current.Path, query: t.Query, special: t.Special, tab: e.Active, generation: e.Listing.Generation}
}
func (a fileTypeahead) sameScope(b fileTypeahead) bool {
	return a.root == b.root && a.folder == b.folder && a.query == b.query && a.special == b.special && a.tab == b.tab && a.generation == b.generation
}
func (e *Explorer) TypeaheadActive(now time.Time) bool {
	t := e.typeahead
	return t.prefix != "" && t.sameScope(e.typeaheadScope()) && !now.Before(t.at) && now.Sub(t.at) < typeaheadGap
}
func (e *Explorer) ResetTypeahead() { e.typeahead = fileTypeahead{} }

// Type-to-select is only a local list operation. It uses the already visible
// (cached in native mode) listing; no content reads, process launch or mutation.
func (e *Explorer) Typeahead(r rune, now time.Time, visible int) string {
	if e.FindLocked || e.NamespaceKey() != "" || e.Tab().Special == "Drives" || e.Tab().Current.Path == "" || !unicode.IsPrint(r) {
		return ""
	}
	active := e.TypeaheadActive(now)
	if !active && unicode.IsSpace(r) {
		return ""
	}
	rows, err := e.Read(e.Tab().Current.Path, e.Tab().Query)
	if err != nil || len(rows) == 0 {
		return ""
	}
	q := strings.ToLower(string(r))
	state := e.typeaheadScope()
	prefix := q
	cycle := false
	if active {
		previous := e.typeahead.prefix
		if previous == q {
			cycle = true
		} else if len([]rune(previous)) < 64 {
			prefix = previous + q
		} else {
			prefix = previous
		}
	}
	selected := -1
	for i, row := range rows {
		if row.Path == e.Tab().Current.Selected {
			selected = i
			break
		}
	}
	find := func(p string, start int) int {
		for n := 0; n < len(rows); n++ {
			i := (start + n) % len(rows)
			if strings.HasPrefix(strings.ToLower(rows[i].Name), p) {
				return i
			}
		}
		return -1
	}
	start := 0
	if active && selected >= 0 {
		start = selected
		if cycle {
			start = (selected + 1) % len(rows)
		}
	}
	pos := find(prefix, start)
	if pos < 0 && prefix != q && !unicode.IsSpace(r) {
		prefix = q
		pos = find(prefix, 0)
	}
	state.prefix = prefix
	state.at = now
	e.typeahead = state
	if pos < 0 {
		return ""
	}
	return e.selectFileRow(rows, pos, visible)
}
