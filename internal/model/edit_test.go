package model

import "testing"

func TestTextEditing(t *testing.T) {
	s := New(t.TempDir())
	s.Query = "alpha beta"
	s.SetFocus("search")
	s.MoveCaret(-1, true, true)
	if s.SelectedText() != "beta" {
		t.Fatal(s.SelectedText())
	}
	s.ReplaceText("🌱")
	if s.Query != "alpha 🌱" {
		t.Fatal(s.Query)
	}
	s.Erase()
	if s.Query != "alpha " {
		t.Fatal(s.Query)
	}
	s.SelectAll()
	s.ReplaceText("a😀b")
	s.MoveCaret(-1, false, false)
	s.Erase()
	if s.Query != "ab" {
		t.Fatal(s.Query)
	}
	s.SelectAll()
	s.DeleteForward()
	if s.Query != "" {
		t.Fatal(s.Query)
	}
}
