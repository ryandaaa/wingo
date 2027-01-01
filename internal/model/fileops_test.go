package model

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestFileOperations(t *testing.T) {
	root := t.TempDir()
	for _, n := range []string{"A", "B", "Recycle Bin"} {
		if err := os.Mkdir(filepath.Join(root, n), 0700); err != nil {
			t.Fatal(err)
		}
	}
	a, b := filepath.Join(root, "A"), filepath.Join(root, "B")
	src := filepath.Join(a, "test.txt")
	os.WriteFile(src, []byte("hello"), 0600)
	e := NewExplorer(root)
	e.Go(a)
	e.Select(src)
	if err := e.Copy(false); err != nil {
		t.Fatal(err)
	}
	e.Go(b)
	if err := e.Paste(); err != nil {
		t.Fatal(err)
	}
	dst := filepath.Join(b, "test.txt")
	v, err := os.ReadFile(dst)
	if err != nil || string(v) != "hello" {
		t.Fatal("copy mismatch", err)
	}
	if e.Paste() == nil {
		t.Fatal("overwrote existing")
	}
	if err = e.Rename("renamed.txt"); err != nil {
		t.Fatal(err)
	}
	dst = filepath.Join(b, "renamed.txt")
	if err = e.Recycle(); err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(dst); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("not moved")
	}
	e.Go(filepath.Join(root, "Recycle Bin"))
	e.Select(filepath.Join(root, "Recycle Bin", "renamed.txt"))
	if err = e.Restore(); err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(dst); err != nil {
		t.Fatal(err)
	}
	e.Go(a)
	e.Select(src)
	if err = e.Copy(true); err != nil {
		t.Fatal(err)
	}
	e.Go(b)
	if err = e.Paste(); err != nil {
		t.Fatal(err)
	}
	if err = e.UndoMove(); err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(src); err != nil {
		t.Fatal("undo failed")
	}
}
func TestValidNames(t *testing.T) {
	for _, v := range []string{"CON", "aux.txt", "NUL", "COM1.txt", "..", "x/y", "x\\y", "a.", "a ", "a:b"} {
		if validName(v) {
			t.Fatal("accepted", v)
		}
	}
	if !validName("Budget 2027.xlsx") {
		t.Fatal("valid rejected")
	}
}

func TestReadOnlyDoesNotMutate(t *testing.T) {
	root := t.TempDir()
	p := filepath.Join(root, "orig.txt")
	if err := os.WriteFile(p, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	e := NewExplorer(root)
	e.ReadOnly = true
	e.Jump(root)
	e.Select(p)
	for _, f := range []func() error{func() error { return e.NewFolder("new") }, func() error { return e.Rename("other.txt") }, e.Recycle, e.Restore, e.Paste, func() error { return e.Copy(true) }} {
		if f() == nil {
			t.Fatal("read-only mutation accepted")
		}
	}
	b, err := os.ReadFile(p)
	if err != nil || string(b) != "original" {
		t.Fatal("modified source", err)
	}
}
func TestExternalImportCopiesOnly(t *testing.T) {
	root := t.TempDir()
	ext := t.TempDir()
	p := filepath.Join(ext, "source.txt")
	os.WriteFile(p, []byte("hello"), 0600)
	e := NewExplorer(root)
	e.Jump(root)
	if err := e.Import([]string{p}); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(root, "source.txt"))
	if err != nil || string(b) != "hello" {
		t.Fatal("copy failed")
	}
	if _, err := os.Stat(p); err != nil {
		t.Fatal("source was removed")
	}
	if e.Import([]string{p}) == nil {
		t.Fatal("overwrote")
	}
}
