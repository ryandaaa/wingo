package model

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestDesktopCheckpointKeepsSavedAndPreviousPositions(t *testing.T) {
	config := filepath.Join(t.TempDir(), "settings.json")
	a := map[string]DesktopCell{"bin": {1, 2}, "pc": {2, 1}, "invalid": {3, 3}}
	b := map[string]DesktopCell{"bin": {3, 4}, "studio": {0, 1}}
	base := Preferences{Dark: true, Accent: "#123456", DesktopPositions: b}
	if e := SavePreferences(config, base); e != nil {
		t.Fatal(e)
	}
	before, e := os.ReadFile(config)
	if e != nil {
		t.Fatal(e)
	}
	_, c, e := ApplyDesktopCheckpoint(config, "desktop:save-layout", base, a)
	if e != nil || c.Saved == nil || c.BeforeRestore != nil {
		t.Fatal("save failed", e)
	}
	after, _ := os.ReadFile(config)
	if string(before) != string(after) {
		t.Fatal("save modified current settings")
	}
	// Old utilities can overwrite settings without the companion. The latest
	// concurrent preference value must survive restoring layout.
	base.Dark = false
	if e = SavePreferences(config, base); e != nil {
		t.Fatal(e)
	}
	p, c, e := ApplyDesktopCheckpoint(config, "desktop:restore-layout", Preferences{Dark: true}, nil)
	if e != nil || p.Dark || !reflect.DeepEqual(p.DesktopPositions, CleanDesktopCells(a)) || !reflect.DeepEqual(c.BeforeRestore.Positions, b) {
		t.Fatal("restore did not preserve latest prefs", p, c, e)
	}
	p, c, e = ApplyDesktopCheckpoint(config, "desktop:restore-layout", p, nil)
	if e != nil || !reflect.DeepEqual(c.BeforeRestore.Positions, b) {
		t.Fatal("repeated restore lost preceding layout")
	}
	p, c, e = ApplyDesktopCheckpoint(config, "desktop:restore-previous-layout", p, nil)
	if e != nil || !reflect.DeepEqual(p.DesktopPositions, b) || !reflect.DeepEqual(c.Saved.Positions, CleanDesktopCells(a)) {
		t.Fatal("previous restore consumed saved layout", p, c, e)
	}
	// Corruption fails closed, never replaces the current settings.
	if e = os.WriteFile(DesktopCheckpointPath(config), []byte("{oops"), 0600); e != nil {
		t.Fatal(e)
	}
	prior, _ := os.ReadFile(config)
	if _, _, e = ApplyDesktopCheckpoint(config, "desktop:restore-layout", p, nil); e == nil {
		t.Fatal("corrupt checkpoint accepted")
	}
	now, _ := os.ReadFile(config)
	if string(prior) != string(now) {
		t.Fatal("corrupt checkpoint modified settings")
	}
}
func TestDesktopCheckpointCapturesEffectiveGridNotOnlyDraggedIcons(t *testing.T) {
	s := New(t.TempDir())
	s.Surface = SurfacePreview
	cells := s.CaptureDesktopLayout(1000, 700)
	if len(cells) < 3 {
		t.Fatal("default icons not captured", cells)
	}
	s.NativeMode = true
	s.DesktopLayoutSaved = true
	s.DesktopLayoutPrevious = true
	s.Context("desktop:background", 10, 10)
	has := map[string]bool{}
	for _, i := range s.Menu.Items {
		has[i.Action] = true
	}
	for _, a := range []string{"desktop:save-layout", "desktop:restore-layout", "desktop:restore-previous-layout"} {
		if !has[a] {
			t.Fatal("missing", a)
		}
	}
}
