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
