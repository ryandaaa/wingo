package model

import "testing"

func TestFilesTabRailPreferenceScoped(t *testing.T) {
	s := New(t.TempDir())
	s.Act("tabs:collapse")
	if s.FilesTabRailWidth(1300) != 58 || s.FilesSidebarHidden {
		t.Fatal("collapse affected sidebar")
	}
	base := Preferences{FilesSidebarWidth: 200, Dark: true}
	merged := MergePreferences(base, s.Preferences(), "tabs:collapse")
	if merged.FilesSidebarWidth != 200 || !merged.Dark || merged.FilesTabRailMode != "compact" {
		t.Fatal("tab rail changed unrelated preference")
	}
	next := New(t.TempDir())
	next.ApplyPreferences(merged)
	if next.FilesTabRailWidth(1500) != 58 {
		t.Fatal("collapsed preference not restored")
	}
	next.Act("tabs:expand")
	if next.FilesTabRailWidth(690) != 116 || next.FilesTabRailWidth(480) != 58 {
		t.Fatal("responsive expansion failed")
	}
	next.ApplyPreferences(Preferences{FilesTabRailMode: "unknown"})
	if next.FilesTabRailMode != "" || next.FilesTabRailWidth(690) != 58 {
		t.Fatal("invalid mode failed to return to auto")
	}
}
