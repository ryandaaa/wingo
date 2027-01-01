package model

import (
	"encoding/json"
	"github.com/ryandaaa/wingo/internal/assets"
	"strings"
	"sync"
)

type EmojiEntry struct {
	Text, Name, Keywords string
	Category             int
	Symbol               bool
}

const EmojiAll = -1
const EmojiRecent = -2
const EmojiSymbols = 0

var emojiOnce sync.Once
var emojiCatalog []EmojiEntry

func EmojiCatalog() []EmojiEntry {
	emojiOnce.Do(func() {
		raw, e := assets.FS.ReadFile("emoji-catalog.json")
		if e == nil {
			_ = json.Unmarshal(raw, &emojiCatalog)
		}
		if len(emojiCatalog) > 3000 {
			emojiCatalog = nil
		}
	})
	return emojiCatalog
}

type EmojiState struct {
	Query                    string
	Category, Scroll, Cursor int
	Recent                   []string
	CanInsert                bool
	TargetName, Status       string
}

func (s *EmojiState) Reset() {
	s.Query = ""
	s.Category = EmojiAll
	s.Scroll = 0
	s.Cursor = 0
	s.Status = ""
}
func (s *EmojiState) ChooseCategory(n int) {
	if n < EmojiRecent || n > 9 {
		return
	}
	s.Category = n
	s.Scroll = 0
	s.Cursor = 0
	s.Query = ""
}
func (s EmojiState) Results() []int {
	catalog := EmojiCatalog()
	var out []int
	q := strings.Fields(strings.ToLower(strings.TrimSpace(s.Query)))
	if s.Category == EmojiRecent && len(q) == 0 {
		for _, v := range s.Recent {
			for i, e := range catalog {
				if e.Text == v {
					out = append(out, i)
					break
				}
			}
		}
		return out
	}
	for i, e := range catalog {
		if s.Category == EmojiSymbols && !e.Symbol || s.Category >= 1 && !e.Symbol && e.Category != s.Category || s.Category >= 1 && e.Symbol || s.Category == EmojiAll && e.Symbol {
			continue
		}
		if s.Category == EmojiRecent && len(q) > 0 {
			found := false
			for _, v := range s.Recent {
				if v == e.Text {
					found = true
					break
				}
			}
			if !found {
				continue
			}
		}
		text := strings.ToLower(e.Name + " " + e.Keywords + " " + e.Text)
		ok := true
		for _, term := range q {
			if !strings.Contains(text, term) {
				ok = false
				break
			}
		}
		if ok {
			out = append(out, i)
		}
	}
	return out
}
func (s *EmojiState) Step(delta, cols, rows int) {
	list := s.Results()
	if len(list) == 0 {
		s.Cursor = 0
		s.Scroll = 0
		return
	}
	cols = max(1, cols)
	rows = max(1, rows)
	s.Cursor = max(0, min(len(list)-1, s.Cursor+delta))
	row := s.Cursor / cols
	if row < s.Scroll {
		s.Scroll = row
	} else if row >= s.Scroll+rows {
		s.Scroll = row - rows + 1
	}
}
func (s EmojiState) Selected() (int, bool) {
	list := s.Results()
	if s.Cursor < 0 || s.Cursor >= len(list) {
		return 0, false
	}
	return list[s.Cursor], true
}
func (s EmojiState) Resolve(id int) (EmojiEntry, bool) {
	catalog := EmojiCatalog()
	if id < 0 || id >= len(catalog) {
		return EmojiEntry{}, false
	}
	for _, i := range s.Results() {
		if i == id {
			return catalog[i], true
		}
	}
	return EmojiEntry{}, false
}
func CleanEmojiRecent(list []string) []string {
	if len(list) == 0 {
		return nil
	}
	seen := map[string]bool{}
	allowed := map[string]bool{}
	for _, v := range EmojiCatalog() {
		allowed[v.Text] = true
	}
	var out []string
	for _, v := range list {
		if allowed[v] && !seen[v] && len(out) < 40 {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}
func (s *EmojiState) Remember(v string) {
	s.Recent = CleanEmojiRecent(append([]string{v}, s.Recent...))
}
