package model

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestAsyncListingGeneration(t *testing.T) {
	root := t.TempDir()
	os.WriteFile(filepath.Join(root, "file.txt"), []byte("a"), 0600)
	e := NewExplorer(root)
	e.Async = true
	if _, err := e.Read(root, ""); !errors.Is(err, ErrLoading) {
		t.Fatal(err)
	}
	q := e.TakeRequests()
	if len(q) != 1 {
		t.Fatal(q)
	}
	e.InvalidateListings()
	if e.ApplyListing(ReadListing(q[0])) {
		t.Fatal("stale result was applied")
	}
	e.Read(root, "")
	q = e.TakeRequests()
	if len(q) != 1 || !e.ApplyListing(ReadListing(q[0])) {
		t.Fatal("result rejected")
	}
	entries, err := e.Read(root, "file")
	if err != nil || len(entries) != 1 {
		t.Fatal(entries, err)
	}
}

func TestListingSortCacheAndRefresh(t *testing.T) {
	root := t.TempDir()
	os.Mkdir(filepath.Join(root, "folder"), 0700)
	os.WriteFile(filepath.Join(root, "a.txt"), []byte("a"), 0600)
	os.WriteFile(filepath.Join(root, "b.png"), []byte("larger"), 0600)
	e := NewExplorer(root)
	e.Jump(root)
	e.Async = true
	e.Read(root, "")
	q := e.TakeRequests()
	e.ApplyListing(ReadListing(q[0]))
	rows, _ := e.Read(root, "")
	if len(rows) != 3 || rows[0].Name != "folder" || rows[1].Name != "a.txt" {
		t.Fatal(rows)
	}
	e.SortBy("Size")
	rows, _ = e.Read(root, "")
	if rows[0].Name != "folder" || rows[1].Name != "b.png" {
		t.Fatal(rows)
	}
	e.SortBy("Size")
	rows, _ = e.Read(root, "")
	if rows[1].Name != "a.txt" {
		t.Fatal(rows)
	}
	e.SortBy("Name")
	rows, _ = e.Read(root, ".png")
	if len(rows) != 1 || rows[0].Name != "b.png" {
		t.Fatal(rows)
	}
	if v, ok := e.EntryAt(filepath.Join(root, "b.png")); !ok || !v.InfoKnown || v.Size != 6 || v.Kind() != "PNG file" {
		t.Fatal(v)
	}
	if len(e.sorted) > 12 {
		t.Fatal("cache cap")
	}
	os.WriteFile(filepath.Join(root, "c.txt"), []byte("new"), 0600)
	e.InvalidateListings()
	if _, e := e.Read(root, ""); !errors.Is(e, ErrLoading) {
		t.Fatal("stale sorted cache")
	}
	q = e.TakeRequests()
	e.ApplyListing(ReadListing(q[0]))
	rows, _ = e.Read(root, "")
	if len(rows) != 4 {
		t.Fatal(rows)
	}
}

func TestNaturalSortingAndTabIsolation(t *testing.T) {
	root := t.TempDir()
	os.Mkdir(filepath.Join(root, "z folder"), 0700)
	for _, name := range []string{"file10.txt", "file2.txt", "file02.txt", "file123456789012345678901.txt"} {
		if err := os.WriteFile(filepath.Join(root, name), nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	e := NewExplorer(root)
	e.Jump(root)
	e.Async = true
	e.Read(root, "")
	e.ApplyListing(ReadListing(e.TakeRequests()[0]))
	assert := func(want ...string) {
		t.Helper()
		rows, err := e.Read(root, "")
		if err != nil || len(rows) != len(want) {
			t.Fatal(rows, err)
		}
		for i, v := range rows {
			if v.Name != want[i] {
				t.Fatalf("index %d: got %q want %q", i, v.Name, want[i])
			}
		}
	}
	assert("z folder", "file2.txt", "file02.txt", "file10.txt", "file123456789012345678901.txt")
	e.NewTab()
	e.SortBy("Folders first")
	assert("file2.txt", "file02.txt", "file10.txt", "file123456789012345678901.txt", "z folder")
	e.SortBy("Descending")
	assert("z folder", "file123456789012345678901.txt", "file10.txt", "file02.txt", "file2.txt")
	e.SelectTab(0)
	assert("z folder", "file2.txt", "file02.txt", "file10.txt", "file123456789012345678901.txt")
	e.SelectTab(1)
	if e.FoldersFirst() || !e.SortDescending() {
		t.Fatal("tab sorting leaked")
	}
}
