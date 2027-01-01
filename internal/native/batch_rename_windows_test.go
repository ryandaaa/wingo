//go:build windows && amd64

package native

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
)

func TestBatchRenameNativePreviewNoOverwriteAndRollback(t *testing.T) {
	dir := t.TempDir()
	d := model.BatchRenameDraft{Root: dir, Folder: dir, Prefix: "Trip"}
	for _, name := range []string{"a.txt", "b.png", "c.md"} {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(name), 0600); err != nil {
			t.Fatal(err)
		}
		f, err := os.Stat(p)
		if err != nil {
			t.Fatal(err)
		}
		d.Entries = append(d.Entries, model.Entry{Path: p, Name: name, InfoKnown: true, Size: f.Size(), Modified: f.ModTime()})
	}
	conflict := filepath.Join(dir, "Trip_02.png")
	if err := os.WriteFile(conflict, []byte("untouched"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := executeBatchRename(d, nil); err == nil {
		t.Fatal("collision accepted")
	}
	if b, err := os.ReadFile(conflict); err != nil || string(b) != "untouched" {
		t.Fatal("collision overwritten", err)
	}
	if err := os.Remove(conflict); err != nil {
		t.Fatal(err)
	}
	calls := 0
	failure := func(a, b windows.Handle, name string) error {
		calls++
		if calls == 2 {
			return errors.New("simulated native error")
		}
		return renameSameParentHandle(a, b, name)
	}
	if err := executeBatchRenameWith(d, nil, failure); err == nil {
		t.Fatal("expected failure")
	}
	for _, e := range d.Entries {
		b, err := os.ReadFile(e.Path)
		if err != nil || string(b) != e.Name {
			t.Fatal("rollback lost source", e.Name, err)
		}
	}
	if err := executeBatchRename(d, nil); err != nil {
		t.Fatal(err)
	}
	p, _ := d.Plan()
	for _, v := range p {
		b, err := os.ReadFile(filepath.Join(dir, v.Name))
		if err != nil || string(b) != v.Entry.Name {
			t.Fatal("wrong batch result", err)
		}
	}
}
