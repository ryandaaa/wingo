//go:build windows && amd64

package native

import (
	"github.com/ryandaaa/wingo/internal/model"
	"os"
	"path/filepath"
	"testing"
)

func TestLiveUndoTemporaryRename(t *testing.T) {
	if os.Getenv("WINGO_TEST_NATIVE_FILES") != "1" {
		t.Skip("requires Windows native file tests")
	}
	root := t.TempDir()
	a := filepath.Join(root, "original.txt")
	b := filepath.Join(root, "changed.txt")
	if err := os.WriteFile(a, []byte("content"), 0600); err != nil {
		t.Fatal(err)
	}
	record := prepareLiveUndo(model.LiveFilePlan{Root: root, Op: "rename", Sources: []string{a}, Name: "changed.txt"})
	if record == nil {
		t.Fatal("no undo candidate")
	}
	if err := os.Rename(a, b); err != nil {
		t.Fatal(err)
	}
	record = verifyLiveUndo(record)
	if record == nil {
		t.Fatal("rename identity lost")
	}
	if err := os.WriteFile(a, []byte("conflict"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := executeLiveUndo(*record); err == nil {
		t.Fatal("overwrite accepted")
	}
	if got, err := os.ReadFile(a); err != nil || string(got) != "conflict" {
		t.Fatal("conflict modified")
	}
	if err := os.Remove(a); err != nil {
		t.Fatal(err)
	}
	if err := executeLiveUndo(*record); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(a); err != nil || string(got) != "content" {
		t.Fatal("undo not restored", err)
	}
}
