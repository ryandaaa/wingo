package model

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestAppearanceLooksSaveApplyPreviousAndPreserve(t *testing.T) {
	config := filepath.Join(t.TempDir(), "settings.json")
	initial := Preferences{Accent: "#245d85", Tone: "Mist", Dark: true, AccentMode: WallpaperAccentMode, WallpaperAccent: "#853468", WallpaperPath: "C:\\wallpaper.png", ReducedMotion: true, Pinned: []string{"Files"}, DesktopPositions: map[string]DesktopCell{"pc": {2, 3}}}
	if e := SavePreferences(config, initial); e != nil {
		t.Fatal(e)
	}
	raw, _ := os.ReadFile(config)
	_, c, e := ApplyAppearanceLook(config, "looks:save:1:empty", initial)
	if e != nil || c.Slots[0] == nil {
		t.Fatal(c, e)
	}
	after, _ := os.ReadFile(config)
	if !bytes.Equal(raw, after) {
		t.Fatal("saving changed active prefs")
	}
	// Another utility updates theme and unrelated settings while Studio is open.
	other := initial
	other.Dark = false
	other.Accent = "#a23f1a"
	other.AccentMode = ""
	other.Tone = "Pine"
	other.Pinned = []string{"Notes", "Files"}
	other.WallpaperAccent = "#24272d"
	other.ReducedMotion = false
	if e = SavePreferences(config, other); e != nil {
		t.Fatal(e)
	}
	if _, _, e = ApplyAppearanceLook(config, "looks:save:2:empty", initial); e == nil {
		t.Fatal("stale displayed appearance saved")
	}
	if _, _, e = ApplyAppearanceLook(config, "looks:save:1:empty", other); e == nil {
		t.Fatal("stale empty slot replaced saved look")
	}
	p, c, e := ApplyAppearanceLook(config, "looks:apply:1:"+LookToken(c.Slots[0]), initial)
	want := LookFromPreferences(initial).Apply(other)
	if e != nil || !reflect.DeepEqual(p, want) || c.Previous == nil || *c.Previous != LookFromPreferences(other) {
		t.Fatal(p, c, e)
	}
	// Reapplying current does not overwrite Previous.
	_, repeat, e := ApplyAppearanceLook(config, "looks:apply:1:"+LookToken(c.Slots[0]), p)
	if e != nil || !reflect.DeepEqual(c, repeat) {
		t.Fatal(repeat, e)
	}
	p, c, e = ApplyAppearanceLook(config, "looks:apply:previous:"+LookToken(c.Previous), p)
	if e != nil || !reflect.DeepEqual(p, other) {
		t.Fatal(p, e)
	}
	// Writing unrelated settings via an existing build cannot remove the sidecar.
	other.Pinned = []string{"Studio"}
	if e = SavePreferences(config, other); e != nil {
		t.Fatal(e)
	}
	got, e := LoadAppearanceLooks(config)
	if e != nil || !reflect.DeepEqual(c, got) {
		t.Fatal(got, e)
	}
	if strings.Contains(string(mustRead(t, AppearanceLooksPath(config))), "wallpaper.png") {
		t.Fatal("stored wallpaper path")
	}
}
func mustRead(t *testing.T, path string) []byte {
	t.Helper()
	b, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	return b
}

func TestAppearanceLooksMalformedRefusesOverwrite(t *testing.T) {
	for _, v := range []string{
		"{}", `{"Version":1,"Slots":[null,null,null,null]}`, `{"Version":1,"Slots":[{"Dark":false,"Accent":"bogus","Tone":"Tray"},null,null]}`, `{"Version":1,"Slots":[null,null,null],"Extra":1}`, strings.Repeat(" ", 4097),
	} {
		config := filepath.Join(t.TempDir(), "settings.json")
		path := AppearanceLooksPath(config)
		if e := os.WriteFile(path, []byte(v), 0600); e != nil {
			t.Fatal(e)
		}
		if _, _, e := ApplyAppearanceLook(config, "looks:save:1:empty", Preferences{}); e == nil {
			t.Fatal("corrupt companion overwritten")
		}
		if string(mustRead(t, path)) != v {
			t.Fatal("data changed")
		}
	}
}
