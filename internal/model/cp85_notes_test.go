package model

import (
	"bytes"
	"image"
	"image/color"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestNativeNoteRTFNormalization(t *testing.T) {
	raw := []byte("{\\rtf1\\ansi café \\b bold\\b0}")
	raw = append([]byte(strings.ReplaceAll(string(raw), "é", string([]byte{0xe9}))), '\r', '\n', 0)
	got, ok := NormalizeNativeNoteRTF(raw)
	if !ok || !strings.Contains(got, "\\'e9") || strings.ContainsRune(got, 0) {
		t.Fatal(got, ok)
	}
	for _, v := range []string{`{\rtf1{\object hello}}`, `{\rtf1\pict X}`, `{\rtf1\bin2 aa}`, `{\rtf1}{\rtf1 hello}`} {
		if NoteRichTextSafe(v) {
			t.Fatal("unsafe", v)
		}
	}
	if !NoteRichTextSafe(`{\rtf1 literal \\object and \{braces\}}`) {
		t.Fatal("escaped plain text rejected")
	}
}
func TestNoteClipboardImagePersistence(t *testing.T) {
	w := NewNoteWorkspace()
	w.Ready = true
	id, e := w.Library.NewNote(time.Now())
	if e != nil {
		t.Fatal(e)
	}
	w.Select(id)
	im := image.NewRGBA(image.Rect(0, 0, 48, 32))
	im.Set(4, 8, color.RGBA{1, 2, 3, 255})
	if e = w.AddImage(im); e != nil {
		t.Fatal(e)
	}
	if !w.Dirty || len(w.ImagePreviews) != 1 {
		t.Fatal("attachment not in draft")
	}
	n, _ := w.CurrentNote()
	n.Images = w.DraftImages
	p := filepath.Join(t.TempDir(), "notes.json")
	if e = SaveNoteLibrary(p, w.Library); e != nil {
		t.Fatal(e)
	}
	l, e := LoadNoteLibrary(p)
	if e != nil {
		t.Fatal(e)
	}
	n2, _ := l.Find(id)
	if !bytes.Equal(n2.Images[0], n.Images[0]) {
		t.Fatal("image changed")
	}
	w.Library = l
	w.Dirty = false
	w.Select(id)
	if color.RGBAModel.Convert(w.ImagePreviews[0].At(4, 8)) != (color.RGBA{1, 2, 3, 255}) {
		t.Fatal("wrong decoded pixels", w.ImagePreviews[0].At(4, 8))
	}
	if !w.RemoveImage() || len(w.DraftImages) != 0 || len(n2.Images) != 1 {
		t.Fatal("draft removal mutated persisted note")
	}
}
