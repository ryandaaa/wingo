package model

import (
	"path/filepath"
	"reflect"
	"testing"
)

func TestDesktopIconSizeGridAndGroupDrag(t *testing.T) {
	s := New(t.TempDir())
	s.Surface = SurfaceDesktop
	s.OverlayBrutal = true
	for _, size := range []string{"small", "medium", "large"} {
		s.DesktopIconSize = size
		s.DesktopPositions = nil
		rs := s.DesktopRects(1100, 650)
		if len(rs) < 3 {
			t.Fatal("desktop missing icons", size)
		}
		f := s.DesktopIconFactor()
		for i, r := range rs {
			if r.Rect.W != desktopW*f || r.Rect.H != desktopH*f || r.Rect.Y < TopBarHeight || r.Rect.Right() > 1100 || r.Rect.Bottom() > 650 {
				t.Fatal("bad scaled rectangle", size, r)
			}
			for j := 0; j < i; j++ {
				if intersectsDesktop(r.Rect, rs[j].Rect) {
					t.Fatal("scaled cells overlap", size)
				}
			}
		}
		s.SetDesktopSelection([]string{rs[0].ID, rs[1].ID})
		if !s.MoveDesktopIcon(rs[0].ID, rs[0].Rect.X+desktopStep*f, rs[0].Rect.Y, 1100, 650) || !s.CommitDesktopIcon(1100, 650) {
			t.Fatal("scaled group drag failed", size)
		}
		next := s.DesktopRects(1100, 650)
		if next[0].Rect.X != rs[0].Rect.X+desktopStep*f || next[1].Rect.X != rs[1].Rect.X+desktopStep*f {
			t.Fatal("scaled group translation failed", size, next)
		}
		s.SetDesktopSelection(nil)
		if !s.BeginDesktopMarquee(next[0].Rect.X-1, next[0].Rect.Y-1, false) {
			t.Fatal("marquee failed")
		}
		s.UpdateDesktopMarquee(next[0].Rect.Right()+1, next[0].Rect.Bottom()+1, 1100, 650)
		if !s.DesktopIsSelected(next[0].ID) {
			t.Fatal("marquee missed scaled icon", size)
		}
		s.EndDesktopMarquee(false)
	}
}
func TestDesktopIconSizePersistsWithoutReplacingLayout(t *testing.T) {
	cfg := filepath.Join(t.TempDir(), "settings.json")
	before := Preferences{Dark: true, DesktopPositions: map[string]DesktopCell{"pc": {2, 3}}}
	if e := SavePreferences(cfg, before); e != nil {
		t.Fatal(e)
	}
	_, _, e := ApplyDesktopCheckpoint(cfg, "desktop:save-layout", before, before.DesktopPositions)
	if e != nil {
		t.Fatal(e)
	}
	_, c, e := ApplyDesktopCheckpoint(cfg, "desktop:icon-size:large", before, nil)
	if e != nil || c.IconSize != "large" || !reflect.DeepEqual(c.Saved.Positions, before.DesktopPositions) {
		t.Fatal("size mutated saved positions", e, c)
	}
	p, e := LoadPreferences(cfg)
	if e != nil || !reflect.DeepEqual(p, before) {
		t.Fatal("size mutated other prefs", p, e)
	}
	_, c, e = ApplyDesktopCheckpoint(cfg, "desktop:restore-layout", p, nil)
	if e != nil || c.IconSize != "large" {
		t.Fatal("restore erased size", e)
	}
	if _, _, e = ApplyDesktopCheckpoint(cfg, "desktop:icon-size:invalid", p, nil); e == nil {
		t.Fatal("invalid size accepted")
	}
}
