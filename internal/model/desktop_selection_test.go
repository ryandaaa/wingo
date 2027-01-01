package model

import (
	"path/filepath"
	"reflect"
	"testing"
)

func TestDesktopMarqueeAndGroupMove(t *testing.T) {
	root := t.TempDir()
	s := New(root)
	s.Surface = SurfaceDesktop
	s.OverlayBrutal = true
	a := Entry{Path: filepath.Join(root, "A.lnk"), Name: "A.lnk"}
	b := Entry{Path: filepath.Join(root, "B.lnk"), Name: "B.lnk"}
	s.SetDesktopFiles([]string{root}, []Entry{a, b}, false)
	ids := []string{DesktopFileID(a.Path), DesktopFileID(b.Path)}
	rects := map[string]Rect{}
	for _, v := range s.DesktopRects(1366, 768) {
		rects[v.ID] = v.Rect
	}
	r1, r2 := rects[ids[0]], rects[ids[1]]
	// Reverse-direction drag, including both file tiles but not other icons.
	if !s.BeginDesktopMarquee(r2.Right()+3, r2.Bottom()+3, false) {
		t.Fatal("marquee refused")
	}
	s.UpdateDesktopMarquee(r1.X-2, r1.Y-2, 1366, 768)
	s.EndDesktopMarquee(false)
	if got := s.DesktopSelectedIDs(); !reflect.DeepEqual(got, ids) {
		t.Fatal("marquee selection", got)
	}
	// Group translation to the next column; relative spacing remains exact.
	if !s.MoveDesktopIcon(ids[0], r1.X+desktopStep, r1.Y, 1366, 768) || len(s.DesktopDragIDs()) != 2 {
		t.Fatal("group preview")
	}
	if !s.CommitDesktopIcon(1366, 768) {
		t.Fatal("group commit")
	}
	for _, v := range s.DesktopRects(1366, 768) {
		if v.ID == ids[0] && v.Rect.X != r1.X+desktopStep {
			t.Fatal("first move", v)
		}
		if v.ID == ids[1] && v.Rect.X != r2.X+desktopStep {
			t.Fatal("second move", v)
		}
	}
	s.SelectDesktopIcon(ids[0], true)
	if s.DesktopIsSelected(ids[0]) || !s.DesktopIsSelected(ids[1]) {
		t.Fatal("Ctrl toggle")
	}
	// Cancellation restores previous selection and doesn't persist rectangle.
	s.BeginDesktopMarquee(0, 100, false)
	s.UpdateDesktopMarquee(500, 700, 1366, 768)
	s.EndDesktopMarquee(true)
	if got := s.DesktopSelectedIDs(); len(got) != 1 || got[0] != ids[1] {
		t.Fatal("cancel", got)
	}
}
func TestDesktopGroupPreferenceMergeOnlyNamedIcons(t *testing.T) {
	base := Preferences{DesktopPositions: map[string]DesktopCell{"bin": {1, 2}, "pc": {2, 3}, "studio": {7, 7}}}
	desired := Preferences{DesktopPositions: map[string]DesktopCell{"bin": {3, 4}, "pc": {4, 5}, "studio": {0, 0}}}
	out := MergePreferences(base, desired, "desktop:move-group:bin,pc")
	if out.DesktopPositions["bin"] != (DesktopCell{3, 4}) || out.DesktopPositions["pc"] != (DesktopCell{4, 5}) || out.DesktopPositions["studio"] != (DesktopCell{7, 7}) {
		t.Fatal(out)
	}
}
