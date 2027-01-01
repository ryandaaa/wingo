//go:build windows

package native

import (
	"github.com/ryandaaa/wingo/internal/model"
	"path/filepath"
	"testing"
)

func TestAppearanceLooksNativeDispatch(t *testing.T) {
	s := model.New(t.TempDir())
	s.Window = "Studio"
	s.Surface = model.SurfaceWindow
	s.NativeMode = true
	config := filepath.Join(t.TempDir(), "settings.json")
	h := &host{state: s, configPath: config}
	if !h.lookAction("studio:looks") || s.StudioPage != "Looks" {
		t.Fatal("page unavailable")
	}
	if !h.lookAction("looks:save:1:empty") || s.AppearanceLooks.Slots[0] == nil {
		t.Fatal(s.LooksStatus)
	}
	other := s.Preferences()
	other.Dark = true
	other.Tone = "Mist"
	other.Accent = "#245d85"
	other.Pinned = []string{"Notes"}
	other.ReducedMotion = true
	if e := model.SavePreferences(config, other); e != nil {
		t.Fatal(e)
	}
	if !h.lookAction("looks:apply:1:"+model.LookToken(s.AppearanceLooks.Slots[0])) || s.Dark || s.AppearanceLooks.Previous == nil || !s.ReducedMotion || len(s.Pinned) != 1 || s.Pinned[0] != "Notes" {
		t.Fatal(s.LooksStatus)
	}
	h2 := &host{state: model.New(t.TempDir()), configPath: config}
	h2.state.Window = "Studio"
	h2.state.NativeMode = true
	h2.state.ApplyPreferences(s.Preferences())
	if !h2.lookAction("studio:looks") || h2.state.AppearanceLooks.Previous == nil {
		t.Fatal("restart lost previous")
	}
	if !h2.lookAction("looks:apply:previous:"+model.LookToken(h2.state.AppearanceLooks.Previous)) || !h2.state.Dark || h2.state.Tone != "Mist" {
		t.Fatal(h2.state.LooksStatus)
	}
}
