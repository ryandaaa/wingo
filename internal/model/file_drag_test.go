package model

import (
	"path/filepath"
	"testing"
)

func TestFileDragSelectionScope(t *testing.T) {
	root := t.TempDir()
	a := filepath.Join(root, "a.txt")
	b := filepath.Join(root, "b.txt")
	link := filepath.Join(root, "link")
	rows := []Entry{{Path: a}, {Path: b}, {Path: link, Link: true}}
	got, e := FileDragEntries(root, b, []string{a, b}, rows)
	if e != nil || len(got) != 2 {
		t.Fatal(got, e)
	}
	got, e = FileDragEntries(root, a, []string{b}, rows)
	if e != nil || len(got) != 1 || got[0].Path != a {
		t.Fatal(got, e)
	}
	for _, paths := range [][]string{{a, link}, {a, filepath.Join(filepath.Dir(root), "outside")}, {a, a}} {
		if _, e := FileDragEntries(root, a, paths, rows); e == nil {
			t.Fatal("unsafe selection accepted", paths)
		}
	}
}
