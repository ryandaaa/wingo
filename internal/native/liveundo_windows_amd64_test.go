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
	redo := reversedLiveUndo(*record)
	if redo == nil || !redo.Redo {
		t.Fatal("no verified redo")
	}
	if err := os.WriteFile(b, []byte("collision"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := executeLiveUndo(*redo); err == nil {
		t.Fatal("redo overwrote existing file")
	}
	if b, err := os.ReadFile(b); err != nil || string(b) != "collision" {
		t.Fatal("redo modified collision")
	}
	if err := os.Remove(b); err != nil {
		t.Fatal(err)
	}
	if err := executeLiveUndo(*redo); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(b); err != nil || string(got) != "content" {
		t.Fatal("redo did not restore rename", err)
	}
	if next := reversedLiveUndo(*redo); next == nil || next.Redo {
		t.Fatal("no verified undo after redo")
	}

}

func TestLiveUndoTemporaryMoveRedo(t *testing.T) {
	if os.Getenv("WINGO_TEST_NATIVE_FILES") != "1" {
		t.Skip("requires Windows native file tests")
	}
	root := t.TempDir()
	first := filepath.Join(root, "first")
	second := filepath.Join(root, "second")
	for _, p := range []string{first, second} {
		if err := os.Mkdir(p, 0700); err != nil {
			t.Fatal(err)
		}
	}
	a, b := filepath.Join(first, "file.txt"), filepath.Join(second, "file.txt")
	if err := os.WriteFile(a, []byte("same identity"), 0600); err != nil {
		t.Fatal(err)
	}
	rec := prepareLiveUndo(model.LiveFilePlan{Root: root, Op: "move", Sources: []string{a}, Destination: second})
	if rec == nil {
		t.Fatal("no move candidate")
	}
	if err := os.Rename(a, b); err != nil {
		t.Fatal(err)
	}
	rec = verifyLiveUndo(rec)
	if rec == nil {
		t.Fatal("no verified move")
	}
	if err := executeLiveUndo(*rec); err != nil {
		t.Fatal(err)
	}
	redo := reversedLiveUndo(*rec)
	if redo == nil || !redo.Redo {
		t.Fatal("no verified redo")
	}
	if err := executeLiveUndo(*redo); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(b); err != nil || string(data) != "same identity" {
		t.Fatal("move redo lost contents", err)
	}
	if _, err := os.Stat(a); !os.IsNotExist(err) {
		t.Fatal("move redo left source")
	}
}
