package ui

import (
	"github.com/ryandaaa/wingo/internal/model"
	"testing"
)

func TestShortcutResetActionOnlyOnEditableCustomRow(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	s := model.New(t.TempDir())
	s.NativeMode = true
	s.Surface = model.SurfaceDock
	s.Panel = "Shortcuts"
	s.ShortcutOverrides = map[string]model.ShortcutChord{"Search": {Mods: 3, Key: 'J'}, "Run": {Mods: 3, Key: 'K'}}
	for _, scale := range []float64{1, 1.5} {
		f := e.Render(s, 1366, 768, scale)
		edit := hitRect(t, f, "shortcut:edit:Search")
		reset := hitRect(t, f, "shortcut:reset:Search")
		if edit.Right() > reset.X {
			t.Fatal("reset hit overlaps editing")
		}
		s.OverlayBrutal = true
		f = e.Render(s, 1366, 768, scale)
		for _, h := range f.Hits {
			if h.Action == "shortcut:reset:Run" || h.Action == "shortcut:edit:Run" || h.Action == "shortcut:reset:Files" {
				t.Fatal("unexpected action", h.Action)
			}
		}
		s.OverlayBrutal = false
	}
}
