package ui

import (
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
	"strings"
	"testing"
	"time"
)

func pixelRegion(t *testing.T, f Frame, path string) ScrollRegion {
	t.Helper()
	for _, r := range f.Scrolls {
		if r.Path == path {
			return r
		}
	}
	t.Fatal("missing scroll", path)
	return ScrollRegion{}
}
func TestPixelScrollLauncherAndNotesClipAndReachEnd(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	for _, scale := range []float64{1, 1.25, 1.5} {
		s := model.New(t.TempDir())
		s.Surface = model.SurfaceDock
		s.Act("panel:All apps")
		s.Apps = nil
		for i := 0; i < 40; i++ {
			s.Apps = append(s.Apps, model.App{Name: fmt.Sprintf("App %02d", i), Icon: "shapes", Color: "#d7c6ff"})
		}
		f := e.Render(s, int(1366*scale), int(768*scale), scale)
		r := pixelRegion(t, f, "@all-apps")
		before := hitRect(t, f, "app:App 03")
		s.PanelScroll = 11
		f = e.Render(s, int(1366*scale), int(768*scale), scale)
		after := hitRect(t, f, "app:App 03")
		if before.Y-after.Y != 11 {
			t.Fatal("app did not follow pixel", before, after)
		}
		s.PanelScroll = r.Limit
		f = e.Render(s, int(1366*scale), int(768*scale), scale)
		hitRect(t, f, "app:App 39")
		for _, h := range f.Hits {
			if strings.HasPrefix(h.Action, "app:") && (h.Rect.Y < r.Rect.Y || h.Rect.Bottom() > r.Rect.Bottom()+.001) {
				t.Fatal("app hit escaped", h)
			}
		}
		s = model.New(t.TempDir())
		s.Surface = model.SurfaceWindow
		s.Window = "Notes"
		s.NoteSpace = NotesFixture(time.Now())
		for i := 0; i < 30; i++ {
			now := time.Now().Add(time.Duration(i) * time.Second)
			id, err := s.NoteSpace.Library.NewNote(now)
			if err != nil {
				t.Fatal(err)
			}
			if err = s.NoteSpace.Library.Edit(id, fmt.Sprintf("Note %02d", i), "Body", "", now); err != nil {
				t.Fatal(err)
			}
		}
		f = e.Render(s, int(1150*scale), int(620*scale), scale)
		r = pixelRegion(t, f, "@notes")
		var act string
		for _, h := range f.Hits {
			if strings.HasPrefix(h.Action, "notes:select:") && h.Rect.Y >= r.Rect.Y+100 {
				act = h.Action
				break
			}
		}
		if act == "" {
			t.Fatal("notes row missing")
		}
		before = hitRect(t, f, act)
		s.NoteSpace.Scroll = 13
		f = e.Render(s, int(1150*scale), int(620*scale), scale)
		after = hitRect(t, f, act)
		if before.Y-after.Y != 13 {
			t.Fatal("note did not follow pixel", before, after)
		}
		s.NoteSpace.Scroll = r.Limit
		f = e.Render(s, int(1150*scale), int(620*scale), scale)
		rows := s.NoteSpace.Rows()
		hitRect(t, f, "notes:select:"+rows[len(rows)-1].ID)
		for _, h := range f.Hits {
			if strings.HasPrefix(h.Action, "notes:select:") && (h.Rect.Y < r.Rect.Y || h.Rect.Bottom() > r.Rect.Bottom()+.001) {
				t.Fatal("note hit escaped", h)
			}
		}
	}
}
