package ui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/ryandaaa/wingo/internal/model"
)

func TestCompactInboxShowsNoticesAndCalendarIndependently(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	s := model.New(t.TempDir())
	s.Surface = model.SurfaceDock
	s.Panel = "Inbox"
	s.NativeMode = true
	s.Notify("Files", "Copy complete", "Three items copied", "folder-open")
	s.Notify("Notes", "Saved", "Local note saved", "file")
	f := e.Render(s, 900, 600, 1.5)
	count := 0
	for _, h := range f.Hits {
		if strings.HasPrefix(h.Action, "notice:") && h.Action != "notice:clear" {
			count++
		}
	}
	if count < 1 || hitCount(f, "inbox-calendar") != 1 || hitCount(f, "timer") != 0 {
		t.Fatal("notifications hidden or calendar duplicates", count)
	}
	s.Act("inbox-calendar")
	f = e.Render(s, 900, 600, 1.5)
	if hitCount(f, "month:-1") != 1 || hitCount(f, "month:1") != 1 || hitCount(f, "timer") != 1 || hitCount(f, "inbox-calendar") != 1 || hitCount(f, "winnotice:local") != 0 {
		t.Fatal("calendar not exclusive")
	}
	s.Act("inbox-calendar")
	s.WindowsInbox.Selected = true
	s.WindowsInbox.Enabled = true
	s.WindowsInbox.Loaded = true
	s.WindowsInbox.Rows = []model.WindowsNotice{{ID: 33, Created: 134324927000000000, App: "Example", Title: "Actual fixture", Body: "Message"}}
	f = e.Render(s, 900, 600, 1.5)
	if hitCount(f, "winnotice:local") != 1 || hitCount(f, "winnotice:windows") != 1 || hitCount(f, "winnotice:remove:33") != 1 || hitCount(f, "inbox-calendar") != 1 {
		t.Fatal("Windows notice hidden in compact")
	}
	s.WindowsInbox.Selected = false
	s.Inbox.Clear()
	f = e.Render(s, 900, 600, 1.5)
	if hitCount(f, "notice:clear") != 0 || hitCount(f, "inbox-calendar") != 1 {
		t.Fatal("empty state offered a nonexistent clear")
	}
}
func TestShortQuickStartsWithRealSliders(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	s := model.New(t.TempDir())
	s.Surface = model.SurfaceDock
	s.Panel = "Quick"
	s.Now = time.Now()
	s.Devices.BrightnessAvailable = true
	s.Devices.Brightness = 65
	s.Devices.AudioAvailable = true
	s.Devices.Volume = 40
	f := e.Render(s, 900, 600, 1.5)
	bright, volume := 0, 0
	for _, h := range f.Hits {
		if strings.HasPrefix(h.Action, "brightness:") {
			bright++
		}
		if strings.HasPrefix(h.Action, "volume:") {
			volume++
		}
	}
	if bright == 0 || volume == 0 {
		t.Fatal("essential short controls hidden")
	}
	limit := -1
	for _, r := range f.Scrolls {
		if r.Path == "@panel" {
			limit = r.Limit
		}
	}
	if limit < 1 {
		t.Fatal("remaining controls not scrollable")
	}
}

func TestShortQuickScrollEndReachesFullMediaSeek(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	s := model.New(t.TempDir())
	s.Surface = model.SurfaceDock
	s.Panel = "Quick"
	s.Now = time.Now()
	const sec = model.MediaTicksPerSecond
	s.Devices.Media = model.MediaSession{Source: "fixture", Title: "Local session", Active: true, CanPlay: true, CanSeek: true, Timeline: model.MediaTimeline{Start: 0, End: 100 * sec, MinSeek: 0, MaxSeek: 100 * sec, Position: 20 * sec, Updated: s.Now, Rate: 1}}
	f := e.Render(s, 900, 600, 1.5)
	limit := -1
	for _, r := range f.Scrolls {
		if r.Path == "@panel" {
			limit = r.Limit
		}
	}
	if limit < 1 {
		t.Fatal("missing scroll")
	}
	s.PanelScroll = limit
	f = e.Render(s, 900, 600, 1.5)
	for _, h := range f.Hits {
		if strings.HasPrefix(h.Action, "media:seek:") {
			return
		}
	}
	t.Fatal("short panel media timeline unreachable")
}

