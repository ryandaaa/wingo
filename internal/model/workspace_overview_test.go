package model

import (
	"fmt"
	"testing"
)

func TestTemporaryWindowOverviewOnlyObservedWindows(t *testing.T) {
	s := New(t.TempDir())
	s.WindowGroups = map[string][]WindowRef{
		"Beta":  {{ID: 2, Token: "two", Title: "Second", Minimized: true}},
		"Alpha": {{ID: 1, Token: "one", Title: "First"}, {ID: 0, Token: "bad"}, {ID: 3}},
		"Gamma": {{ID: 2, Token: "duplicate"}},
	}
	rows, capped := s.TemporaryWindowOverview()
	if capped || len(rows) != 2 || rows[0].ID != 1 || rows[1].ID != 2 || !rows[1].Minimized {
		t.Fatal(rows, capped)
	}
	var many []WindowRef
	for i := 4; i < 144; i++ {
		many = append(many, WindowRef{ID: uint64(i), Token: fmt.Sprint(i)})
	}
	s.WindowGroups["Many"] = many
	rows, capped = s.TemporaryWindowOverview()
	if !capped || len(rows) != 128 {
		t.Fatal(len(rows), capped)
	}
}
