package model

import (
	"sort"
	"strings"
	"time"
	"unicode"
)

// Windows notifications are deliberately separate from WinGo activity. Their
// contents are session-only, never written into settings, logs or fixtures.
type WindowsNotice struct {
	ID               uint32
	Created          int64 // Windows DateTime ticks; identify a notification across reads.
	App, Title, Body string
}
type WindowsInbox struct {
	Selected, Enabled, Busy, Loaded, Partial bool
	Status                                   string
	Rows                                     []WindowsNotice
}

func cleanNotice(s string, capRunes int) string {
	s = strings.Join(strings.FieldsFunc(s, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }), " ")
	rr := []rune(s)
	if len(rr) > capRunes {
		return string(rr[:capRunes]) + "…"
	}
	return s
}
func (i *WindowsInbox) SetRows(rows []WindowsNotice, partial bool) {
	i.ClearRows()
	seen := map[uint32]bool{}
	sorted := append([]WindowsNotice(nil), rows...)
	sort.SliceStable(sorted, func(a, b int) bool { return sorted[a].Created > sorted[b].Created })
	for _, row := range sorted {
		if row.Created <= 0 || seen[row.ID] {
			continue
		}
		seen[row.ID] = true
		row = row.Sanitized()
		if row.App == "" || row.Title == "" && row.Body == "" {
			partial = true
			continue
		}
		if len(i.Rows) >= MaxNotices {
			partial = true
			break
		}
		i.Rows = append(i.Rows, row)
	}
	i.Partial = partial
	i.Loaded = true
}
func (i *WindowsInbox) ClearRows() {
	for n := range i.Rows {
		i.Rows[n] = WindowsNotice{}
	}
	i.Rows = nil
	i.Loaded = false
	i.Partial = false
}
func (i *WindowsInbox) Find(id uint32) (WindowsNotice, bool) {
	for _, row := range i.Rows {
		if row.ID == id {
			return row, true
		}
	}
	return WindowsNotice{}, false
}

// NoticeTime is presentation-only and returns zero for invalid/pre-Unix fixture
// values. WinRT DateTime is 100 ns ticks since 1601-01-01 UTC.
func (n WindowsNotice) NoticeTime() time.Time {
	const unixOffset int64 = 116444736000000000
	if n.Created < unixOffset || n.Created > 2650467743999999999 {
		return time.Time{}
	}
	ticks := n.Created - unixOffset
	return time.Unix(ticks/10000000, (ticks%10000000)*100).Local()
}

func (n WindowsNotice) Sanitized() WindowsNotice {
	n.App = cleanNotice(n.App, 100)
	n.Title = cleanNotice(n.Title, 200)
	n.Body = cleanNotice(n.Body, 512)
	return n
}
