package model

import (
	"errors"
	"fmt"
	"strings"
)

// Parse a Windows Run entry without creating a shell or interpreting command
// chaining. A quoted first token supports paths containing spaces; remaining
// arguments are passed as typed to the chosen executable.
func ParseRunCommand(input string) (file, args string, err error) {
	s := strings.TrimSpace(input)
	if s == "" || len(s) > 4096 || strings.ContainsAny(s, "\x00\r\n") {
		return "", "", errors.New("Enter a valid program or path")
	}
	if s[0] == '"' {
		var b strings.Builder
		closed := false
		j := 1
		for ; j < len(s); j++ {
			ch := s[j]
			if ch == '"' {
				closed = true
				j++
				break
			}

			b.WriteByte(ch)
		}
		if !closed || b.Len() == 0 {
			return "", "", errors.New("Close the quoted path")
		}
		if j < len(s) && s[j] != ' ' && s[j] != '\t' {
			return "", "", errors.New("Separate the path and arguments with a space")
		}
		return b.String(), strings.TrimSpace(s[j:]), nil
	}
	if i := strings.IndexAny(s, " \t"); i >= 0 {
		return s[:i], strings.TrimSpace(s[i:]), nil
	}
	return s, "", nil
}
func (s *State) RememberRun(v string) {
	v = strings.TrimSpace(v)
	if v == "" {
		return
	}
	out := []string{v}
	for _, x := range s.RunHistory {
		if !strings.EqualFold(x, v) && len(out) < 18 {
			out = append(out, x)
		}
	}
	s.RunHistory = out
	s.RunCursor = -1
}
func (s *State) StepRun(delta int) {
	if len(s.RunHistory) == 0 {
		return
	}
	s.RunCursor = max(0, min(len(s.RunHistory)-1, s.RunCursor+delta))
	s.RunInput = s.RunHistory[s.RunCursor]
	s.RunRevision++
	s.SetFocus("run")
}

type ShortcutBinding struct {
	Name, Requested, Actual string
	Registered              bool
}

type ShortcutChord struct{ Mods, Key uint32 }

func (v ShortcutChord) Valid() bool {
	if v.Mods == 0 || v.Mods&^uint32(15) != 0 {
		return false
	}
	k := v.Key
	return k >= 'A' && k <= 'Z' || k >= '0' && k <= '9' || k >= 0x70 && k <= 0x87 || k == 0x20 || k == 0x09 || k == 0xbe
}
func (v ShortcutChord) Label() string {
	var k []string
	for _, m := range []struct {
		bit   uint32
		title string
	}{{2, "Ctrl"}, {1, "Alt"}, {4, "Shift"}, {8, "Win"}} {
		if v.Mods&m.bit != 0 {
			k = append(k, m.title)
		}
	}
	name := string(rune(v.Key))
	if v.Key >= 0x70 && v.Key <= 0x87 {
		name = fmt.Sprintf("F%d", v.Key-0x70+1)
	}
	if v.Key == 0x20 {
		name = "Space"
	}
	if v.Key == 0xbe {
		name = "."
	}
	if v.Key == 0x09 {
		name = "Tab"
	}
	return strings.Join(append(k, name), " + ")
}

// Custom shortcuts cannot take over the shell's switch, top-bar, or recovery
// chords. Run's ordinary default is still allowed for its own action.
func (v ShortcutChord) AllowedFor(name string) bool {
	if !v.Valid() {
		return false
	}
	if v.Key == 0x09 && (v.Mods&1 != 0 || v.Mods&8 != 0) {
		return false
	}
	if v.Mods == 8 && v.Key == 0x7a || v.Mods == 7 && v.Key == 0x7b {
		return false
	}
	if v.Mods == 3 && v.Key == 'R' && name != "Run" {
		return false
	}
	if v.Mods == 8 {
		defaultOwner := map[uint32]string{'R': "Run", 'E': "Files", 'I': "Studio", 'D': "Show desktop", 'S': "Search", 'Q': "Close window"}
		if owner, ok := defaultOwner[v.Key]; ok && owner != name {
			return false
		}
	}
	return true
}

func CleanShortcutChords(in map[string]ShortcutChord) map[string]ShortcutChord {
	out := map[string]ShortcutChord{}
	for _, name := range []string{"Search", "Run", "Files", "Studio", "Screenshot", "Clipboard", "Task Manager", "Emoji", "Show desktop", "Close window"} {
		if v, ok := in[name]; ok && v.AllowedFor(name) {
			out[name] = v
		}
	}
	return out
}
