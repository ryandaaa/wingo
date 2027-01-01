package ui

import (
	"github.com/ryandaaa/wingo/internal/model"
	"os"
	"path/filepath"
	"testing"
)

func TestFullFolderEmptyActionCenteredAndReadOnly(t *testing.T) {
	s := model.New(t.TempDir())
	s.Window = "Files"
	p := filepath.Join(s.Explorer.Root, "Empty folder")
	if err := os.MkdirAll(p, 0700); err != nil {
		t.Fatal(err)
	}
	s.Explorer.Jump(p)
	s.Explorer.Tab().View = model.Details
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	f := e.Render(s, 1366, 768, 1)
	count := 0
	var body model.Rect
	for _, h := range f.Hits {
		if h.Action == "noop" && h.Label == "Files content" {
			body = h.Rect
		}
	}
	for _, h := range f.Hits {
		if h.Action == "newfolder" && h.Rect.Y > 240 {
			count++
			center := h.Rect.X + h.Rect.W/2
			if center < body.X+body.W*.4 || center > body.X+body.W*.6 {
				t.Fatal("empty action off-center", h.Rect, body)
			}
		}
	}
	if count != 1 {
		t.Fatal("empty CTA missing", count)
	}
	s.Explorer.ReadOnly = true
	f = e.Render(s, 1366, 768, 1)
	for _, h := range f.Hits {
		if h.Action == "newfolder" {
			t.Fatal("read-only newfolder")
		}
	}
}
func TestSearchFocusRingFollowsCapsuleNotInnerRectangle(t *testing.T) {
	s := model.New(t.TempDir())
	s.Panel = "Search"
	s.Query = "readme"
	s.SetFocus("search")
	s.Dark = true
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	f := e.Render(s, 1366, 768, 1)
	var r model.Rect
	for _, h := range f.Hits {
		if h.Action == "focus:search" {
			r = h.Rect
		}
	}
	if r.W < 100 {
		t.Fatal("search hit missing")
	}
	inside := f.Image.RGBAAt(int(r.X+80), int(r.Y+8))
	if inside.R > 100 || inside.G > 190 {
		t.Fatal("inner rectangular outline remained", inside)
	}
	edge := f.Image.RGBAAt(int(r.X+r.W/2), int(r.Y+1))
	if edge.G <= inside.G+15 {
		t.Fatal("outer focus cue missing", edge, inside)
	}
}
func TestPinnedFolderSidebarHitAndSandboxIsolation(t *testing.T) {
	s := model.New(t.TempDir())
	s.Window = "Files"
	p := filepath.Join(s.Explorer.Root, "Project")
	os.MkdirAll(p, 0700)
	s.Explorer.Jump(p)
	real := filepath.Join(t.TempDir(), "PrivateRealFolder")
	s.FolderPins = []string{real}
	if !s.ChangeFolderPin(p, true) {
		t.Fatal("pin")
	}
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	f := e.Render(s, 1366, 768, 1)
	found := false
	for _, h := range f.Hits {
		if h.Action == "folderpin:open:"+p {
			found = true
		}
		if h.Action == "folderpin:open:"+real {
			t.Fatal("private pin in sandbox")
		}
	}
	if !found {
		t.Fatal("pinned folder missing")
	}
}
