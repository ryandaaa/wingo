package ui

import (
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGridScrollStartsAtRowBoundary(t *testing.T) {
	s := model.New(t.TempDir())
	s.Window = "Files"
	s.Explorer.Jump(s.Explorer.Root)
	s.Explorer.Tab().View = model.Grid
	for i := 0; i < 40; i++ {
		if err := os.WriteFile(filepath.Join(s.Explorer.Root, fmt.Sprintf("item-%02d.txt", i)), nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	s.Explorer.Tab().Current.Scroll = 7
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	f := e.Render(s, 1000, 700, 1)
	first := ""
	firstY := 0.
	cols := 0
	for _, h := range f.Hits {
		if !strings.HasPrefix(h.Action, "select:") {
			continue
		}
		p := strings.TrimPrefix(h.Action, "select:")
		if filepath.Dir(p) != s.Explorer.Root {
			continue
		}
		if first == "" {
			first = p
			firstY = h.Rect.Y
		}
		if h.Rect.Y == firstY {
			cols++
		}
	}
	if cols < 2 {
		t.Fatal("grid missing", cols)
	}
	rowStart := 7 / cols * cols
	if filepath.Base(first) != fmt.Sprintf("item-%02d.txt", rowStart) {
		t.Fatal(first, rowStart, cols)
	}
	for _, r := range f.Scrolls {
		if r.Path == s.Explorer.Root && r.Limit%cols != 0 {
			t.Fatal("unaligned limit", r.Limit, cols)
		}
	}
}
