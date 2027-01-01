package ui

import (
	"github.com/ryandaaa/wingo/internal/model"
	"testing"
)

func TestOverlayDesktopKeepsOnlyOwnedDesktopSurface(t *testing.T) {
	s := model.New(t.TempDir())
	s.Surface = model.SurfaceDesktop
	s.Explorer.ReadOnly = true
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	f := e.Render(s, 1366, 768, 1)
	if hitCount(f, "desktop-icon:pc") != 1 || hitCount(f, "desktop-icon:bin") != 1 || hitCount(f, "desktop-icon:studio") != 1 {
		t.Fatal("desktop icons missing")
	}
	if hitCount(f, "panel:Start") != 0 || hitCount(f, "panel:Quick") != 0 {
		t.Fatal("desktop duplicated dock")
	}
	if !s.CanDrag("desktop-icon:pc") {
		t.Fatal("desktop drag disabled")
	}
	s.Context("desktop:background", 100, 200)
	found := false
	for _, v := range s.Menu.Items {
		if v.Action == "shell:return" {
			found = true
		}
	}
	if !found {
		t.Fatal("desktop needs Return to Windows")
	}
}
