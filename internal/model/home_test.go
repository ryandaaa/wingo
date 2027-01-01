package model

import (
	"os"
	"path/filepath"
	"testing"
)

func TestHomeSearchFiltersOnlyVisiblePlacesAndRecent(t *testing.T) {
	root, err := SampleRoot()
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(root)
	s := New(root)
	s.Window = "Files"
	for _, rel := range []string{"Documents/Sprint notes.txt", "Downloads/Notes.txt", "Documents/README.md"} {
		p := filepath.Join(root, filepath.FromSlash(rel))
		info, err := os.Stat(p)
		if err != nil {
			t.Fatal(err)
		}
		s.RecordRecent(p, s.Now, info.Size(), true)
	}
	// Ensure a stale external record cannot be presented by this scoped home.
	extern := filepath.Join(t.TempDir(), "Notes external.txt")
	s.Recent = append(s.Recent, extern)
	p, r := s.HomeItems()
	if len(p) != 6 || len(r) != 3 {
		t.Fatalf("scope wrong %v %v", p, r)
	}
	s.Explorer.Tab().Query = "DOWN"
	p, r = s.HomeItems()
	if len(p) != 1 || p[0].Name != "Downloads" || len(r) != 0 {
		t.Fatalf("place search %v %v", p, r)
	}
	s.Explorer.Tab().Query = "notes"
	p, r = s.HomeItems()
	if len(p) != 0 || len(r) != 2 {
		t.Fatalf("recent search %v %v", p, r)
	}
	s.RecentManaged = true
	s.RecentAllowed = false
	_, r = s.HomeItems()
	if len(r) != 0 {
		t.Fatal("privacy-disabled recent leaked")
	}
	s.Explorer.Tab().Query = "nonexistent"
	p, r = s.HomeItems()
	if len(p) != 0 || len(r) != 0 {
		t.Fatal("false match")
	}
	s.Explorer.Tab().Current.Scroll = 3
	s.Act("clear:file")
	if s.Explorer.Tab().Query != "" || s.Explorer.Tab().Current.Scroll != 0 {
		t.Fatal("clear did not reset home")
	}
}
