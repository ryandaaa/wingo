package model

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNoteRoundTrip(t *testing.T) {
	for _, enc := range []string{"UTF-8", "UTF-8 BOM", "UTF-16 LE", "UTF-16 BE"} {
		for _, newline := range []string{"LF", "CRLF", "CR"} {
			t.Run(enc+newline, func(t *testing.T) {
				p := filepath.Join(t.TempDir(), "test.txt")
				n := Note{Text: "one\nこんにちは 🧪\nthree", Encoding: enc, Newline: newline, Dirty: true}
				expected, e := n.Bytes()
				if e != nil {
					t.Fatal(e)
				}
				if e = n.SaveAs(p); e != nil || n.Dirty {
					t.Fatal(e)
				}
				r, e := OpenNote(p)
				if e != nil || r.Text != n.Text || r.Encoding != enc || r.Newline != newline {
					t.Fatalf("%+v %v", r, e)
				}
				b, _ := os.ReadFile(p)
				if !bytes.Equal(b, expected) {
					t.Fatal("encoding changed")
				}
			})
		}
	}
}
func TestNotesFailClosed(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "bad.txt")
	for _, v := range [][]byte{{0, 1}, {0xff, 0xfe, 0x00}, {0xff, 0xfe, 0x00, 0xd8}, {0xff}} {
		os.WriteFile(p, v, 0600)
		if _, e := OpenNote(p); e == nil {
			t.Fatal("accepted invalid file", v)
		}
	}
	n := EmptyNote()
	n.Text = strings.Repeat("x", MaxNoteBytes+1)
	n.Dirty = true
	os.WriteFile(p, []byte("original"), 0600)
	if n.SaveAs(p) == nil {
		t.Fatal("oversized write")
	}
	b, _ := os.ReadFile(p)
	if string(b) != "original" || !n.Dirty {
		t.Fatal("unsafe save")
	}
	if _, e := OpenNote(dir); e == nil {
		t.Fatal("opened directory")
	}
}
