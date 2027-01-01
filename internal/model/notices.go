package model

import (
	"strings"
	"time"
)

const MaxNotices = 24

type Notice struct {
	ID                     uint64
	App, Title, Body, Icon string
	When                   time.Time
}
type Inbox struct {
	Entries []Notice
	next    uint64
}

// In-process WinGo activity only. This is not an OS message reader, and never
// automatically exports or persists notification content.
func (i *Inbox) Add(app, title, body, icon string, when time.Time) {
	title = strings.TrimSpace(title)
	if title == "" {
		return
	}
	if len(i.Entries) > 0 && i.Entries[0].Title == title && i.Entries[0].Body == body && i.Entries[0].App == app {
		i.Entries[0].When = when
		return
	}
	i.next++
	i.Entries = append([]Notice{{ID: i.next, App: app, Title: title, Body: body, Icon: icon, When: when}}, i.Entries...)
	if len(i.Entries) > MaxNotices {
		i.Entries[MaxNotices] = Notice{}
		i.Entries = i.Entries[:MaxNotices]
	}
}
func (i *Inbox) Remove(id uint64) {
	for n, v := range i.Entries {
		if v.ID == id {
			copy(i.Entries[n:], i.Entries[n+1:])
			i.Entries[len(i.Entries)-1] = Notice{}
			i.Entries = i.Entries[:len(i.Entries)-1]
			return
		}
	}
}
func (i *Inbox) Clear() { i.Entries = nil }
func (s *State) Notify(app, title, body, icon string) {
	s.Inbox.Add(app, title, body, icon, s.Now)
	if s.Panel == "Inbox" {
		s.PanelScroll = 0
	}
}
func (s *State) UpdateNow(now time.Time) {
	s.Now = now
	if !s.FocusUntil.IsZero() && !s.FocusUntil.After(now) {
		s.FocusUntil = time.Time{}
		s.Notify("WinGo", "Focus session complete", "Your 25-minute focus timer has finished.", "clock")
	}
}
func (s *State) FocusRemaining() int {
	if !s.FocusUntil.After(s.Now) {
		return 0
	}
	return int((s.FocusUntil.Sub(s.Now) + time.Minute - 1) / time.Minute)
}
