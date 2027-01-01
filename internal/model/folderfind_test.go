package model

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"
)

func TestFolderFindScopeAndSelectionSafety(t *testing.T) {
	s := New(t.TempDir())
	s.NativeMode = true
	s.Explorer.Async = true
	s.Window = "Files"
	s.Explorer.Jump(s.Explorer.Root)
	s.Explorer.Tab().Query = "report"
	s.Explorer.Select(filepath.Join(s.Explorer.Root, "old"))
	k, ok := s.BeginFolderFind()
	if !ok || !s.FolderFindActive() || s.Explorer.CanEdit() || len(s.Explorer.SelectedPaths()) != 0 {
		t.Fatal("unsafe or unavailable folder search")
	}
	rows := []IndexEntry{{Path: filepath.Join(s.Explorer.Root, "sub", "report"), Name: "report"}, {Path: filepath.Join(t.TempDir(), "outside"), Name: "outside"}}
	if !s.ApplyFolderFind(k, rows, IndexProgress{2, 3, 1}, false, "") || len(s.FolderFind.Rows) != 1 || !s.FolderFindContains(rows[0].Path) {
		t.Fatal(s.FolderFind)
	}
	s.Explorer.Tab().Query = "other"
	if s.ApplyFolderFind(k, rows, IndexProgress{}, false, "") || s.FolderFindContains(rows[0].Path) {
		t.Fatal("stale search accepted")
	}
	s.EndFolderFind()
	if !s.Explorer.CanEdit() {
		t.Fatal("editing not restored after search")
	}
}

func TestFolderFindNamesNearestAndWildcard(t *testing.T) {
	root := t.TempDir()
	idx := FileIndex{Root: root, Entries: []IndexEntry{
		{Name: "ARCHIVE.txt", Path: filepath.Join(root, "report", "ARCHIVE.txt")},
		{Name: "Report.pdf", Path: filepath.Join(root, "a", "Report.pdf")},
		{Name: "Report old.pdf", Path: filepath.Join(root, "Report old.pdf")},
		{Name: "Report.pdf", Path: filepath.Join(root, "a", "deep", "Report.pdf")},
		{Name: "Report.pdf", Path: filepath.Join(t.TempDir(), "Report.pdf")},
	}}
	rows, err := idx.QueryFolderNames(context.Background(), "report", 512)
	if err != nil || len(rows) != 3 || rows[0].Name != "Report old.pdf" || filepath.Dir(rows[1].Path) != filepath.Join(root, "a") {
		t.Fatal(rows, err)
	}
	rows, err = idx.QueryFolderNames(context.Background(), "report.???", 512)
	if err != nil || len(rows) != 2 {
		t.Fatal(rows, err)
	}
	rows, _ = idx.QueryFolderNames(context.Background(), "*.txt", 512)
	if len(rows) != 1 || rows[0].Name != "ARCHIVE.txt" {
		t.Fatal(rows)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err = idx.QueryFolderNames(ctx, "*", 512); err == nil {
		t.Fatal("cancel ignored")
	}
}

func BenchmarkFolderFind250k(b *testing.B) {
	root := b.TempDir()
	idx := FileIndex{Root: root, Entries: make([]IndexEntry, 250000)}
	for n := range idx.Entries {
		name := fmt.Sprintf("report-%06d.txt", n)
		idx.Entries[n] = IndexEntry{Name: name, Path: filepath.Join(root, "documents", fmt.Sprintf("folder-%d", n%20), name), lowerName: name}
	}
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		rows, err := idx.QueryFolderNames(context.Background(), "report-12*.txt", 512)
		if err != nil || len(rows) != 512 {
			b.Fatal(err, len(rows))
		}
	}
}
