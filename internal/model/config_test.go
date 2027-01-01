package model

import (
	"path/filepath"
	"reflect"
	"testing"
)

func TestPrefs(t *testing.T) {
	s := New(t.TempDir())
	s.Dark = true
	s.Accent = "#483593"
	s.Pinned = []string{"Files", "Studio"}
	p := s.Preferences()
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := SavePreferences(path, p); err != nil {
		t.Fatal(err)
	}
	q, err := LoadPreferences(path)
	if err != nil || !reflect.DeepEqual(p, q) {
		t.Fatal(q, err)
	}
	s2 := New(t.TempDir())
	s2.ApplyPreferences(q)
	if !s2.Dark || s2.Accent != s.Accent || len(s2.Pinned) != 2 {
		t.Fatal("preferences not applied")
	}
}
func TestContextMenu(t *testing.T) {
	s := New(t.TempDir())
	s.Context("app:Nada", 100, 200)
	if len(s.Menu.Items) != 3 {
		t.Fatal(s.Menu)
	}
	s.Act("dockpin:Nada")
	for _, n := range s.DockPinned {
		if n == "Nada" {
			t.Fatal("unpin failed")
		}
	}
	s.Act("dockpin:Nada")
	if s.DockPinned[len(s.DockPinned)-1] != "Nada" {
		t.Fatal("pin failed")
	}
}
func TestMergeIndependentPreferences(t *testing.T) {
	b := Preferences{Dark: false, Tone: "Pine", Pinned: []string{"Files", "Studio"}, DockPinned: []string{"Files", "Nada"}}
	a := Preferences{Dark: true, Tone: "Mist", Pinned: []string{"Files"}, DockPinned: []string{"Files", "Baca"}}
	r := MergePreferences(b, a, "theme")
	if !r.Dark || r.Tone != "Pine" || len(r.Pinned) != 2 {
		t.Fatal(r)
	}
	r = MergePreferences(r, a, "dockpin:Baca")
	if !reflect.DeepEqual(r.DockPinned, []string{"Files", "Nada", "Baca"}) {
		t.Fatal(r)
	}
	r = MergePreferences(r, a, "pin:Studio")
	if !reflect.DeepEqual(r.Pinned, []string{"Files"}) {
		t.Fatal(r)
	}
}
