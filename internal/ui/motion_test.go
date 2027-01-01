package ui

import (
	"bytes"
	"github.com/ryandaaa/wingo/internal/model"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestFlyoutFadeNoGhostHit(t *testing.T) {
	s := model.New(t.TempDir())
	s.Surface = model.SurfaceDock
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	var m model.MotionController
	n := time.Unix(0, 0)
	s.Motion, _ = m.Sync(n, "", "", "", "", false, false)
	base := e.Render(s, 900, 600, 1)
	s.Panel = "Start"
	s.Motion, _ = m.Sync(n, "Start", "", "", "panel:Start", false, false)
	f := e.Render(s, 900, 600, 1)
	s.Motion, _ = m.Sync(n.Add(200*time.Millisecond), "Start", "", "", "panel:Start", false, false)
	full := e.Render(s, 900, 600, 1)
	var p model.Rect
	for _, h := range full.Hits {
		if h.Label == "Panel" {
			p = h.Rect
		}
	}
	x, y := int(p.X+p.W/2), int(p.Y+8)
	if p.W == 0 || f.Image.RGBAAt(x, y).A != 0 || full.Image.RGBAAt(x, y).A != 255 {
		t.Fatal("opening opacity mismatch", p)
	}
	s.Panel = ""
	s.Motion, _ = m.Sync(n.Add(210*time.Millisecond), "", "", "", "", false, false)
	s.Motion, _ = m.Sync(n.Add(270*time.Millisecond), "", "", "", "", false, false)
	fade := e.Render(s, 900, 600, 1)
	if a := fade.Image.RGBAAt(x, y).A; a == 0 || a == 255 || fade.HitAt(float64(x), float64(y)) != "" {
		t.Fatal("fading panel should not intercept click", a)
	}
	s.Motion, _ = m.Sync(n.Add(time.Second), "", "", "", "", false, false)
	end := e.Render(s, 900, 600, 1)
	if !bytes.Equal(base.Image.Pix, end.Image.Pix) {
		t.Fatal("closing left visual artifacts")
	}
}
func TestExplorerColumnsIgnoreMotion(t *testing.T) {
	root, err := model.SampleRoot()
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(root)
	s := model.New(root)
	s.Surface = model.SurfaceWindow
	s.Window = "Files"
	s.Explorer.Jump(filepath.Join(root, "Documents"))
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	f := e.Render(s, 950, 650, 1)
	s.Motion = model.MotionVisual{Ready: true, Hover: model.MotionPair{Current: "go:" + filepath.Join(root, "Documents", "WinGo"), CurrentValue: .4}}
	g := e.Render(s, 950, 650, 1)
	if !bytes.Equal(f.Image.Pix, g.Image.Pix) {
		t.Fatal("column hover animated")
	}
}
func TestStartPanelContained(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	for _, v := range []struct {
		w, h  int
		scale float64
	}{{1366, 768, 1}, {1366, 768, 1.5}, {720, 480, 1.5}, {480, 320, 1.25}, {320, 240, 1}} {
		for _, panel := range []string{"Start", "Search", "All apps", "Quick"} {
			s := model.New(t.TempDir())
			s.Surface = model.SurfaceDock
			s.Panel = panel
			s.Recent = []string{"a.txt", "b.txt", "c.txt", "d.txt", "e.txt"}
			if panel == "Search" {
				s.Query = "Jelajah"
			}
			f := e.Render(s, v.w, v.h, v.scale)
			var p model.Rect
			got := false
			for _, hit := range f.Hits {
				if hit.Label == "Panel" {
					p = hit.Rect
					got = true
					continue
				}
				if !got {
					continue
				}
				r := hit.Rect
				if r.X < p.X-1 || r.Y < p.Y-1 || r.Right() > p.Right()+1 || r.Bottom() > p.Bottom()+1 {
					t.Fatalf("%s %v %s %+v outside %+v", panel, v, hit.Label, r, p)
				}
			}
			if !got {
				t.Fatal("missing panel", panel)
			}
		}
	}
}
func BenchmarkDockReusable(b *testing.B) {
	e, _ := New()
	defer e.Close()
	s := model.New(b.TempDir())
	s.Surface = model.SurfaceDock
	f := e.Render(s, 1920, 1080, 1)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		f = e.RenderReusable(s, 1920, 1080, 1, f.Image)
	}
}

func BenchmarkDockFresh(b *testing.B) {
	e, _ := New()
	defer e.Close()
	s := model.New(b.TempDir())
	s.Surface = model.SurfaceDock
	e.Render(s, 1920, 1080, 1)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		e.Render(s, 1920, 1080, 1)
	}
}
func BenchmarkPanelReusable(b *testing.B) {
	e, _ := New()
	defer e.Close()
	s := model.New(b.TempDir())
	s.Surface = model.SurfaceDock
	s.Panel = "Start"
	s.Motion = model.MotionVisual{Ready: true, Panel: model.MotionPair{Current: "Start", CurrentValue: .65}}
	f := e.Render(s, 1920, 1080, 1)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		f = e.RenderReusable(s, 1920, 1080, 1, f.Image)
	}
}

func TestPanelCachedFrameMatchesFullRender(t *testing.T) {
	s := model.New(t.TempDir())
	s.Surface = model.SurfaceDock
	s.Panel = "Start"
	s.Motion = model.MotionVisual{Ready: true, Panel: model.MotionPair{Current: "Start", CurrentValue: .6}}
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	f := e.Render(s, 1100, 700, 1)
	s.Motion.Panel.CurrentValue = .86
	cached := e.RenderReusable(s, 1100, 700, 1, f.Image, true)
	fresh := e.Render(s, 1100, 700, 1)
	if !bytes.Equal(cached.Image.Pix, fresh.Image.Pix) || len(cached.Hits) != len(fresh.Hits) {
		t.Fatal("cached transition mismatch")
	}
	s.Motion.Hover = model.MotionPair{Current: "app:Files", CurrentValue: .7}
	cached = e.RenderReusable(s, 1100, 700, 1, cached.Image, true)
	fresh = e.Render(s, 1100, 700, 1)
	if !bytes.Equal(cached.Image.Pix, fresh.Image.Pix) {
		t.Fatal("cached hover did not invalidate")
	}
}
func BenchmarkPanelOpacityCached(b *testing.B) {
	e, _ := New()
	defer e.Close()
	s := model.New(b.TempDir())
	s.Surface = model.SurfaceDock
	s.Panel = "Start"
	s.Motion = model.MotionVisual{Ready: true, Panel: model.MotionPair{Current: "Start", CurrentValue: .65}}
	f := e.Render(s, 1920, 1080, 1)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.Motion.Panel.CurrentValue = float64((i%9)+1) / 10
		f = e.RenderReusable(s, 1920, 1080, 1, f.Image, true)
	}
}
