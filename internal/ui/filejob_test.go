package ui

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ryandaaa/wingo/internal/model"
)

func TestFileJobCompactCancelAndDismiss(t *testing.T) {
	root, err := model.SampleRoot()
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(root)
	s := model.New(root)
	s.Window = "Files"
	s.Surface = model.SurfaceWindow
	s.Explorer.ReadOnly = true
	s.Explorer.LiveEdit = true
	s.Explorer.Go(filepath.Join(root, "Documents"))
	s.FileJob = model.FileJobView{Visible: true, Active: true, Tracking: true, Op: "copy", Total: 3, Confirmed: 1, Unconfirmed: 2, WorkTotal: 100, WorkDone: 43}
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	for _, d := range [][3]float64{{1366, 768, 1}, {1280, 720, 1.5}, {800, 600, 1}} {
		f := e.Render(s, int(d[0]), int(d[1]), d[2])
		cancel := false
		for _, hit := range f.Hits {
			if hit.Action == "job:cancel" {
				cancel = true
			}
			if hit.Action == "newfolder" {
				t.Fatal("editing visible during job")
			}
		}
		if !cancel {
			t.Fatalf("cancel missing at %v", d)
		}
		s.FileJob.CancelRequested = true
		f = e.Render(s, int(d[0]), int(d[1]), d[2])
		for _, hit := range f.Hits {
			if hit.Action == "job:cancel" {
				t.Fatal("duplicate cancellation")
			}
		}
		s.FileJob.CancelRequested = false
		s.FileJob.Active = false
		f = e.Render(s, int(d[0]), int(d[1]), d[2])
		dismiss := false
		for _, hit := range f.Hits {
			if hit.Action == "job:dismiss" {
				dismiss = true
			}
		}
		if !dismiss {
			t.Fatal("dismiss missing")
		}
		s.FileJob.Active = true
	}
}

func TestUnknownWeightUsesBundledFace(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	c := canvas{e: e, scale: 1}
	if bundledFontWeight(650) != 620 || c.face(14, 650) == nil || c.physicalFace(14, 650) == nil {
		t.Fatal("weight fallback")
	}
}
