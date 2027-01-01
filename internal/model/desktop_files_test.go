package model

import (
	"path/filepath"
	"testing"
)

func TestOverlayDesktopFilesBoundedScopedAndRepositioned(t *testing.T) {
	root := t.TempDir()
	s := New(root)
	s.Surface = SurfaceDesktop
	a := Entry{Path: filepath.Join(root, "Meeting notes.txt"), Name: "Meeting notes.txt"}
	b := Entry{Path: filepath.Join(root, "Design"), Name: "Design", Dir: true}
	s.SetDesktopFiles([]string{root}, []Entry{a, b, a, {Path: filepath.Join(t.TempDir(), "outside.txt"), Name: "outside.txt"}, {Path: filepath.Join(root, "desktop.ini"), Name: "desktop.ini"}}, false)
	if len(s.DesktopFiles) != 2 {
		t.Fatal(s.DesktopFiles)
	}
	all := s.DesktopRects(1366, 768)
	if len(all) != 5 {
		t.Fatal(all)
	}
	id := DesktopFileID(a.Path)
	if !s.HasDesktopIcon(id) || s.DesktopIconAction(id) != "desktop-file:open:"+id {
		t.Fatal("file not tracked")
	}
	if s.HasDesktopIcon(DesktopFileID(filepath.Join(t.TempDir(), "not observed"))) {
		t.Fatal("unobserved identity accepted")
	}
	if !s.MoveDesktopIcon(id, all[0].Rect.X, all[0].Rect.Y, 1366, 768) || !s.CommitDesktopIcon(1366, 768) {
		t.Fatal("desktop placement")
	}
	got := s.DesktopRects(1366, 768)
	for i, x := range got {
		for j, y := range got {
			if i != j && x.Rect == y.Rect {
				t.Fatal("overlap", x, y)
			}
		}
	}
	saved := s.Preferences()
	if _, ok := saved.DesktopPositions[id]; !ok {
		t.Fatal("layout preference lost")
	}
	if _, ok := saved.DesktopPositions[a.Path]; ok {
		t.Fatal("persisted absolute file path")
	}
	s.Surface = SurfacePreview
	if s.HasDesktopIcon(id) || len(s.DesktopRects(1366, 768)) != 3 {
		t.Fatal("preview leaked actual desktop entries")
	}
}
