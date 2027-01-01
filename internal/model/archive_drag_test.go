package model

import (
	"archive/zip"
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestArchiveDragPlanAndContext(t *testing.T) {
	a := Archive{Path: "sample.zip", Folder: "test", Entries: []ArchiveEntry{{Name: "test/a.txt", Size: 12}, {Name: "test/b.txt", Size: 14}, {Name: "other/x.txt", Size: 20}, {Name: "test/sub", Directory: true}, {Name: "test/sub/x.txt", Size: 15}}}
	a.Select("a.txt", false, false)
	a.Select("b.txt", true, false)
	ids, e := a.ArchiveDragPlan("a.txt")
	if e != nil || len(ids) != 2 {
		t.Fatal(ids, e)
	}
	ids, e = a.ArchiveDragPlan("sub")
	if e != nil || len(ids) != 1 || ids[0] != "test/sub" {
		t.Fatal(ids, e)
	}
	if _, e = a.ArchiveDragPlan("../other"); e == nil {
		t.Fatal("unsafe row")
	}
	s := New(t.TempDir())
	s.Window = "Archive"
	s.Archive = a
	s.Context("archive:select:sub", 10, 20)
	if len(s.Menu.Items) != 4 || s.Menu.Items[0].Action != "archive:folder:sub" {
		t.Fatal(s.Menu)
	}
	s.Context("archive:select:b.txt", 10, 20)
	if len(s.Menu.Items) != 3 || len(s.Archive.SelectedPaths()) != 1 || s.Archive.SelectedPaths()[0] != "test/b.txt" {
		t.Fatal(s.Menu, s.Archive.SelectedPaths())
	}
	a.Entries[0].Size = MaxArchiveDragBytes + 1
	if _, e = a.ArchiveDragPlan("a.txt"); e == nil {
		t.Fatal("oversized selection accepted")
	}
}

func TestArchivePreparedDragRealZIP(t *testing.T) {
	source := filepath.Join(t.TempDir(), "sample.zip")
	f, e := os.Create(source)
	if e != nil {
		t.Fatal(e)
	}
	z := zip.NewWriter(f)
	for _, name := range []string{"folder/a.txt", "folder/b.txt", "folder/sub/c.txt", "other/outside.txt"} {
		w, e := z.Create(name)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = w.Write([]byte(name)); e != nil {
			t.Fatal(e)
		}
	}
	if e = z.Close(); e != nil {
		t.Fatal(e)
	}
	f.Close()
	ids := []string{"folder/a.txt", "folder/sub"}
	dest, e := ExtractArchiveSelectionObserved(context.Background(), source, t.TempDir(), ids, nil)
	if e != nil {
		t.Fatal(e)
	}
	parent, entries, e := ArchiveDragPreparedEntries(dest, "folder", ids)
	if e != nil || len(entries) != 2 || entries[0].Name != "a.txt" || !entries[1].Dir {
		t.Fatal(parent, entries, e)
	}
	if _, e = os.Stat(filepath.Join(parent, "b.txt")); !os.IsNotExist(e) {
		t.Fatal("unselected entry extracted")
	}
	if b, e := os.ReadFile(filepath.Join(entries[1].Path, "c.txt")); e != nil || string(b) != "folder/sub/c.txt" {
		t.Fatal(b, e)
	}
	if _, _, e = ArchiveDragPreparedEntries(dest, "folder", []string{"other/outside.txt"}); e == nil {
		t.Fatal("accepted non-sibling")
	}
	if _, _, e = ArchiveDragPreparedEntries(dest, "../other", ids); e == nil {
		t.Fatal("accepted traversal")
	}
	if _, e = os.Stat(source); e != nil {
		t.Fatal("source removed")
	}
}
