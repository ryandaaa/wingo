package model

import (
	"archive/zip"
	"context"
	"os"
	"path/filepath"
	"testing"
)

func testZIP(t *testing.T, entries []string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "test.zip")
	f, e := os.Create(p)
	if e != nil {
		t.Fatal(e)
	}
	z := zip.NewWriter(f)
	for _, name := range entries {
		w, e := z.Create(name)
		if e != nil {
			t.Fatal(e)
		}
		if name[len(name)-1] != '/' {
			w.Write([]byte("example"))
		}
	}
	if e = z.Close(); e != nil {
		t.Fatal(e)
	}
	f.Close()
	return p
}
func TestArchiveBrowseExtract(t *testing.T) {
	p := testZIP(t, []string{"docs/a.txt", "docs/b.txt", "empty/", "readme.txt"})
	a := LoadArchive(p)
	if a.Error != "" || len(a.Visible()) != 3 || a.Total != 21 {
		t.Fatalf("%+v", a)
	}
	a.Enter("docs")
	if len(a.Visible()) != 2 {
		t.Fatal(a.Visible())
	}
	a.Up()
	dest, e := ExtractArchive(context.Background(), p)
	if e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(filepath.Join(dest, "docs", "a.txt"))
	if e != nil || string(b) != "example" {
		t.Fatal(e, string(b))
	}
	d2, e := ExtractArchive(context.Background(), p)
	if e != nil || d2 == dest {
		t.Fatal("destination reused", e)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if d, e := ExtractArchive(ctx, p); e == nil || d != "" {
		t.Fatal("cancelled extraction", d, e)
	}
}
func TestArchiveUnsafePaths(t *testing.T) {
	for _, paths := range [][]string{{"../escape"}, {"C:/file"}, {"\\absolute"}, {"file:stream"}, {"a/../../b"}, {"a/./test"}, {"a//test"}, {"a/CON.txt"}, {"NUL"}, {"COM¹.txt"}, {"folder. /file"}, {"a.txt", "A.txt"}, {"a", "a/b"}, {"a/b", "a"}, {"a/x", "A/y"}, {"a/", "a/"}} {
		p := testZIP(t, paths)
		if a := LoadArchive(p); a.Error == "" {
			t.Fatalf("accepted %v", paths)
		}
		if d, e := ExtractArchive(context.Background(), p); e == nil || d != "" {
			t.Fatalf("extracted %v", paths)
		}
	}
}

func TestArchiveRejectSpecialEntry(t *testing.T) {
	p := filepath.Join(t.TempDir(), "link.zip")
	f, err := os.Create(p)
	if err != nil {
		t.Fatal(err)
	}
	z := zip.NewWriter(f)
	h := &zip.FileHeader{Name: "link"}
	h.SetMode(os.ModeSymlink | 0777)
	w, err := z.CreateHeader(h)
	if err != nil {
		t.Fatal(err)
	}
	w.Write([]byte("../outside.txt"))
	if e := z.Close(); e != nil {
		t.Fatal(e)
	}
	f.Close()
	if a := LoadArchive(p); a.Error == "" {
		t.Fatal("symlink accepted")
	}
	if d, e := ExtractArchive(context.Background(), p); e == nil || d != "" {
		t.Fatal("special entry extracted")
	}
}

func TestArchiveSelectionNavigationAndExtractOnlyRequested(t *testing.T) {
	p := testZIP(t, []string{"docs/a.txt", "docs/b.txt", "empty/", "readme.txt"})
	a := LoadArchive(p)
	if a.Error != "" {
		t.Fatal(a.Error)
	}
	a.Enter("docs")
	a.Select("a.txt", false, false)
	if got := a.SelectedPaths(); len(got) != 1 || got[0] != "docs/a.txt" {
		t.Fatal(got)
	}
	a.NavigateBack()
	if a.Folder != "" {
		t.Fatal(a.Folder)
	}
	a.NavigateForward()
	if a.Folder != "docs" {
		t.Fatal(a.Folder)
	}
	a.Query = "b"
	if len(a.Visible()) != 1 || a.Visible()[0].Name != "b.txt" {
		t.Fatal(a.Visible())
	}
	parent := t.TempDir()
	var progress []ArchiveProgress
	dest, e := ExtractArchiveSelectionObserved(context.Background(), p, parent, []string{"docs/a.txt"}, func(p ArchiveProgress) { progress = append(progress, p) })
	if e != nil {
		t.Fatal(e)
	}
	if _, e = os.Stat(filepath.Join(dest, "docs", "a.txt")); e != nil {
		t.Fatal(e)
	}
	for _, n := range []string{"docs/b.txt", "readme.txt"} {
		if _, e = os.Stat(filepath.Join(dest, n)); !os.IsNotExist(e) {
			t.Fatal("unselected item extracted", n, e)
		}
	}
	if len(progress) < 3 || progress[len(progress)-1].Done != 1 || progress[len(progress)-1].Bytes != 7 {
		t.Fatal(progress)
	}
	if _, e = ExtractArchiveSelectionObserved(context.Background(), p, parent, []string{"missing.txt"}, nil); e == nil {
		t.Fatal("missing selection accepted")
	}
}
