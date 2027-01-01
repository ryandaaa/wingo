package ui

import (
	"github.com/ryandaaa/wingo/internal/model"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func hitCount(f Frame, action string) int {
	n := 0
	for _, h := range f.Hits {
		if h.Action == action {
			n++
		}
	}
	return n
}
func TestBloomLivingFolderRealInsertsAndDistinctHover(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "WinGo")
	os.MkdirAll(dir, 0700)
	for _, name := range []string{"Design", "Archive"} {
		os.MkdirAll(filepath.Join(dir, name), 0700)
	}
	for _, name := range []string{"README.md", "Desktop.png"} {
		os.WriteFile(filepath.Join(dir, name), []byte("fixture"), 0600)
	}
	s := model.New(root)
	s.Window = "Files"
	s.Explorer.Jump(dir)
	s.Explorer.Detail = true
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	f := e.Render(s, 1366, 768, 1)
	n := 0
	for _, h := range f.Hits {
		if p, ok := strings.CutPrefix(h.Action, "inspector:poster:"); ok {
			n++
			if _, err := os.Stat(p); err != nil {
				t.Fatal("fake insert", p)
			}
			if hitCount(f, "inspector:child:"+p) != 1 {
				t.Fatal("missing independent row", p)
			}
		}
	}
	var work, parent, copyBtn model.Rect
	for _, hit := range f.Hits {
		if hit.Action == "noop" && hit.Label == "Files content" {
			work = hit.Rect
		}
		if hit.Action == "inspector:parent" {
			parent = hit.Rect
		}
		if hit.Action == "inspector:copy:"+dir {
			copyBtn = hit.Rect
		}
	}
	if parent.X-work.Right() < 17 || s.PreviewWindowRect(1366, 768).Right()-copyBtn.Right() < 12 {
		t.Fatal("inspector breathing room", work, parent, copyBtn)
	}
	if n != 3 || hitCount(f, "inspector:parent") != 1 || hitCount(f, "inspector:copy:"+dir) != 1 || hitCount(f, "detail:close") != 1 {
		t.Fatal(n, f.Hits)
	}
	empty := filepath.Join(root, "Empty")
	os.Mkdir(empty, 0700)
	s.Explorer.Jump(empty)
	f = e.Render(s, 1366, 768, 1)
	for _, h := range f.Hits {
		if strings.HasPrefix(h.Action, "inspector:poster:") {
			t.Fatal("fake empty-folder poster")
		}
	}
}
func TestBloomRecentSleeveAndPicturesOnlyWhenEmpty(t *testing.T) {
	root := t.TempDir()
	s := model.New(root)
	s.Window = "Files"
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	f := e.Render(s, 1366, 768, 1)
	if hitCount(f, "recent:pick") != 1 {
		t.Fatal("empty sleeve action missing")
	}
	p := filepath.Join(root, "note.txt")
	os.WriteFile(p, []byte("demo"), 0600)
	s.RecordRecent(p, time.Now(), 4, true)
	f = e.Render(s, 1366, 768, 1)
	if hitCount(f, "recent:details:"+p) != 1 || hitCount(f, "searchfile:"+p) != 0 {
		t.Fatal("recent not featured once")
	}
	pics := filepath.Join(root, "Pictures")
	os.MkdirAll(pics, 0700)
	s.Explorer.Jump(pics)
	f = e.Render(s, 1366, 768, 1)
	if hitCount(f, "pictures:choose") != 1 {
		t.Fatal("genuine empty pictures button missing")
	}
	os.WriteFile(filepath.Join(pics, "image.png"), []byte("fixture"), 0600)
	f = e.Render(s, 1366, 768, 1)
	if hitCount(f, "pictures:choose") != 0 {
		t.Fatal("nonempty folder shown empty")
	}
	os.RemoveAll(pics)
	f = e.Render(s, 1366, 768, 1)
	if hitCount(f, "pictures:choose") != 0 {
		t.Fatal("unavailable folder shown empty")
	}
}

func TestSidebarMotionGeometryAndResponsiveColumnWidths(t *testing.T) {
	root, err := model.SampleRoot()
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(root)
	s := model.New(root)
	s.Window = "Files"
	s.Explorer.Jump(filepath.Join(root, "Documents"))
	s.Explorer.Go(filepath.Join(root, "Documents", "WinGo"))
	s.Explorer.Detail = true
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	s.Motion.SidebarReady = true
	s.Motion.SidebarProgress = 1
	s.Motion.DetailReady = true
	s.Motion.DetailProgress = 0
	a := e.Render(s, 1366, 768, 1)
	s.Motion.SidebarProgress = .5
	s.Motion.DetailProgress = .5
	b := e.Render(s, 1366, 768, 1)
	s.Motion.SidebarProgress = 0
	s.Motion.DetailProgress = 1
	z := e.Render(s, 1366, 768, 1)
	work := func(f Frame) model.Rect {
		for _, h := range f.Hits {
			if h.Action == "noop" && h.Label == "Files content" {
				return h.Rect
			}
		}
		return model.Rect{}
	}
	x1, x2, x3 := work(a).X, work(b).X, work(z).X
	if !(x1 > x2 && x2 > x3) {
		t.Fatal("sidebar did not interpolate", x1, x2, x3)
	}
	for _, h := range b.Hits {
		if h.Action == "sidebar:resize" || h.Action == "detail:close" {
			t.Fatal("animated sidebar hit remained active", h)
		}
	}
	p := "select:" + filepath.Join(root, "Documents", "WinGo", "README.md")
	findW := func(f Frame) float64 {
		for _, h := range f.Hits {
			if h.Action == p {
				return h.Rect.W
			}
		}
		return 0
	}
	for _, f := range []Frame{a, b, z} {
		// The two columns share every frame's available workspace equally,
		// even while sidebar and details interpolate in opposite directions.
		want := (work(f).W - 44 - 10) / 2
		if got := findW(f); got <= 0 || got < want-.01 || got > want+.01 {
			t.Fatalf("columns do not share animated workspace: got %.2f want %.2f", got, want)
		}
	}
}

func TestQuickAccessAndNavigationUseDistinctHoverActions(t *testing.T) {
	root, err := model.SampleRoot()
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(root)
	s := model.New(root)
	s.Window = "Files"
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	f := e.Render(s, 1366, 768, 1)
	p := filepath.Join(root, "Documents")
	if hitCount(f, "jump:"+p) != 1 || hitCount(f, "qa:jump:"+p) != 1 {
		t.Fatal("quick access and sidebar hover identity")
	}
	s.Act("qa:jump:" + p)
	if s.Explorer.Tab().Current.Path != p {
		t.Fatal("quick access route did not navigate")
	}
}

func BenchmarkFilesSidebarMotion(b *testing.B) {
	root, err := model.SampleRoot()
	if err != nil {
		b.Fatal(err)
	}
	defer os.RemoveAll(root)
	s := model.New(root)
	s.Window = "Files"
	s.Explorer.Jump(filepath.Join(root, "Documents"))
	s.Explorer.Go(filepath.Join(root, "Documents", "WinGo"))
	s.Explorer.Detail = true
	s.Dark = true
	e, err := New()
	if err != nil {
		b.Fatal(err)
	}
	defer e.Close()
	s.Motion.SidebarReady = true
	s.Motion.DetailReady = true
	f := e.Render(s, 1366, 768, 1)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		phase := float64(i%20) / 19
		s.Motion.SidebarProgress = phase
		s.Motion.DetailProgress = 1 - phase
		f = e.RenderReusable(s, 1366, 768, 1, f.Image)
	}
}
