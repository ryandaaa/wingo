package ui

import (
	"github.com/ryandaaa/wingo/internal/model"
	"testing"
)

func TestNetworkPinSidebarIsAnExplicitReadOnlyRoute(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	s := model.New(t.TempDir())
	s.Surface = model.SurfaceWindow
	s.Window = "Files"
	s.NativeMode = true
	s.Explorer.ReadOnly = true
	pin := `\\server\Team Docs`
	s.ApplyPreferences(model.Preferences{FolderPins: []string{pin}})
	// Render from a local fixture; no path on the fake server is opened.
	f := e.Render(s, 1100, 700, 1)
	hitRect(t, f, "folderpin:open:"+pin)
	s.Context("folderpin:open:"+pin, 100, 100)
	f = e.Render(s, 1100, 700, 1)
	hitRect(t, f, "menu:folderpin:open:"+pin)
	hitRect(t, f, "menu:folderpin:remove:"+pin)
	for _, v := range s.Menu.Items {
		if v.Action == "live-edit:enable" || v.Action == "folder-command:current" {
			t.Fatal("unsafe network action", v)
		}
	}
}
