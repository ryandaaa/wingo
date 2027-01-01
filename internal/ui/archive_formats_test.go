package ui

import (
	"github.com/ryandaaa/wingo/internal/model"
	"testing"
)

func TestArchivePackedColumnOnlyWhenMeasured(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	s := model.New(t.TempDir())
	s.Surface = model.SurfaceWindow
	s.Window = "Archive"
	for _, format := range []string{"zip", "tar", "tar.gz", "7z"} {
		s.Archive = ArchiveFixture()
		s.Archive.Format = format
		for _, scale := range []float64{1, 1.25, 1.5} {
			f := e.Render(s, 1366, 768, scale)
			got := false
			for _, h := range f.Hits {
				if h.Action == "archive:sort:packed" {
					got = true
				}
			}
			if got != (format == "zip") {
				t.Fatalf("%s scale=%v packed sort=%v", format, scale, got)
			}
		}
	}
}
