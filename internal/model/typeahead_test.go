package model

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestFileTypeaheadCyclesAndResets(t *testing.T) {
	e := NewExplorer(t.TempDir())
	e.Jump(e.Root)
	for _, n := range []string{"Alpha.txt", "Alpine.txt", "Banana.txt", "Beta.txt", "Gamma.txt"} {
		if err := os.WriteFile(filepath.Join(e.Root, n), nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	now := time.Now()
	if p := e.Typeahead('a', now, 2); filepath.Base(p) != "Alpha.txt" {
		t.Fatal(p)
	}
	if p := e.Typeahead('a', now.Add(50*time.Millisecond), 2); filepath.Base(p) != "Alpine.txt" {
		t.Fatal(p)
	}
	if p := e.Typeahead('l', now.Add(100*time.Millisecond), 2); filepath.Base(p) != "Alpine.txt" {
		t.Fatal(p)
	}
	if p := e.Typeahead('b', now.Add(2*time.Second), 2); filepath.Base(p) != "Banana.txt" {
		t.Fatal(p)
	}
	if p := e.Typeahead('b', now.Add(2100*time.Millisecond), 2); filepath.Base(p) != "Beta.txt" || e.Tab().Current.Scroll != 2 {
		t.Fatal(p, e.Tab().Current.Scroll)
	}
	e.NewTab()
	if e.TypeaheadActive(now.Add(2150 * time.Millisecond)) {
		t.Fatal("old prefix spilled between tabs")
	}
	e.FindLocked = true
	if p := e.Typeahead('a', now, 2); p != "" {
		t.Fatal("read-only result lock ignored")
	}
}
