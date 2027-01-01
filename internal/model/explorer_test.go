package model

import (
	"os"
	"path/filepath"
	"testing"
)

func TestHistoryIndependent(t *testing.T) {
	root := t.TempDir()
	a := filepath.Join(root, "A")
	b := filepath.Join(a, "Design")
	c := filepath.Join(root, "B", "Design")
	e := NewExplorer(root)
	e.Go(a)
	e.Go(b)
	e.NewTab()
	e.Go(c)
	e.Back()
	if e.Tab().Current.Path != "" {
		t.Fatal("tab history leaked")
	}
	e.SelectTab(0)
	e.Back()
	if e.Tab().Current.Path != a {
		t.Fatal("lost history")
	}
	e.Forward()
	if e.Tab().Current.Path != b {
		t.Fatal("wrong full path")
	}
}
func TestSafeFolder(t *testing.T) {
	root := t.TempDir()
	e := NewExplorer(root)
	e.Go(root)
	if err := e.NewFolder("Archive"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "Archive")); err != nil {
		t.Fatal(err)
	}
	if e.NewFolder("../evil") == nil {
		t.Fatal("traversal")
	}
	e.Go(t.TempDir())
	if e.NewFolder("evil") == nil {
		t.Fatal("escape")
	}
}
func TestBranchScrollHistory(t *testing.T) {
	root := t.TempDir()
	a := filepath.Join(root, "Documents")
	b := filepath.Join(a, "Design")
	c := filepath.Join(a, "Archive")
	e := NewExplorer(root)
	e.Jump(a)
	if len(e.Tab().Trail) != 1 {
		t.Fatal("sidebar anchor")
	}
	e.Scroll(a, 7, 20)
	e.Go(b)
	if len(e.Tab().Trail) != 2 || e.Tab().Trail[0].Scroll != 7 {
		t.Fatal("parent scroll lost")
	}
	e.Scroll(a, 4, 20)
	e.Go(c)
	if e.Tab().Trail[0].Scroll != 11 {
		t.Fatal("branch scroll lost")
	}
	e.Back()
	if e.Tab().Current.Path != b || e.Tab().Trail[0].Scroll != 11 {
		t.Fatal("history snapshot lost")
	}
	e.Back()
	if e.Tab().Current.Path != a || e.Tab().Current.Scroll != 7 {
		t.Fatal("root history lost")
	}
}
