package model

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

func TestNoteLibraryRealCRUDSearchPinTrash(t *testing.T) {
	p := filepath.Join(t.TempDir(), "notes", "library.json")
	l, err := LoadNoteLibrary(p)
	if err != nil || len(l.Notes) != 0 {
		t.Fatal(l, err)
	}
	now := time.Unix(1700000000, 0)
	a, err := l.NewNote(now)
	if err != nil {
		t.Fatal(err)
	}
	b, err := l.NewNote(now.Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if a == b {
		t.Fatal("duplicate identity")
	}
	rich := "{\\rtf1 A \\b quiet\\b0 desktop}"
	if err = l.Edit(a, "A quiet desktop", "One two three", rich, now.Add(2*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err = l.Edit(b, "Reading list", "books and notes", "", now); err != nil {
		t.Fatal(err)
	}
	l.Pin(a, true)
	rows := l.Rows("All notes", "", "Name", true)
	if len(rows) != 2 || rows[0].ID != a {
		t.Fatal(rows)
	}
	rows = l.Rows("All notes", "THREE", "Modified", true)
	if len(rows) != 1 || rows[0].ID != a || rows[0].WordCount() != 3 {
		t.Fatal(rows)
	}
	if l.DeleteTrashed(a) || !l.Trash(a, now) || len(l.Rows("Pinned", "", "Name", false)) != 0 {
		t.Fatal("trash/pin semantics")
	}
	if err = l.Edit(a, "Wrong", "Wrong", "", now); err == nil {
		t.Fatal("edited trashed note")
	}
	if err = SaveNoteLibrary(p, l); err != nil {
		t.Fatal(err)
	}
	copy, err := LoadNoteLibrary(p)
	if err != nil {
		t.Fatal(err)
	}
	n, ok := copy.Find(a)
	if !ok || n.RichText != rich || n.Trashed.IsZero() {
		t.Fatal(n)
	}
	if !copy.Restore(a) || len(copy.Rows("Pinned", "", "Name", false)) != 1 {
		t.Fatal("restore lost pin")
	}
	copy.Trash(a, now)
	if !copy.DeleteTrashed(a) || len(copy.Notes) != 1 {
		t.Fatal("permanent deletion")
	}
}
func TestNoteLibraryRejectsUnsafeRichTextAndMalformedData(t *testing.T) {
	l := EmptyNoteLibrary()
	id, _ := l.NewNote(time.Now())
	if l.Edit(id, "title", "body", "{\\rtf1{\\*\\objdata X}}", time.Now()) == nil {
		t.Fatal("unsafe embedded RTF accepted")
	}
	p := filepath.Join(t.TempDir(), "notes.json")
	os.WriteFile(p, []byte("broken"), 0600)
	if _, err := LoadNoteLibrary(p); err == nil {
		t.Fatal("corrupt library treated as empty")
	}
	if b, _ := os.ReadFile(p); string(b) != "broken" {
		t.Fatal("corrupt file rewritten")
	}
}

func TestNotePreviewBoundedAndUnicodeWordCount(t *testing.T) {
	for _, s := range []string{"", " \n\t  ", " a\t b\n c \u2003中文 ", "héllo world", "one\n\n two"} {
		if got, want := NotePreview(s), strings.Join(strings.Fields(s), " "); got != want {
			t.Fatalf("preview %q = %q want %q", s, got, want)
		}
		if got, want := noteWordCount(s), len(strings.Fields(s)); got != want {
			t.Fatalf("word count %q = %d want %d", s, got, want)
		}
	}
	body := strings.Repeat("长い note ", 40000)
	if p := NotePreview(body); utf8.RuneCountInString(p) > 241 || !strings.HasSuffix(p, "…") || !utf8.ValidString(p) {
		t.Fatalf("unbounded/invalid snippet %q", p)
	}
	if a := testing.AllocsPerRun(10, func() { _ = noteWordCount(body) }); a != 0 {
		t.Fatalf("wordcount allocates %.1f", a)
	}
}
func BenchmarkNotePreviewLongDraft(b *testing.B) {
	body := strings.Repeat("A quiet note contains ideas.\n", 30000)
	b.Run("previous", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_ = strings.Join(strings.Fields(body), " ")
		}
	})
	b.Run("bounded", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_ = NotePreview(body)
		}
	})
}

func TestNoteObservedLoadReportsRealBytesAndNeverReplacesBrokenFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "notes.json")
	l := EmptyNoteLibrary()
	id, err := l.NewNote(time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err = l.Edit(id, "Long note", strings.Repeat("sample text ", 20000), "", time.Now()); err != nil {
		t.Fatal(err)
	}
	if err = SaveNoteLibrary(p, l); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	var rows []NoteLoadProgress
	got, err := LoadNoteLibraryObserved(p, func(v NoteLoadProgress) { rows = append(rows, v) })
	if err != nil || len(got.Notes) != 1 || got.Notes[0].Body != l.Notes[0].Body {
		t.Fatal("incorrect load", err)
	}
	if len(rows) < 4 || rows[0].Stage != "Checking local library" || rows[len(rows)-1].Stage != "Checking note records" {
		t.Fatal(rows)
	}
	prev := int64(0)
	for _, r := range rows[1:] {
		if r.Total != info.Size() || r.Read < prev || r.Read > r.Total {
			t.Fatalf("invalid real progress %+v", r)
		}
		prev = r.Read
	}
	if prev != info.Size() {
		t.Fatal("incomplete byte count")
	}
	broken := []byte("{broken")
	if err = os.WriteFile(p, broken, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = LoadNoteLibraryObserved(p, nil); err == nil {
		t.Fatal("broken library accepted")
	}
	b, err := os.ReadFile(p)
	if err != nil || string(b) != string(broken) {
		t.Fatal("corrupt library modified")
	}
	missing := filepath.Join(filepath.Dir(p), "missing.json")
	if empty, err := LoadNoteLibraryObserved(missing, nil); err != nil || len(empty.Notes) != 0 {
		t.Fatal("missing library", err)
	}
	if _, err = os.Stat(missing); !os.IsNotExist(err) {
		t.Fatal("load created file")
	}
}
