package model

import (
	"strings"
	"testing"
)

func TestEmojiCatalogAndSelection(t *testing.T) {
	c := EmojiCatalog()
	if len(c) < 1000 {
		t.Fatal("emoji catalog too small", len(c))
	}
	s := EmojiState{Category: EmojiAll, Query: "smiling face"}
	rows := s.Results()
	if len(rows) == 0 {
		t.Fatal("no smiling faces")
	}
	for _, i := range rows {
		e := c[i]
		if e.Symbol || !strings.Contains(strings.ToLower(e.Name+" "+e.Keywords), "smiling") {
			t.Fatal("bad search", e)
		}
	}
	v, ok := s.Resolve(rows[0])
	if !ok || v.Text == "" {
		t.Fatal("invalid selection")
	}
	if _, ok = s.Resolve(-1); ok {
		t.Fatal("unknown id accepted")
	}
	s.Remember(v.Text)
	s.Remember(v.Text)
	s.Remember("not an emoji")
	if len(s.Recent) != 1 {
		t.Fatal(s.Recent)
	}
	s.ChooseCategory(EmojiRecent)
	if len(s.Results()) != 1 {
		t.Fatal("recent disappeared")
	}
	s.ChooseCategory(EmojiSymbols)
	s.Query = "dollar"
	if len(s.Results()) == 0 {
		t.Fatal("no symbol match")
	}
	for _, i := range s.Results() {
		if !c[i].Symbol {
			t.Fatal("emoji leaked into symbol mode")
		}
	}
	s.Reset()
	s.Step(50, 8, 4)
	if s.Cursor != 50 || s.Scroll != 3 {
		t.Fatal(s)
	}
	p := MergePreferences(Preferences{EmojiRecent: []string{v.Text}}, Preferences{EmojiRecent: []string{v.Text}}, "emoji:recent")
	if len(p.EmojiRecent) != 1 {
		t.Fatal(p)
	}
	p = MergePreferences(p, Preferences{}, "emoji:clear-recent")
	if len(p.EmojiRecent) != 0 {
		t.Fatal("clear failed")
	}
	if v := (ShortcutChord{Mods: 8, Key: 0xbe}); !v.Valid() || v.Label() != "Win + ." {
		t.Fatal(v)
	}
}
