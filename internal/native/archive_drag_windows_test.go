//go:build windows && amd64

package native

import (
	"archive/zip"
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestArchiveExportStagesSelectedSiblingsOnly(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	source := filepath.Join(t.TempDir(), "sample.zip")
	f, e := os.Create(source)
	if e != nil {
		t.Fatal(e)
	}
	z := zip.NewWriter(f)
	for _, name := range []string{"folder/a.txt", "folder/b.txt", "outside.txt"} {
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
	r := prepareArchiveExport(context.Background(), source, "folder", []string{"folder/a.txt"}, nil)
	if r.err != nil {
		t.Fatal(r.err)
	}
	defer cleanArchiveStage(r.stage, r.stageInfo)
	if len(r.entries) != 1 || r.entries[0].Name != "a.txt" {
		t.Fatal(r.entries)
	}
	if _, e = os.Stat(filepath.Join(r.parent, "b.txt")); !os.IsNotExist(e) {
		t.Fatal("unselected sibling extracted", e)
	}
	b, e := os.ReadFile(r.entries[0].Path)
	if e != nil || string(b) != "folder/a.txt" {
		t.Fatal(string(b), e)
	}
	if _, e = os.Stat(source); e != nil {
		t.Fatal("original archive missing", e)
	}
}
