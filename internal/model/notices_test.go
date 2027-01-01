package model

import (
	"fmt"
	"testing"
	"time"
)

func TestInboxAndFocusTimer(t *testing.T) {
	s := New(t.TempDir())
	base := time.Date(2026, 12, 31, 16, 42, 0, 0, time.Local)
	s.UpdateNow(base)
	s.Act("timer")
	if n := s.FocusRemaining(); n != 25 {
		t.Fatal(n)
	}
	s.UpdateNow(base.Add(24*time.Minute + 59*time.Second))
	if n := s.FocusRemaining(); n != 1 || len(s.Inbox.Entries) != 0 {
		t.Fatal(n)
	}
	s.UpdateNow(base.Add(25 * time.Minute))
	if len(s.Inbox.Entries) != 1 || s.FocusRemaining() != 0 || !s.FocusUntil.IsZero() {
		t.Fatal(s.Inbox)
	}
	s.UpdateNow(base.Add(40 * time.Minute))
	if len(s.Inbox.Entries) != 1 {
		t.Fatal("duplicated timer")
	}
	s.Act("notice:clear")
	if len(s.Inbox.Entries) > 0 {
		t.Fatal("clear")
	}
	for i := 0; i < 30; i++ {
		s.Notify("Files", fmt.Sprint(i), "", "file-text")
	}
	if len(s.Inbox.Entries) != MaxNotices || s.Inbox.Entries[0].Title != "29" {
		t.Fatal(s.Inbox)
	}
	id := s.Inbox.Entries[0].ID
	s.Act(fmt.Sprintf("notice:%d", id))
	if s.Inbox.Entries[0].ID == id {
		t.Fatal("dismiss")
	}
	s.Act("timer")
	s.Act("timer")
	s.UpdateNow(base.Add(90 * time.Minute))
	if len(s.Inbox.Entries) != MaxNotices-1 {
		t.Fatal("cancel triggered notification")
	}
}
