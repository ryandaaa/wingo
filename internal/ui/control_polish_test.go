package ui

import (
	"github.com/ryandaaa/wingo/internal/model"
	"math"
	"os"
	"path/filepath"
	"testing"
)

func TestPowerGlyphCenteredInIconOnlyButton(t *testing.T) {
	s := model.New(t.TempDir())
	s.Panel = "Start"
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	for _, dark := range []bool{false, true} {
		s.Dark = dark
		for _, v := range []struct {
			w, h  int
			scale float64
		}{{1366, 768, 1}, {900, 600, 1.5}} {
			f := e.Render(s, v.w, v.h, v.scale)
			var r model.Rect
			for _, h := range f.Hits {
				if h.Action == "panel:Power" {
					r = h.Rect
				}
			}
			// Inspect only the center of the filled button; exclude rounded
			// edges so the surface cannot be mistaken for the dark glyph.
			var sx, sy float64
			n := 0
			for y := int((r.Y + 8) * v.scale); y < int((r.Bottom()-8)*v.scale); y++ {
				for x := int((r.X + 13) * v.scale); x < int((r.Right()-13)*v.scale); x++ {
					col := f.Image.RGBAAt(x, y)
					if col.R < 80 && col.G < 120 && col.B < 100 {
						sx += (float64(x) + .5) / v.scale
						sy += (float64(y) + .5) / v.scale
						n++
					}
				}
			}
			if n < 15 || math.Abs(sx/float64(max(1, n))-(r.X+r.W/2)) > 2 || math.Abs(sy/float64(max(1, n))-(r.Y+r.H/2)) > 2 {
				t.Fatal("off-center or low-contrast power", dark, v, n, sx/float64(max(1, n)), sy/float64(max(1, n)), r)
			}
		}
	}
}
func TestAccentChangesActiveAndSliderTones(t *testing.T) {
	s := model.New(t.TempDir())
	for _, dark := range []bool{false, true} {
		s.Dark = dark
		s.Accent = "#185243"
		old := Theme(s)
		for _, a := range []string{"#4233a0", "#853468", "#a23f1a", "#24272d"} {
			s.Accent = a
			p := Theme(s)
			if p.Primary != a || p.Active == old.Active || p.Pop == old.Pop {
				t.Fatal(a, p)
			}
			if dark && (p.Chrome != old.Chrome || p.Paper != old.Paper) {
				t.Fatal("dark base changed", a)
			}
			if !dark && (p.Chrome == old.Chrome || p.Paper == old.Paper) {
				t.Fatal("light theme remains green", a)
			}
		}
	}
}

func TestInspectorDoesNotClipDockAndSeparateHoverTarget(t *testing.T) {
	s := model.New(t.TempDir())
	s.Window = "Files"
	s.Dark = true
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	before := e.Render(s, 1366, 768, 1)
	x, y := 660, 730
	s.Explorer.Detail = true
	after := e.Render(s, 1366, 768, 1)
	if before.Image.RGBAAt(x, y) != after.Image.RGBAAt(x, y) {
		t.Fatal("inspector changed dock outside Explorer")
	}
	var toggle, close bool
	for _, h := range after.Hits {
		if h.Action == "detail" {
			toggle = true
		}
		if h.Action == "detail:close" {
			close = true
		}
	}
	if !toggle || !close {
		t.Fatal("inspector controls not separately addressable", toggle, close)
	}
}

func TestDarkBaseIsNeutralNotMoss(t *testing.T) {
	s := model.New(t.TempDir())
	s.Dark = true
	p := Theme(s)
	for _, v := range []string{p.Chrome, p.Paper, p.Primary, p.Active, p.Soft, p.Pop, p.Ink, p.Sub, p.Idle} {
		col := parseHex(v)
		a, b := max(col.R, col.G, col.B), min(col.R, col.G, col.B)
		if a-b > 9 {
			t.Fatal("moss or saturated dark interface", v)
		}
	}
	s.Accent = "#4233a0"
	changed := Theme(s)
	if changed.Chrome != p.Chrome || changed.Paper != p.Paper || changed.Primary == p.Primary {
		t.Fatal("accent choice did not preserve grayscale surfaces", changed)
	}
}

func TestPreviewPhotoCalculatorTitlesAndMaximizedRestoreHit(t *testing.T) {
	s := model.New(t.TempDir())
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	for _, name := range []string{"Calc", "Photo", "Studio", "Files"} {
		s.Window = name
		s.PreviewMax = false
		if !s.MovePreviewWindow(name, 80, 65, 1366, 768) {
			t.Fatal("no move", name)
		}
		r := s.PreviewWindowRect(1366, 768)
		f := e.Render(s, 1366, 768, 1)
		found := false
		for _, h := range f.Hits {
			if h.Action == "preview:move" && h.Rect.X == r.X && h.Rect.Y == r.Y {
				found = true
			}
		}
		if !found {
			t.Fatal("title drag target", name, r)
		}
		s.PreviewMax = true
		f = e.Render(s, 1366, 768, 1)
		if hitCount(f, "preview:move") != 1 || s.CanDrag("preview:move") {
			t.Fatal("maximized restore hit", name)
		}
	}
}

func TestActionGroupCenteredAndNavigationKeepsLeftInset(t *testing.T) {
	r := model.Rect{X: 100, Y: 20, W: 152, H: 40}
	content := 74.
	x := buttonGroupX(r, content, false)
	if x-r.X != r.Right()-x-content {
		t.Fatal("asymmetric action padding", x, r)
	}
	if buttonGroupX(r, content, true) != 112 {
		t.Fatal("left navigation inset")
	}
}

func TestFileToolbarTargetsFollowVisibleSelection(t *testing.T) {
	root, err := model.SampleRoot()
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(root)
	s := model.New(root)
	s.Window = "Files"
	s.Surface = model.SurfaceWindow
	dir := filepath.Join(root, "Documents")
	s.Explorer.Jump(dir)
	s.Explorer.Tab().View = model.Details
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	s.Explorer.Select(filepath.Join(dir, "README.md"))
	f := e.Render(s, 1366, 768, 1)
	for _, action := range []string{"fileop:cut", "fileop:copy", "fileop:rename", "fileop:delete"} {
		if hitCount(f, action) != 1 {
			t.Fatal("initial selected action", action)
		}
	}
	s.Act("focus:file")
	s.ReplaceText("Sprint")
	s.SetFocus("")
	f = e.Render(s, 1366, 768, 1)
	for _, action := range []string{"fileop:cut", "fileop:copy", "fileop:rename", "fileop:delete"} {
		if hitCount(f, action) != 0 {
			t.Fatal("hidden selection action", action)
		}
	}
	if hitCount(f, "newfolder") != 1 || hitCount(f, "fileop:paste") != 1 {
		t.Fatal("valid independent toolbar actions missing")
	}
	s.Explorer.Select(filepath.Join(dir, "Sprint notes.txt"))
	f = e.Render(s, 1366, 768, 1)
	if hitCount(f, "fileop:delete") != 1 || hitCount(f, "fileop:rename") != 1 {
		t.Fatal("new visible selection actions not restored")
	}
}
