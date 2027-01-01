package ui

import (
	"bytes"
	"github.com/ryandaaa/wingo/internal/model"
	"os"
	"path/filepath"
	"testing"
)

func TestSceneMatrix(t *testing.T) {
	root, err := model.SampleRoot()
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(root)
	// Model creates a test-only root; no host system mutations.
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	for _, scale := range []float64{1, 1.25, 1.5} {
		for _, dark := range []bool{false, true} {
			for _, panel := range []string{"", "Start", "Quick", "Inbox", "All apps", "Tray", "Audio", "Accessibility"} {
				s := model.New(root)
				s.Dark = dark
				s.Panel = panel
				f := e.Render(s, int(1366*scale), int(768*scale), scale)
				if len(f.Hits) < 10 {
					t.Fatalf("empty scene %s", panel)
				}
				for _, h := range f.Hits {
					if h.Rect.W <= 0 || h.Rect.H <= 0 {
						t.Fatalf("invalid target %+v", h)
					}
				}
				if f.HitAt(0, 0) != "" {
					t.Fatal("unexpected desktop hit")
				}
			}
		}
	}
}
func TestExplorerActions(t *testing.T) {
	root := t.TempDir()
	s := model.New(root)
	s.Window = "Files"
	s.Explorer.Go(root)
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	f := e.Render(s, 1366, 768, 1)
	found := false
	for _, h := range f.Hits {
		if h.Action == "newfolder" {
			a := f.HitAt(h.Rect.X+h.Rect.W/2, h.Rect.Y+h.Rect.H/2)
			if a != "newfolder" {
				t.Fatal(a)
			}
			found = true
			break
		}
	}
	if !found {
		t.Fatal("missing new folder")
	}
	s.Act("newfolder")
	for _, r := range "Design" {
		s.Input(r)
	}
	s.Enter()
	s.Act("go:" + filepath.Join(root, "Design"))
	f = e.Render(s, 1366, 768, 1)
	if len(f.Hits) < 20 {
		t.Fatal("navigation failed")
	}
}
func BenchmarkDesktop(b *testing.B) {
	e, err := New()
	if err != nil {
		b.Fatal(err)
	}
	defer e.Close()
	s := model.New(b.TempDir())
	e.Render(s, 1366, 768, 1)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		e.Render(s, 1366, 768, 1)
	}
}
func TestReducedMotionStable(t *testing.T) {
	s := model.New(t.TempDir())
	s.Panel = "Quick"
	s.ReducedMotion = true
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	s.Animation = .2
	s.AnimAction = "panel:Quick"
	f := e.Render(s, 1000, 600, 1)
	s.Animation = 1
	g := e.Render(s, 1000, 600, 1)
	if !bytes.Equal(f.Image.Pix, g.Image.Pix) {
		t.Fatal("reduced motion changed frame")
	}
}
func TestCompactDPI(t *testing.T) {
	s := model.New(t.TempDir())
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	for _, p := range []string{"Quick", "Start", "Inbox", "Wi-Fi", "Audio"} {
		s.Panel = p
		f := e.Render(s, 1366, 768, 1.5)
		for _, h := range f.Hits {
			if h.Rect.X < 0 || h.Rect.Y < 0 || h.Rect.Right() > float64(1366)/1.5+1 || h.Rect.Bottom() > float64(768)/1.5+1 {
				t.Fatalf("%s out of viewport: %+v", p, h)
			}
		}
	}
}
