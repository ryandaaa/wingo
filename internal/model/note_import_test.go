package model

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestNoteImportCopiesAndRejectsBatchAtomically(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "Cities.txt")
	b := filepath.Join(dir, "invalid.exe")
	os.WriteFile(a, []byte("Pekanbaru\r\nPadang"), 0600)
	os.WriteFile(b, []byte("not text"), 0600)
	old := EmptyNoteLibrary()
	id, _ := old.NewNote(time.Now())
	old.Edit(id, "keep", "existing", "", time.Now())
	next, last, e := old.ImportTextNotes([]string{a, a}, time.Now())
	if e != nil || len(next.Notes) != 2 || len(old.Notes) != 1 {
		t.Fatal(e, next, old)
	}
	got, _ := next.Find(last)
	if got.Title != "Cities" || got.Body != "Pekanbaru\nPadang" {
		t.Fatal(got)
	}
	raw, _ := os.ReadFile(a)
	if string(raw) != "Pekanbaru\r\nPadang" {
		t.Fatal("source modified")
	}
	failed, _, e := old.ImportTextNotes([]string{a, b}, time.Now())
	if e == nil || len(failed.Notes) != 1 {
		t.Fatal("partial import", failed, e)
	}
}
