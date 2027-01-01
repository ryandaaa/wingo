package model

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestDailyFilesFilterNeverRetainsHiddenSelection(t *testing.T) {
	root := t.TempDir()
	for _, d := range []string{"A", "B", "Recycle Bin"} {
		if err := os.Mkdir(filepath.Join(root, d), 0700); err != nil {
			t.Fatal(err)
		}
	}
	a, b := filepath.Join(root, "A"), filepath.Join(root, "B")
	for i, name := range []string{"annual-report.txt", "notes.txt", "draft.txt"} {
		if err := os.WriteFile(filepath.Join(a, name), []byte(fmt.Sprint(i)), 0600); err != nil {
			t.Fatal(err)
		}
	}
	s := New(root)
	s.Window = "Files"
	s.Act("jump:" + a)
	s.Act("view:Details")
	s.Explorer.SelectPaths([]string{filepath.Join(a, "notes.txt"), filepath.Join(a, "draft.txt")})
	s.Act("focus:file")
	s.ReplaceText("annual")
	s.SetFocus("")
	if len(s.Explorer.SelectedPaths()) != 0 || s.Explorer.Tab().Current.Selected != "" || s.Explorer.Tab().Anchor != "" {
		t.Fatal("hidden selection survives ordinary search", s.Explorer.SelectedPaths())
	}
	s.Act("fileop:delete")
	for _, name := range []string{"notes.txt", "draft.txt"} {
		if _, err := os.Stat(filepath.Join(a, name)); err != nil {
			t.Fatal("hidden file changed", err)
		}
	}
	s.Act("select:" + filepath.Join(a, "annual-report.txt"))
	s.Act("fileop:copy")
	s.Act("newtab")
	s.Act("jump:" + b)
	s.Act("fileop:paste")
	if content, err := os.ReadFile(filepath.Join(b, "annual-report.txt")); err != nil || string(content) != "0" {
		t.Fatal("copy", err)
	}
	s.Act("tab:0")
	if s.Explorer.Tab().Query != "annual" || s.Explorer.Tab().View != Details || s.Explorer.Tab().Current.Path != a {
		t.Fatal("tab state lost")
	}
	s.Act("clear:file")
	s.SetFocus("")
	if len(s.Explorer.SelectedPaths()) != 0 {
		t.Fatal("clear search restored an old selection")
	}
	s.Act("select:" + filepath.Join(a, "notes.txt"))
	s.Act("fileop:cut")
	s.Act("tab:1")
	s.Act("fileop:paste")
	s.Act("fileop:undo")
	if content, err := os.ReadFile(filepath.Join(a, "notes.txt")); err != nil || string(content) != "1" {
		t.Fatal("move undo", err)
	}
	if _, err := os.Stat(filepath.Join(b, "notes.txt")); !os.IsNotExist(err) {
		t.Fatal("undo left duplicate", err)
	}
	s.Act("tab:0")
	s.Act("focus:file")
	s.ReplaceText("annual")
	s.Act("newfolder")
	if !s.InlineRenameValid() || s.Explorer.Tab().Query != "" {
		t.Fatal("new folder hidden by filter")
	}
	s.ReplaceText("Design")
	s.Enter()
	if _, err := os.Stat(filepath.Join(a, "Design")); err != nil {
		t.Fatal("rename", err)
	}
}

func TestFilteredFileJobsDoNotSelectInvisibleResults(t *testing.T) {
	root := t.TempDir()
	for _, d := range []string{"A", "B", "Recycle Bin"} {
		if err := os.Mkdir(filepath.Join(root, d), 0700); err != nil {
			t.Fatal(err)
		}
	}
	a, b := filepath.Join(root, "A"), filepath.Join(root, "B")
	src := filepath.Join(a, "notes.txt")
	if err := os.WriteFile(src, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	e := NewExplorer(root)
	e.Jump(a)
	e.Select(src)
	if err := e.Copy(false); err != nil {
		t.Fatal(err)
	}
	e.Jump(b)
	e.Tab().Query = "annual"
	if err := e.Paste(); err != nil {
		t.Fatal(err)
	}
	if e.Tab().Current.Selected != "" || len(e.SelectedPaths()) != 0 {
		t.Fatal("invisible paste selection")
	}
	// Simulate a stale path injected by old tab state. Every single-item
	// operation must refuse it even if the filesystem path still exists.
	dst := filepath.Join(b, "notes.txt")
	e.Tab().Current.Selected = dst
	for _, f := range []func() error{func() error { return e.Copy(true) }, func() error { return e.Rename("other.txt") }, e.Recycle, e.Restore} {
		if f() == nil {
			t.Fatal("stale hidden path accepted")
		}
	}
	if content, err := os.ReadFile(dst); err != nil || string(content) != "original" {
		t.Fatal("hidden file altered", err)
	}
}
