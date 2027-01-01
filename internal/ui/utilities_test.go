package ui

import (
	"github.com/ryandaaa/wingo/internal/model"
	"image"
	"testing"
)

func TestUtilityScenes(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	for _, scale := range []float64{1, 1.25, 1.5} {
		for _, dark := range []bool{false, true} {
			for _, window := range []string{"Calc", "Photo", "Notes", "Archive"} {
				s := model.New(t.TempDir())
				s.Surface = model.SurfaceWindow
				s.Window = window
				s.Dark = dark
				s.Note = model.EmptyNote()
				s.Note.Text = "Example text"
				s.Photo = model.Photo{Path: "example.png", Image: image.NewRGBA(image.Rect(0, 0, 64, 64)), Album: []string{"example.png"}}
				s.Archive = model.Archive{Path: "archive.zip", Entries: []model.ArchiveEntry{{Name: "folder/file.txt", Size: 20}}}
				w, h := int(690*scale), int(440*scale)
				f := e.Render(s, w, h, scale)
				if len(f.Hits) < 3 {
					t.Fatal(window, "missing actions")
				}
				for _, v := range f.Hits {
					if v.Rect.X < 0 || v.Rect.Y < 0 || v.Rect.Right() > float64(w)/scale+1 || v.Rect.Bottom() > float64(h)/scale+1 {
						t.Fatalf("%s scale %.2f %v overflow %s %+v", window, scale, dark, v.Action, v.Rect)
					}
				}
				if f.Image.RGBAAt(w-1, h-1).A != 255 {
					t.Fatal("transparent native surface", window)
				}
			}
		}
	}
}
