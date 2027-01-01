package model

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestIndexNamesAndLimit(t *testing.T) {
	r := t.TempDir()
	for _, n := range []string{"Report.pdf", "Report.txt", "Other.txt"} {
		os.WriteFile(filepath.Join(r, n), []byte("x"), 0600)
	}
	i := BuildIndex(context.Background(), r, 2)
	if !i.Partial || len(i.Entries) != 2 {
		t.Fatal(i)
	}
	i = BuildIndex(context.Background(), r, 100)
	if i.Partial || len(i.Query("report *.pdf", 10)) != 1 {
		t.Fatal(i.Query("report *.pdf", 10))
	}
}
func TestBoundedRanking(t *testing.T) {
	idx := FileIndex{Entries: []IndexEntry{{Name: "z-report", Path: "z"}, {Name: "report", Path: "a"}, {Name: "report old", Path: "b"}}}
	r := idx.Query("report", 2)
	if len(r) != 2 || r[0].Name != "report" || r[1].Name != "report old" {
		t.Fatal(r)
	}
}

func TestRootedIndexProgressAndCancellation(t *testing.T) {
	root := filepath.Join(t.TempDir(), "unique-root-identifier")
	if err := os.MkdirAll(filepath.Join(root, "documents"), 0700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"notes.md", "report.pdf", "documents/details.txt"} {
		if err := os.WriteFile(filepath.Join(root, name), nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	outsider := t.TempDir()
	if err := os.WriteFile(filepath.Join(outsider, "private.txt"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outsider, filepath.Join(root, "link")); err == nil {
		t.Log("created outside symlink")
	}
	var progress []IndexProgress
	idx := BuildIndexProgress(context.Background(), root, 100, func(p IndexProgress) { progress = append(progress, p) })
	if idx.Err != "" || idx.Partial || len(idx.Entries) != 4 || len(idx.Query("unique-root-identifier", 10)) != 0 || len(idx.Query("documents details", 10)) != 1 || len(idx.Query("private", 10)) != 0 {
		t.Fatalf("unexpected index: %+v", idx)
	}
	if len(progress) < 1 || progress[len(progress)-1].Indexed != 4 {
		t.Fatal(progress)
	}
	c, cancel := context.WithCancel(context.Background())
	got := BuildIndexProgress(c, root, 100, func(p IndexProgress) { cancel() })
	if !got.Canceled || !got.Partial {
		t.Fatal(got)
	}
	if _, err := idx.QueryContext(c, "report", 64); err == nil {
		t.Fatal("query ignored cancellation")
	}
}

func TestIndexQueryRejectsStaleAndOutsideRows(t *testing.T) {
	s := New(t.TempDir())
	s.NativeMode = true
	s.Explorer.Async = true
	s.Query = "read"
	s.Index = FileIndex{Root: s.Explorer.Root, Finished: time.Now()}
	k, ok := s.CurrentIndexQuery()
	if !ok || !s.FileSearchPending() {
		t.Fatal("missing pending")
	}
	s.Query = "report"
	if s.ApplyIndexQuery(k, nil) {
		t.Fatal("stale query accepted")
	}
	k, _ = s.CurrentIndexQuery()
	rows := []IndexEntry{{Name: "README.md", Path: filepath.Join(s.Explorer.Root, "README.md")}, {Name: "outside", Path: filepath.Join(t.TempDir(), "outside")}}
	if !s.ApplyIndexQuery(k, rows) || s.FileSearchPending() || len(s.SearchFiles()) != 1 {
		t.Fatal(s.SearchFiles())
	}
	if s.SearchFiles()[0].Icon != "book-open" {
		t.Fatal(s.SearchFiles())
	}
	s.InvalidateIndex()
	if s.ApplyIndexQuery(k, rows) || len(s.SearchFiles()) != 0 {
		t.Fatal("invalidated rows revived")
	}
}
