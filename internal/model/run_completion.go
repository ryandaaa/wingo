package model

import (
	"sort"
	"strings"
	"unicode"
)

// RunPathCycle holds only the current explicit Tab request, never a persistent
// path index or command history. Text edits change the revision so a reply
// from an older request cannot replace even an identical retyped command.
type RunPathCycle struct {
	revision uint64
	current  string
	choices  []string
	index    int
}

func NewRunPathCycle(input string, revision uint64, values []string) RunPathCycle {
	choices := make([]string, 0, min(len(values), 4096))
	for _, v := range values {
		if v == "" || len(v) > 4096 || strings.IndexFunc(v, unicode.IsControl) >= 0 {
			continue
		}
		choices = append(choices, v)
		if len(choices) >= 4096 {
			break
		}
	}
	key := func(v string) string { return strings.ToLower(strings.Trim(v, "\"")) }
	sort.Slice(choices, func(i, j int) bool {
		a, b := key(choices[i]), key(choices[j])
		if a == b {
			return choices[i] < choices[j]
		}
		return a < b
	})
	out := make([]string, 0, min(len(choices), 128))
	for _, v := range choices {
		if len(out) > 0 && key(out[len(out)-1]) == key(v) {
			continue
		}
		out = append(out, v)
		if len(out) >= 128 {
			break
		}
	}
	return RunPathCycle{revision: revision, current: input, choices: out, index: -1}
}
func (c *RunPathCycle) Step(current string, revision uint64, direction int) (string, bool) {
	if current != c.current || revision != c.revision || len(c.choices) == 0 {
		return "", false
	}
	if direction != 1 && direction != -1 {
		return "", false
	}
	c.index = SwitchWindowIndex(c.index, direction, len(c.choices))
	c.current = c.choices[c.index]
	return c.current, true
}
