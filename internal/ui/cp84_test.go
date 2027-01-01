package ui

import "testing"

func TestNotesTitleReservesDescenderRoom(t *testing.T) {
	for _, w := range []float64{480, 760, 900, 1150} {
		l := NoteWorkspaceLayout(w, 520)
		if l.Title.H < 52 || l.Body.Y-l.Title.Bottom() < 16 || l.Body.Bottom() > l.Footer.Y {
			t.Fatal(w, l)
		}
		t2, b2 := AdjustNoteTitleHeight(l.Title, l.Body, 61)
		if t2.H != 61 || b2.Y-t2.Bottom() != l.Body.Y-l.Title.Bottom() || b2.Bottom() != l.Body.Bottom() {
			t.Fatal("adjusted body", t2, b2)
		}
		t3, b3 := AdjustNoteTitleHeight(l.Title, l.Body, 40)
		if t3 != l.Title || b3 != l.Body {
			t.Fatal("smaller font altered layout")
		}
	}
}
