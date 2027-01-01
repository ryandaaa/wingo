package model

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBatchOperations(t *testing.T) {
	r := t.TempDir()
	for _, d := range []string{"A", "B", "Recycle Bin"} {
		os.Mkdir(filepath.Join(r, d), 0700)
	}
	e := NewExplorer(r)
	a, b := filepath.Join(r, "A"), filepath.Join(r, "B")
	f, g := filepath.Join(a, "one.txt"), filepath.Join(a, "two.txt")
	os.WriteFile(f, []byte("one"), 0600)
	os.WriteFile(g, []byte("two"), 0600)
	e.Jump(a)
	e.Select(f)
	e.SelectModified(g, false, true)
	if len(e.SelectedPaths()) != 2 {
		t.Fatal(e.SelectedPaths())
	}
	if err := e.Copy(true); err != nil {
		t.Fatal(err)
	}
	e.Go(b)
	if err := e.Paste(); err != nil {
		t.Fatal(err)
	}
	if len(e.SelectedPaths()) != 2 {
		t.Fatal(e.SelectedPaths())
	}
	if err := e.UndoMove(); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{f, g} {
		if _, err := os.Stat(p); err != nil {
			t.Fatal(err)
		}
	}
	e.Jump(a)
	e.SelectAllPaths()
	if err := e.Recycle(); err != nil {
		t.Fatal(err)
	}
	e.Go(filepath.Join(r, "Recycle Bin"))
	e.SelectAllPaths()
	if err := e.Restore(); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{f, g} {
		if _, err := os.Stat(p); err != nil {
			t.Fatal(err)
		}
	}
}
func TestBatchConflictLeavesOriginals(t *testing.T) {
	r := t.TempDir()
	a, b := filepath.Join(r, "A"), filepath.Join(r, "B")
	os.Mkdir(a, 0700)
	os.Mkdir(b, 0700)
	f, g := filepath.Join(a, "one"), filepath.Join(a, "two")
	os.WriteFile(f, []byte("original"), 0600)
	os.WriteFile(g, []byte("two"), 0600)
	os.WriteFile(filepath.Join(b, "two"), []byte("existing"), 0600)
	e := NewExplorer(r)
	e.Jump(a)
	e.SelectAllPaths()
	if err := e.Copy(true); err != nil {
		t.Fatal(err)
	}
	e.Go(b)
	if e.Paste() == nil {
		t.Fatal("overwrote")
	}
	if _, err := os.Stat(f); err != nil {
		t.Fatal("source unexpectedly moved")
	}
	if _, err := os.Stat(g); err != nil {
		t.Fatal(err)
	}
}
