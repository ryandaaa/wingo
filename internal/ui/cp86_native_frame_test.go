package ui

import (
	"github.com/ryandaaa/wingo/internal/model"
	"testing"
)

func TestNativeClientCornersMatchCaption(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	for _, dark := range []bool{false, true} {
		for _, scale := range []float64{1, 1.25, 1.5} {
			for _, app := range []string{"Files", "Studio", "Notes", "Photo", "Calc", "Archive", "Capture", "Tasks", "Disk", "Devices", "Events", "Registry"} {
				s := model.New(t.TempDir())
				s.Surface = model.SurfaceWindow
				s.Window = app
				s.Dark = dark
				if app == "Notes" {
					s.NoteSpace = NotesFixture(s.Now)
				}
				w, h := int(900*scale), int(580*scale)
				f := e.Render(s, w, h, scale)
				want := parseHex(CaptionPalette(s).Chrome)
				for _, xy := range [][2]int{{0, 0}, {w - 1, 0}, {0, h - 1}, {w - 1, h - 1}} {
					if got := f.Image.RGBAAt(xy[0], xy[1]); got != want {
						t.Fatalf("%s dark=%v scale=%v corner=%v got=%v want=%v", app, dark, scale, xy, got, want)
					}
				}
			}
		}
	}
}
func TestNativeNotesNoEmptyTitleRow(t *testing.T) {
	l := NoteWorkspaceLayout(1184, 720)
	if l.Workspace.Y != 10 || l.Sidebar.Y != 10 || l.Toolbar.Y != 10 {
		t.Fatal(l)
	}
}

func TestNotesFormatPopupOpaqueOverTitleAndBody(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	for _, dark := range []bool{false, true} {
		for _, scale := range []float64{1, 1.25, 1.5} {
			s := model.New(t.TempDir())
			s.Surface = model.SurfaceWindow
			s.Window = "Notes"
			s.NoteSpace = NotesFixture(s.Now)
			s.Panel = "Notes format"
			s.Dark = dark
			s.NativeMode = true
			s.NoteSpace.DraftTitle = "gggggggggggggg"
			s.NoteSpace.DraftBody = "gggggggggggggg\ntext"
			w, h := int(480*scale), int(520*scale)
			a := e.Render(s, w, h, scale)
			// Rendering different content under the menu must not change any
			// fully opaque interior menu pixels.
			s.NoteSpace.DraftTitle = "AAAAAAAAAAA"
			s.NoteSpace.DraftBody = "BBBBBBBBBBBBBBB\nmore"
			b := e.Render(s, w, h, scale)
			r := hitRect(t, b, "notes:style:Heading")
			for y := int((r.Y + 3) * scale); y < int((r.Bottom()-3)*scale); y++ {
				for x := int((r.X + 3) * scale); x < int((r.Right()-3)*scale); x++ {
					if a.Image.RGBAAt(x, y) != b.Image.RGBAAt(x, y) {
						t.Fatalf("text bleeds through dropdown: dark=%v scale=%v %d,%d", dark, scale, x, y)
					}
				}
			}
			if actual := b.HitAt((r.X+r.W/2)*scale, (r.Y+r.H/2)*scale); actual != "notes:style:Heading" {
				t.Fatal(actual)
			}
		}
	}
}
func TestCalculatorCompactHistoryIsExplicitAndExclusive(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	for _, scale := range []float64{1, 1.25, 1.5} {
		s := model.New(t.TempDir())
		s.Window = "Calc"
		s.Surface = model.SurfaceWindow
		w, h := int(690*scale), int(520*scale)
		f := e.Render(s, w, h, scale)
		var keypad bool
		for _, hit := range f.Hits {
			if hit.Action == "calc:clearhistory" {
				t.Fatal("history opened automatically")
			}
			if hit.Action == "calc:=" {
				keypad = true
				if f.HitAt((hit.Rect.X+hit.Rect.W/2)*scale, (hit.Rect.Y+hit.Rect.H/2)*scale) != hit.Action {
					t.Fatal("keypad obscured")
				}
			}
		}
		if !keypad {
			t.Fatal("keypad absent")
		}
		s.CalcKey("history")
		f = e.Render(s, w, h, scale)
		clear := false
		for _, hit := range f.Hits {
			if hit.Action == "calc:=" {
				t.Fatal("covered keypad remained interactive")
			}
			if hit.Action == "calc:clearhistory" {
				clear = true
			}
		}
		if !clear {
			t.Fatal("history did not open")
		}
	}
}
