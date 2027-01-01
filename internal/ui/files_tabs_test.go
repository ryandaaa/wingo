package ui

import (
	"fmt"
	"testing"

	"github.com/ryandaaa/wingo/internal/model"
)

func TestFilesVerticalTabsAdaptiveRailScrollingAndStableClose(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	for _, w := range []int{690, 1184} {
		for _, scale := range []float64{1, 1.25, 1.5} {
			s := model.New(t.TempDir())
			s.Window = "Files"
			s.Surface = model.SurfaceWindow
			for i := 1; i < 20; i++ {
				s.Explorer.NewTab()
			}
			s.Explorer.SelectTab(0)
			render := func() Frame { return e.Render(s, int(float64(w)*scale), int(640*scale), scale) }
			f := render()
			box := func(f Frame, a string) model.Rect {
				for _, h := range f.Hits {
					if h.Action == a {
						return h.Rect
					}
				}
				return model.Rect{}
			}
			one, two := box(f, "tab:0"), box(f, "tab:1")
			plus := box(f, "newtab")
			nav := box(f, "jump:")
			if one.W <= 0 || one.X != two.X || two.Y <= one.Y || one.Right() >= nav.X || plus.Bottom() > one.Y {
				t.Fatalf("invalid rail layout %d %.2f: %v %v %v %v", w, scale, one, two, plus, nav)
			}
			if box(f, "untab:0").W != 0 {
				t.Fatal("idle close clickable")
			}
			s.Hover = "tab:0"
			f = render()
			close := box(f, "untab:0")
			if close.W == 0 || box(f, "tab:0") != one || box(f, "newtab") != plus ||
				f.HitAt((close.X+close.W/2)*scale, (close.Y+close.H/2)*scale) != "untab:0" {
				t.Fatal("hover close unstable")
			}
			limit, capacity := 0, 0
			for _, r := range f.Scrolls {
				if r.Path == "@files-tabs" {
					limit = r.Limit
					capacity = max(1, int(r.Rect.H/model.FilesTabRowPitch))
				}
			}
			if limit <= 0 {
				t.Fatal("overflow rail not scrollable")
			}
			s.Explorer.ScrollTabRail(capacity, limit)
			f = render()
			if box(f, "tab:0").W != 0 || box(f, fmt.Sprintf("tab:%d", len(s.Explorer.Tabs)-1)).W == 0 || box(f, "newtab") != plus {
				t.Fatal("last tab unreachable or plus shifted")
			}
			s.Explorer.SelectTab(0)
			if box(render(), "tab:0").W == 0 {
				t.Fatal("keyboard tab selection does not reveal tab")
			}
			s.Explorer.ReorderTab(0, 2, true)
			if s.Explorer.Active != 2 || box(render(), "tab:2").W == 0 {
				t.Fatal("reordering lost active tab")
			}
		}
	}
}

func TestFilesNumberedRailCollapseIndependentOfNavigation(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	s := model.New(t.TempDir())
	s.Window = "Files"
	s.Surface = model.SurfaceWindow
	for i := 1; i < 12; i++ {
		s.Explorer.NewTab()
	}
	s.Explorer.SelectTab(0)
	for _, scale := range []float64{1, 1.25, 1.5} {
		s.FilesTabRailMode = ""
		render := func(w float64) Frame { return e.Render(s, int(w*scale), int(640*scale), scale) }
		box := func(f Frame, a string) model.Rect {
			for _, h := range f.Hits {
				if h.Action == a {
					return h.Rect
				}
			}
			return model.Rect{}
		}
		f := render(1184)
		wide := box(f, "tab:0")
		if box(f, "tabs:collapse").W == 0 {
			t.Fatal("missing minimize rail button")
		}
		s.Act("tabs:collapse")
		f = render(1184)
		narrow := box(f, "tab:0")
		expand := box(f, "tabs:expand")
		if narrow.W >= wide.W || expand.W == 0 || box(f, "jump:").W == 0 || s.FilesSidebarHidden {
			t.Fatal("rail minimize affected navigation")
		}
		if box(f, "tab:1").Y <= narrow.Y || box(f, "newtab").W == 0 || expand.Y <= box(f, "tab:1").Bottom() {
			t.Fatal("compact layout overlap")
		}
		seen := false
		for _, h := range f.Hits {
			if h.Action == "tab:0" && h.Label == "Tab #1: Home" {
				seen = true
			}
		}
		if !seen {
			t.Fatal("numbered tab lacks accessible title")
		}
		s.Act("sidebar:toggle")
		f = render(1184)
		if box(f, "tab:0") != narrow || box(f, "jump:").W != 0 || box(f, "tabs:expand").W == 0 {
			t.Fatal("navigation toggle disturbed tab rail")
		}
		s.Act("sidebar:toggle")
		s.Act("tabs:expand")
		f = render(1184)
		if box(f, "tab:0") != wide || box(f, "tabs:collapse").W == 0 {
			t.Fatal("tab rail expand failed")
		}
		if box(render(690), "tab:0").W <= narrow.W {
			t.Fatal("manual expand at compact width lost")
		}
		if box(render(480), "tab:0").W != narrow.W || box(render(480), "tabs:collapse").W != 0 {
			t.Fatal("forced narrow safety failed")
		}
	}
}
