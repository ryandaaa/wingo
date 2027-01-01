package ui

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/ryandaaa/wingo/internal/model"
)

func TestColumnsEqualWorkspaceWidthsAndLatestThree(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	root := t.TempDir()
	paths := []string{root}
	for _, name := range []string{"First", "Second", "Third"} {
		p := filepath.Join(paths[len(paths)-1], name)
		if err := os.Mkdir(p, 0700); err != nil {
			t.Fatal(err)
		}
		paths = append(paths, p)
	}
	for _, p := range paths {
		if err := os.WriteFile(filepath.Join(p, "file.txt"), []byte("file"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, scale := range []float64{1, 1.25, 1.5} {
		s := model.New(root)
		s.Surface = model.SurfaceWindow
		s.Window = "Files"
		s.Explorer.Jump(paths[0])
		check := func(depth int, detail bool) Frame {
			t.Helper()
			f := e.Render(s, int(1280*scale), int(800*scale), scale)
			var work model.Rect
			for _, h := range f.Hits {
				if h.Action == "noop" && h.Label == "Files content" {
					work = h.Rect
				}
			}
			n := min(depth, 3)
			want := (work.W - 44 - 10*float64(n-1)) / float64(n)
			for i, p := range paths {
				var region model.Rect
				for _, r := range f.Scrolls {
					if r.Path == p {
						region = r.Rect
					}
				}
				if i >= depth || i < depth-n {
					if region.W != 0 || hitCount(f, "select:"+filepath.Join(p, "file.txt")) != 0 {
						t.Fatalf("hidden ancestor still rendered or interactive: depth %d index %d", depth, i)
					}
					continue
				}
				if region.W < want-.01 || region.W > want+.01 || region.X < work.X+22-.01 ||
					region.Right() > work.Right()-22+.01 {
					t.Fatalf("incorrect column width at depth %d scale %.2f: %+v want %.2f", depth, scale, region, want)
				}
			}
			if (hitCount(f, "detail:close") == 1) != detail {
				t.Fatalf("inspector visibility at depth %d", depth)
			}
			return f
		}
		check(1, false)
		s.Act("detail")
		check(1, true)
		s.Explorer.Go(paths[1])
		check(2, true)
		s.Explorer.Go(paths[2])
		f := check(3, false)
		if hitCount(f, "detail") != 1 {
			t.Fatal("detail cannot be reopened from deep trail")
		}
		s.Explorer.Select(filepath.Join(paths[2], "file.txt"))
		s.Act("detail")
		f = e.Render(s, int(1280*scale), int(800*scale), scale)
		if hitCount(f, "detail:close") != 1 || hitCount(f, "detail") != 0 ||
			s.Explorer.Tab().Current.Selected != filepath.Join(paths[2], "file.txt") {
			t.Fatal("explicit deep inspector must open on the selected file")
		}
		s.Act("detail:close")
		check(3, false)
		s.Explorer.Go(paths[3])
		check(4, false)
		s.Explorer.Back()
		check(3, false)
		s.Explorer.Back()
		check(2, true)
	}
}

func TestColumnsHoverAndPressDoNotMoveHit(t *testing.T) {
	root := t.TempDir()
	p := filepath.Join(root, "Folder")
	if err := os.Mkdir(p, 0700); err != nil {
		t.Fatal(err)
	}
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	s := model.New(root)
	s.Surface = model.SurfaceWindow
	s.Window = "Files"
	s.Explorer.Jump(root)
	action := "go:" + p
	hit := func(f Frame) model.Rect {
		for _, h := range f.Hits {
			if h.Action == action {
				return h.Rect
			}
		}
		return model.Rect{}
	}
	for _, dark := range []bool{false, true} {
		s.Dark = dark
		s.Hover = ""
		s.Motion = model.MotionVisual{}
		a := e.Render(s, 1120, 700, 1)
		s.Hover = action
		b := e.Render(s, 1120, 700, 1)
		s.Motion = model.MotionVisual{Ready: true, Press: model.MotionPair{Current: action, CurrentValue: 1}}
		z := e.Render(s, 1120, 700, 1)
		if hit(a).W == 0 || hit(a) != hit(b) || hit(b) != hit(z) {
			t.Fatal("hover or press shifted folder hit target")
		}
		if bytes.Equal(a.Image.Pix, b.Image.Pix) || bytes.Equal(b.Image.Pix, z.Image.Pix) {
			t.Fatal("missing hover or press feedback")
		}
	}
}
