//go:build windows

package native

import (
	"image"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/ryandaaa/wingo/internal/model"
	"github.com/ryandaaa/wingo/internal/ui"
)

// Actual desktop action dispatch with a disposable preferences directory;
// no real desktop shortcuts/window layout are touched.
func TestDesktopCheckpointNativeActions(t *testing.T) {
	s := model.New(t.TempDir())
	s.Surface = model.SurfaceDesktop
	s.NativeMode = true
	config := filepath.Join(t.TempDir(), "settings.json")
	h := &host{state: s, configPath: config, frame: ui.Frame{Image: image.NewRGBA(image.Rect(0, 0, 1000, 700)), Scale: 1}}
	if e := model.SavePreferences(config, s.Preferences()); e != nil {
		t.Fatal(e)
	}
	captured := s.CaptureDesktopLayout(1000, 700)
	if !h.desktopAction("desktop:save-layout") || !s.DesktopLayoutSaved || s.Status != "" {
		t.Fatal("save dispatch", s.Status)
	}
	p := s.Preferences()
	p.DesktopPositions = map[string]model.DesktopCell{"pc": {4, 2}}
	p.Dark = true
	if e := model.SavePreferences(config, p); e != nil {
		t.Fatal(e)
	}
	if !h.desktopAction("desktop:restore-layout") || !s.DesktopLayoutPrevious || !s.Dark || !reflect.DeepEqual(s.DesktopPositions, captured) {
		t.Fatal("restore dispatch", s.Status)
	}
	p, e := model.LoadPreferences(config)
	if e != nil || !reflect.DeepEqual(p.DesktopPositions, captured) {
		t.Fatal("restore not persisted", e)
	}
	if !h.desktopAction("desktop:icon-size:large") || s.DesktopIconSize != "large" || !reflect.DeepEqual(s.DesktopPositions, captured) {
		t.Fatal("size dispatch changed layout", s.Status)
	}
	h2 := &host{state: model.New(t.TempDir()), configPath: config}
	h2.watchDesktopCheckpoint()
	if !h2.state.DesktopLayoutPrevious || !h2.state.DesktopLayoutSaved || h2.state.DesktopIconSize != "large" {
		t.Fatal("checkpoint unavailable in restarted host")
	}
	if !h.desktopAction("desktop:restore-previous-layout") || !reflect.DeepEqual(s.DesktopPositions, map[string]model.DesktopCell{"pc": {4, 2}}) {
		t.Fatal("previous restore dispatch", s.Status)
	}
}
