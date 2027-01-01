package model

import "testing"

func TestFilesSidebarWidthAndPreferences(t *testing.T) {
	s := New(t.TempDir())
	if s.EffectiveFilesSidebar(1038) != 186 {
		t.Fatal(s.EffectiveFilesSidebar(1038))
	}
	s.ResizeFilesSidebar(500, 690)
	if s.FilesSidebarWidth > 276 || s.FilesSidebarWidth < 132 {
		t.Fatal(s.FilesSidebarWidth)
	}
	s.Act("sidebar:toggle")
	if s.EffectiveFilesSidebar(690) != 0 {
		t.Fatal("collapse")
	}
	p := s.Preferences()
	next := New(t.TempDir())
	next.ApplyPreferences(p)
	if !next.FilesSidebarHidden || next.FilesSidebarWidth != s.FilesSidebarWidth {
		t.Fatal("preferences lost")
	}
	next.Act("sidebar:toggle")
	if next.EffectiveFilesSidebar(690) != s.FilesSidebarWidth {
		t.Fatal("restore width")
	}
}
