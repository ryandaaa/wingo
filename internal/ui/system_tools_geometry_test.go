package ui

import (
	"github.com/ryandaaa/wingo/internal/model"
	"testing"
)

func TestSystemToolsToolbarGeometry(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	s := model.New(t.TempDir())
	s.Surface = model.SurfaceWindow
	for _, scale := range []float64{1, 1.25, 1.5} {
		s.Window = "Events"
		s.EventLog.Channel = "System"
		f := e.Render(s, 1366, 768, scale)
		sameControlY(t, f, "focus:events", "event:refresh")
		sameControlY(t, f, "event:System", "event:Warnings")
		s.Window = "Devices"
		f = e.Render(s, 1366, 768, scale)
		sameControlY(t, f, "focus:inventory", "inventory:refresh")
		s.Window = "Registry"
		s.Registry.Init()
		s.Registry.Navigate("HKCU\\Software\\WinGo")
		f = e.Render(s, 1366, 768, scale)
		sameControlY(t, f, "focus:registry-search", "registry:refresh")
		sameControlY(t, f, "registry:crumb:HKCU", "registry:crumb:HKCU\\Software")
	}
}

func TestRegistryScalarDetailCopyStaysInValueField(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	s := model.New(t.TempDir())
	s.Surface = model.SurfaceWindow
	s.Window = "Registry"
	s.Registry.Init()
	v := model.RegistryValueMeta{Name: "Accent", Kind: 1, Size: 16, Known: true}
	v.ID = model.RegistryValueID(s.Registry.Key, v.Name)
	s.Registry.Apply(model.RegistrySnapshot{Key: s.Registry.Key, Values: []model.RegistryValueMeta{v}})
	s.Registry.Selected = v.ID
	s.Registry.Detail = model.RegistryValueDetail{Key: s.Registry.Key, Meta: v, Text: "#d4c3ff", CopyText: "#d4c3ff"}
	for _, scale := range []float64{1, 1.25, 1.5} {
		f := e.Render(s, 1366, 800, scale)
		var copy model.Rect
		var close model.Rect
		for _, h := range f.Hits {
			if h.Action == "registry:copy" {
				copy = h.Rect
			}
			if h.Action == "registry:close-detail" {
				close = h.Rect
			}
		}
		if copy.W == 0 || close.W == 0 || copy.Y <= close.Bottom() || copy.Right()*scale >= 1366 || copy.Bottom()*scale >= 800 {
			t.Fatal(scale, copy, close)
		}
	}
}
