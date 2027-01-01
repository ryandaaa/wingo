package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/ryandaaa/wingo/internal/model"
)

func TestNotesCompactHeaderAndExclusiveList(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	for _, scale := range []float64{1, 1.25, 1.5} {
		for _, width := range []int{480, 640, 690, 751, 761, 820, 1150} {
			for _, dark := range []bool{false, true} {
				s := model.New(t.TempDir())
				s.Surface = model.SurfaceWindow
				s.Window = "Notes"
				s.Dark = dark
				s.NoteSpace = NotesFixture(time.Now())
				h := 520
				f := e.Render(s, int(float64(width)*scale), int(float64(h)*scale), scale)
				layout := NoteWorkspaceLayout(float64(width), float64(h))
				compact := layout.Sidebar.W == 0
				targets := map[string]Hit{}
				for _, hit := range f.Hits {
					targets[hit.Action] = hit
				}
				side, found := targets["notes:sidebar"]
				if found != compact {
					t.Fatalf("sidebar at %d/%v = %v", width, scale, found)
				}
				if compact {
					format := targets["notes:format-menu"]
					if side.Rect.Right() > format.Rect.X || side.Rect.Y != format.Rect.Y || side.Rect.H != format.Rect.H {
						t.Fatalf("sidebar not in formatting toolbar: %+v %+v", side, format)
					}
				} else if _, ok := targets["notes:theme"]; !ok {
					t.Fatal("theme missing from sidebar")
				}

				for _, action := range []string{"notes:format-menu", "notes:bold", "notes:italic", "notes:underline", "notes:bullet", "notes:numbered", "notes:checklist", "notes:pin", "notes:trash"} {
					hit, ok := targets[action]
					if !ok {
						t.Fatalf("missing %s, width %d", action, width)
					}
					if a := f.HitAt((hit.Rect.X+hit.Rect.W/2)*scale, (hit.Rect.Y+hit.Rect.H/2)*scale); a != action {
						t.Fatalf("covered %s by %s at %d / %v", action, a, width, scale)
					}
				}
				if !compact {
					continue
				}
				s.Panel = "Notes sidebar"
				s.NoteSpace.Query = "quiet"
				f = e.Render(s, int(float64(width)*scale), int(float64(h)*scale), scale)
				foundClear, foundRow := false, false
				for _, hit := range f.Hits {
					if hit.Action == "notes:bold" || hit.Action == "notes:pin" || hit.Action == "notes:format-menu" || hit.Action == "notes:trash" {
						t.Fatalf("hidden editor hit in compact list %s", hit.Action)
					}
					if hit.Action == "notes:clear-search" {
						foundClear = true
						if f.HitAt((hit.Rect.X+hit.Rect.W/2)*scale, (hit.Rect.Y+hit.Rect.H/2)*scale) != "notes:clear-search" {
							t.Fatal("clear hit covered")
						}
					}
					if strings.HasPrefix(hit.Action, "notes:select:") {
						foundRow = true
					}
				}
				if !foundClear || !foundRow {
					t.Fatalf("list incomplete at %d", width)
				}
				s.Panel = ""
				s.NoteSpace.Dirty = true
				s.NoteSpace.Error = "Disk unavailable"
				f = e.Render(s, int(float64(width)*scale), int(float64(h)*scale), scale)
				foundRetry := false
				for _, hit := range f.Hits {
					if hit.Action == "notes:save" {
						foundRetry = true
						if hit.Rect.Right() > float64(width)-10 || f.HitAt((hit.Rect.X+hit.Rect.W/2)*scale, (hit.Rect.Y+hit.Rect.H/2)*scale) != "notes:save" {
							t.Fatal("retry target clipped")
						}
					}
				}
				if !foundRetry {
					t.Fatal("unsaved draft has no retry")
				}
			}
		}
	}
}

func TestNotesActualLoadingDoesNotAdvertiseAnEmptyUsableLibrary(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	for _, scale := range []float64{1, 1.25, 1.5} {
		for _, dark := range []bool{false, true} {
			s := model.New(t.TempDir())
			s.Surface = model.SurfaceWindow
			s.Window = "Notes"
			s.Dark = dark
			s.NoteSpace = model.NewNoteWorkspace()
			s.NoteSpace.LoadProgress = model.NoteLoadProgress{Stage: "Reading local library", Read: 2 << 20, Total: 8 << 20}
			f := e.Render(s, int(480*scale), int(520*scale), scale)
			if len(f.Hits) != 0 {
				t.Fatalf("loading has unusable controls %+v", f.Hits)
			}
			s.NoteSpace.Loading = false
			s.NoteSpace.Error = "Could not read note library"
			f = e.Render(s, int(480*scale), int(520*scale), scale)
			if len(f.Hits) != 1 {
				t.Fatalf("expected only retry %+v", f.Hits)
			}
			for _, h := range f.Hits {
				if h.Action == "notes:retry-load" && (h.Rect.Right() > 480 || h.Rect.Bottom() > 520 || f.HitAt((h.Rect.X+h.Rect.W/2)*scale, (h.Rect.Y+h.Rect.H/2)*scale) != "notes:retry-load") {
					t.Fatal("retry not reachable")
				}
			}
		}
	}
}
