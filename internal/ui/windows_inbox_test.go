package ui

import (
	"bytes"
	"testing"
	"time"

	"github.com/ryandaaa/wingo/internal/model"
)

func TestWindowsInboxConsentAndCompactActions(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	s := model.New(t.TempDir())
	s.NativeMode = true
	s.Surface = model.SurfaceDock
	s.Panel = "Inbox"
	s.WindowsInbox.Selected = true
	for _, d := range [][3]float64{{1366, 768, 1}, {1280, 720, 1.5}, {800, 600, 1}} {
		f := e.Render(s, int(d[0]), int(d[1]), d[2])
		actions := map[string]bool{}
		for _, hit := range f.Hits {
			actions[hit.Action] = true
		}
		if !actions["winnotice:connect"] || !actions["winnotice:local"] || !actions["winnotice:settings"] || actions["notice:clear"] {
			t.Fatalf("consent inaccessible %v", d)
		}
		s.WindowsInbox.Enabled = true
		s.WindowsInbox.SetRows([]model.WindowsNotice{{ID: 7, Created: 7, App: "Example", Title: "Demo", Body: "Test"}}, false)
		f = e.Render(s, int(d[0]), int(d[1]), d[2])
		actions = map[string]bool{}
		for _, hit := range f.Hits {
			actions[hit.Action] = true
		}
		if !actions["winnotice:remove:7"] || !actions["winnotice:disconnect"] || actions["notice:clear"] {
			t.Fatalf("connected actions inaccessible %v", d)
		}
		s.WindowsInbox.Enabled = false
		s.WindowsInbox.ClearRows()
	}
}
func TestPrivateInboxNoClosingFrame(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	s := model.New(t.TempDir())
	s.NativeMode = true
	s.Surface = model.SurfaceDock
	s.WindowsInbox.Selected = true
	now := time.Unix(0, 0)
	var motion model.MotionController
	s.Motion, _ = motion.Sync(now, "", "", "", "", false, false)
	base := e.Render(s, 900, 600, 1)
	s.Panel = "Inbox"
	s.WindowsInbox.Enabled = true
	s.WindowsInbox.SetRows([]model.WindowsNotice{{ID: 1, Created: 1, App: "Example", Title: "Private fixture"}}, false)
	s.Motion, _ = motion.Sync(now, "Inbox", "", "", "", false, false)
	s.Motion, _ = motion.Sync(now.Add(time.Second), "Inbox", "", "", "", false, false)
	e.Render(s, 900, 600, 1)
	if e.panelLastName != "Inbox" {
		t.Fatal("missing initial frame")
	}
	saved := e.panelLast
	e.ForgetPanel("Inbox")
	if !bytes.Equal(saved.Pix, make([]byte, len(saved.Pix))) {
		t.Fatal("private cached pixels retained")
	}
	s.WindowsInbox.ClearRows()
	s.Panel = ""
	s.Motion, _ = motion.Sync(now.Add(1100*time.Millisecond), "", "", "", "", false, false)
	closed := e.Render(s, 900, 600, 1)
	if !bytes.Equal(base.Image.Pix, closed.Image.Pix) {
		t.Fatal("private outgoing image visible")
	}
}