func TestCalendarAppOpensCalendarEvenAfterWindowsInbox(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	s := model.New(t.TempDir())
	s.NativeMode = true
	s.Surface = model.SurfaceDock
	s.WindowsInbox.Selected = true
	s.PanelScroll = 4
	s.Act("app:Calendar")
	for _, v := range []struct {
		w, h  int
		scale float64
	}{{900, 600, 1.5}, {1366, 768, 1}} {
		f := e.Render(s, v.w, v.h, v.scale)
		if s.Panel != "Inbox" || s.PanelScroll != 0 || hitCount(f, "month:-1") != 1 || hitCount(f, "timer") != 1 || hitCount(f, "winnotice:windows") != 0 || hitCount(f, "inbox-calendar") != 1 {
			t.Fatal("Calendar app did not open its own page", v)
		}
	}
	s.Act("panel:Inbox") // close
	s.Act("panel:Inbox") // open using the clock, not the Calendar app
	f := e.Render(s, 900, 600, 1.5)
	if s.InboxCalendar || hitCount(f, "winnotice:windows") != 1 || hitCount(f, "timer") != 0 {
		t.Fatal("clock did not return to notification view")
	}
}

func TestIntermediateInboxHasEveryVisibleNoticeAndCalendar(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	s := model.New(t.TempDir())
	s.Surface = model.SurfaceDock
	s.NativeMode = true
	s.Now = time.Date(2026, 12, 31, 12, 0, 0, 0, time.Local)
	s.Month = time.Date(2026, 12, 1, 0, 0, 0, 0, time.Local)
	s.Panel = "Inbox"
	s.Notify("Files", "One", "First sample", "folder-open")
	s.Notify("Notes", "Two", "Second sample", "file")
	f := e.Render(s, 1366, 768, 1.25)
	if hitCount(f, "inbox-calendar") != 1 || hitCount(f, "timer") != 0 {
		t.Fatal("intermediate layout sacrificed notification access")
	}
	for _, n := range s.Inbox.Entries {
		if hitCount(f, fmt.Sprintf("notice:%d", n.ID)) != 1 {
			t.Fatal("local notice hidden", n.ID)
		}
	}
	s.WindowsInbox.Selected = true
	s.WindowsInbox.Enabled = true
	s.WindowsInbox.Loaded = true
	s.WindowsInbox.Rows = []model.WindowsNotice{
		{ID: 31, App: "Example", Title: "One"},
		{ID: 32, App: "Example", Title: "Two"},
		{ID: 33, App: "Example", Title: "Three"},
	}
	f = e.Render(s, 1366, 768, 1.25)
	if hitCount(f, "inbox-calendar") != 1 || hitCount(f, "winnotice:refresh") != 1 || hitCount(f, "winnotice:disconnect") != 1 {
		t.Fatal("intermediate Windows layout has no Calendar path")
	}
	for _, n := range s.WindowsInbox.Rows {
		if hitCount(f, fmt.Sprintf("winnotice:remove:%d", n.ID)) != 1 {
			t.Fatal("Windows notice hidden", n.ID)
		}
	}
	s.Act("inbox-calendar")
	f = e.Render(s, 1366, 768, 1.25)
	if hitCount(f, "timer") != 1 || hitCount(f, "month:1") != 1 || hitCount(f, "winnotice:disconnect") != 0 {
		t.Fatal("calendar page retains old controls")
	}
}

func TestShortWindowsInboxFitsTwoCompleteRows(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	s := model.New(t.TempDir())
	s.Surface = model.SurfaceDock
	s.NativeMode = true
	s.Panel = "Inbox"
	s.WindowsInbox.Selected = true
	s.WindowsInbox.Enabled = true
	s.WindowsInbox.Loaded = true
	s.WindowsInbox.Rows = []model.WindowsNotice{
		{ID: 41, App: "Example", Title: "One"},
		{ID: 42, App: "Example", Title: "Two"},
		{ID: 43, App: "Example", Title: "Three"},
	}
	f := e.Render(s, 900, 600, 1.5)
	if hitCount(f, "winnotice:remove:41") != 1 || hitCount(f, "winnotice:remove:42") != 1 || hitCount(f, "winnotice:remove:43") != 0 {
		t.Fatal("a full row fits but was omitted")
	}
	var limit int
	for _, r := range f.Scrolls {
		if r.Path == "@panel" {
			limit = r.Limit
		}
	}
	if limit != 1 {
		t.Fatal("wrong scroll range", limit)
	}
	s.PanelScroll = limit
	f = e.Render(s, 900, 600, 1.5)
	if hitCount(f, "winnotice:remove:43") != 1 {
		t.Fatal("final notification inaccessible")
	}
}
