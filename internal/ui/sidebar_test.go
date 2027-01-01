package ui

import (
	"github.com/ryandaaa/wingo/internal/model"
	"os"
	"path/filepath"
	"testing"
)

func TestSidebarCollapseResizeAndCompactScroll(t *testing.T) {
	root, err := model.SampleRoot()
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(root)
	s := model.New(root)
	s.Window = "Files"
	s.Surface = model.SurfaceWindow
	path := filepath.Join(root, "Documents", "WinGo")
	s.Explorer.Jump(filepath.Join(root, "Documents"))
	s.Explorer.Go(path)
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	f := e.Render(s, 1035, 660, 1.5)
	var grip model.Rect
	hasGrip := false
	maxScroll := 0
	for _, h := range f.Hits {
		if h.Action == "sidebar:resize" {
			grip = h.Rect
			hasGrip = true
		}
	}
	for _, r := range f.Scrolls {
		if r.Path == "@files-sidebar" {
			maxScroll = r.Limit
		}
	}
	if !hasGrip || maxScroll <= 0 {
		t.Fatal("missing grip/scroll", hasGrip, maxScroll)
	}
	s.FilesSidebarScroll = maxScroll
	f = e.Render(s, 1035, 660, 1.5)
	found := false
	for _, h := range f.Hits {
		if h.Action == "jump:"+filepath.Join(root, "Recycle Bin") {
			found = true
		}
	}
	if !found {
		t.Fatal("last sidebar item unreachable")
	}
	s.FilesSidebarScroll = 0
	s.ResizeFilesSidebar(230, 690)
	f = e.Render(s, 1035, 660, 1.5)
	for _, h := range f.Hits {
		if h.Action == "sidebar:resize" && h.Rect.X <= grip.X {
			t.Fatal("grip did not move")
		}
	}
	s.Act("sidebar:toggle")
	f = e.Render(s, 1035, 660, 1.5)
	for _, h := range f.Hits {
		if h.Action == "sidebar:resize" || h.Action == "jump:" {
			t.Fatal("collapsed sidebar still interactive", h)
		}
	}
	if s.Explorer.Tab().Current.Path != path {
		t.Fatal("location changed")
	}
	s.Act("sidebar:toggle")
	if s.EffectiveFilesSidebar(690) != 230 {
		t.Fatal("width lost")
	}
}
