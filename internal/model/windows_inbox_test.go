package model

import (
	"strings"
	"testing"
)

func TestWindowsInboxBoundsAndPrivacy(t *testing.T) {
	var i WindowsInbox
	rows := []WindowsNotice{}
	for n := 0; n < 40; n++ {
		rows = append(rows, WindowsNotice{ID: uint32(n), Created: int64(n + 1), App: "Example", Title: "title\ntext", Body: strings.Repeat("x", 600)})
	}
	rows = append(rows, WindowsNotice{ID: 39, Created: 50, App: "Example", Title: "newest"})
	i.SetRows(rows, false)
	if len(i.Rows) != MaxNotices || !i.Partial || i.Rows[0].ID != 39 || i.Rows[0].Title != "newest" {
		t.Fatalf("incorrect rows %#v", i.Rows)
	}
	if len([]rune(i.Rows[1].Body)) > 513 || i.Rows[1].Title != "title text" {
		t.Fatal("missing text limits")
	}
	saved := i.Rows
	i.ClearRows()
	if i.Loaded || len(i.Rows) != 0 || saved[0].Title != "" {
		t.Fatal("stale rows retained")
	}
}

func TestWindowsNoticeTime(t *testing.T) {
	n := WindowsNotice{Created: 116444736000000000 + 1700000000*10000000}
	if n.NoticeTime().Unix() != 1700000000 {
		t.Fatal(n.NoticeTime())
	}
	if !(WindowsNotice{Created: 1}).NoticeTime().IsZero() {
		t.Fatal("invalid date")
	}
}
