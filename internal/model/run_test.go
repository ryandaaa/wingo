package model

import "testing"

func TestRunQuotedProgramAndHistory(t *testing.T) {
	f, a, e := ParseRunCommand(`"C:\Program Files\My App\app.exe" --open "two words"`)
	if e != nil || f != `C:\Program Files\My App\app.exe` || a != `--open "two words"` {
		t.Fatal(f, a, e)
	}
	if _, _, e = ParseRunCommand(`"unterminated`); e == nil {
		t.Fatal("invalid quote accepted")
	}
	s := &State{}
	s.RememberRun("notepad")
	s.RememberRun("calc")
	s.RememberRun("NOTEPAD")
	if len(s.RunHistory) != 2 || s.RunHistory[0] != "NOTEPAD" {
		t.Fatal(s.RunHistory)
	}
}

func TestShortcutValidationAndMerge(t *testing.T) {
	chord := ShortcutChord{Mods: 3, Key: 'J'}
	if !chord.Valid() || chord.Label() != "Ctrl + Alt + J" || (ShortcutChord{Key: 'J'}).Valid() {
		t.Fatal(chord)
	}
	s := &State{ShortcutOverrides: map[string]ShortcutChord{"Run": chord, "Unknown": chord}}
	p := s.Preferences()
	if len(p.ShortcutOverrides) != 1 {
		t.Fatal(p)
	}
	base := Preferences{ShortcutOverrides: map[string]ShortcutChord{"Files": {Mods: 2, Key: 'E'}}}
	p = MergePreferences(base, p, "shortcut:set:Run")
	if len(p.ShortcutOverrides) != 2 || p.ShortcutOverrides["Run"] != chord {
		t.Fatal(p)
	}
}

func TestCloseWindowAndShowDesktopShortcutPreferences(t *testing.T) {
	chord := ShortcutChord{Mods: 3, Key: 'Q'}
	desktop := ShortcutChord{Mods: 8, Key: 'D'}
	got := CleanShortcutChords(map[string]ShortcutChord{"Close window": chord, "Show desktop": desktop, "Unknown": chord})
	if len(got) != 2 || got["Close window"] != chord || got["Show desktop"] != desktop {
		t.Fatal(got)
	}
}

func TestShortcutRecoveryChordsAndResetMerge(t *testing.T) {
	for _, c := range []ShortcutChord{{Mods: 8, Key: 0x7a}, {Mods: 7, Key: 0x7b}, {Mods: 1, Key: 9}, {Mods: 5, Key: 9}, {Mods: 8, Key: 9}, {Mods: 8, Key: 'R'}, {Mods: 3, Key: 'R'}} {
		if c.AllowedFor("Files") {
			t.Fatal("reserved shortcut accepted", c)
		}
	}
	if !(ShortcutChord{Mods: 3, Key: 'R'}).AllowedFor("Run") {
		t.Fatal("own run default rejected")
	}
	base := Preferences{ShortcutOverrides: map[string]ShortcutChord{"Files": {Mods: 3, Key: 'J'}, "Search": {Mods: 3, Key: 'K'}}}
	desired := Preferences{}
	got := MergePreferences(base, desired, "shortcut:set:Files")
	if _, ok := got.ShortcutOverrides["Files"]; ok || len(got.ShortcutOverrides) != 1 || got.ShortcutOverrides["Search"].Key != 'K' {
		t.Fatal(got.ShortcutOverrides)
	}
}
