package model

import (
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"os"
	"path/filepath"
	"testing"
)

func TestWallpaperAccentDominantHueAndContrast(t *testing.T) {
	im := image.NewRGBA(image.Rect(0, 0, 100, 100))
	draw.Draw(im, im.Bounds(), image.NewUniform(color.RGBA{65, 122, 192, 255}), image.Point{}, draw.Src)
	draw.Draw(im, image.Rect(0, 0, 10, 10), image.NewUniform(color.RGBA{255, 35, 10, 255}), image.Point{}, draw.Src)
	got := WallpaperAccent(im)
	if got != WallpaperAccent(im) {
		t.Fatal("unstable hue")
	}
	// Predominantly blue field must not become green or red due to ornament.
	var r, g, b uint8
	if _, e := fmt.Sscanf(got, "#%02x%02x%02x", &r, &g, &b); e != nil || b <= r || b <= g {
		t.Fatal(got, e)
	}
	if accentLum(float64(r)/255, float64(g)/255, float64(b)/255) > .18 {
		t.Fatal("primary contrast", got)
	}
	draw.Draw(im, im.Bounds(), image.NewUniform(color.RGBA{120, 120, 120, 255}), image.Point{}, draw.Src)
	if WallpaperAccent(im) != "#24272d" {
		t.Fatal("grayscale color invented")
	}
	if WallpaperAccent(nil) != DefaultBloomAccent {
		t.Fatal("default wallpaper")
	}
}
func TestWallpaperAutomaticAccentPreferences(t *testing.T) {
	s := New(t.TempDir())
	s.Accent = "#4233a0"
	s.WallpaperPath = filepath.Join(t.TempDir(), "sky.png")
	s.WallpaperAccent = "#235172"
	s.SetAccent("auto")
	if s.EffectiveAccent() != "#235172" || s.Accent != "#4233a0" {
		t.Fatal("automatic overwrote manual")
	}
	p := s.Preferences()
	other := New(t.TempDir())
	other.ApplyPreferences(p)
	if other.EffectiveAccent() != s.EffectiveAccent() {
		t.Fatal("saved automatic mode")
	}
	other.SetAccent("#853468")
	if other.EffectiveAccent() != "#853468" || other.AccentMode != "" {
		t.Fatal("manual preset")
	}
	stale := p
	stale.WallpaperPath = filepath.Join(t.TempDir(), "old.png")
	stale.WallpaperAccent = "#a23f1a"
	if merged := MergePreferences(p, stale, "wallpaper:accent"); merged.WallpaperAccent != p.WallpaperAccent {
		t.Fatal("stale worker overwrote new wallpaper")
	}
}

func TestOlderStagingProcessCannotEraseAutomaticMode(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	p := Preferences{Accent: "#185243", AccentMode: WallpaperAccentMode, WallpaperPath: filepath.Join(dir, "sky.png"), WallpaperAccent: "#235172"}
	if e := SavePreferences(path, p); e != nil {
		t.Fatal(e)
	}
	// Simulate CP148's JSON marshal, which knows neither of the new keys.
	b, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	var m map[string]any
	if e = json.Unmarshal(b, &m); e != nil {
		t.Fatal(e)
	}
	delete(m, "AccentMode")
	delete(m, "WallpaperAccent")
	m["Dark"] = true
	b, _ = json.Marshal(m)
	if e = os.WriteFile(path, b, 0600); e != nil {
		t.Fatal(e)
	}
	got, e := LoadPreferences(path)
	if e != nil || got.AccentMode != WallpaperAccentMode || got.WallpaperAccent != "#235172" || !got.Dark {
		t.Fatal(got, e)
	}
	m["Accent"] = "#853468"
	b, _ = json.Marshal(m)
	if e = os.WriteFile(path, b, 0600); e != nil {
		t.Fatal(e)
	}
	got, e = LoadPreferences(path)
	if e != nil || got.AccentMode != "" || got.Accent != "#853468" {
		t.Fatal("old Studio manual selection lost", got, e)
	}
}
