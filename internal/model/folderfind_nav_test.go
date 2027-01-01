package model

import (
	"fmt"
	"path/filepath"
	"testing"
)

func TestFolderFindRequeryKeepsScopeAndDropsStaleRows(t *testing.T) {
	s := New(t.TempDir())
	s.NativeMode = true
	s.Explorer.Async = true
	s.Window = "Files"
	s.Explorer.Jump(s.Explorer.Root)
	s.Explorer.Tab().Query = "old"
	key, ok := s.BeginFolderFind()
	if !ok {
		t.Fatal("start")
	}
	p := filepath.Join(key.Folder, "old.txt")
	if !s.ApplyFolderFind(key, []IndexEntry{{Name: "old.txt", Path: p}}, IndexProgress{}, false, "") || !s.SelectFolderFind(p) {
		t.Fatal("select")
	}
	s.Explorer.Tab().Query = "new"
	k2, ok := s.FolderFindKey()
	if !ok || !key.SameScope(k2) || !s.RequeryFolderFind(k2) {
		t.Fatal("requery")
	}
	if !s.FolderFindActive() || !s.FolderFind.Loading || s.FolderFindContains(p) || s.FolderFind.Selected != "" || !s.Explorer.FindLocked {
		t.Fatal("unsafe state", s.FolderFind)
	}
	if s.ApplyFolderFind(key, []IndexEntry{{Path: p}}, IndexProgress{}, false, "") {
		t.Fatal("stale result accepted")
	}
	p2 := filepath.Join(k2.Folder, "new.txt")
	if !s.ApplyFolderFind(k2, []IndexEntry{{Name: "new.txt", Path: p2}}, IndexProgress{}, false, "") {
		t.Fatal("new rows")
	}
	s.StepFolderFind(1, 5)
	selected, ok := s.SelectedFolderFind()
	if !ok || selected != p2 {
		t.Fatal("new selection")
	}
	if len(s.Explorer.SelectedPaths()) != 0 || s.Explorer.CanEdit() {
		t.Fatal("readonly guard")
	}
	s.Explorer.InvalidateListings()
	k3, ok := s.FolderFindKey()
	if !ok || k2.SameScope(k3) || s.RequeryFolderFind(k3) || s.FolderFindContains(p2) {
		t.Fatal("generation failed")
	}
}
func TestFolderFindKeyboardScroll(t *testing.T) {
	s := New(t.TempDir())
	s.NativeMode = true
	s.Explorer.Async = true
	s.Window = "Files"
	s.Explorer.Jump(s.Explorer.Root)
	s.Explorer.Tab().Query = "file"
	k, _ := s.BeginFolderFind()
	rows := make([]IndexEntry, 12)
	for i := range rows {
		n := fmt.Sprintf("file-%02d.txt", i)
		rows[i] = IndexEntry{Name: n, Path: filepath.Join(k.Folder, n)}
	}
	if !s.ApplyFolderFind(k, rows, IndexProgress{}, false, "") {
		t.Fatal("apply")
	}
	for range 6 {
		s.StepFolderFind(1, 3)
	}
	if s.FolderFind.Selected != rows[5].Path || s.Explorer.Tab().Current.Scroll != 3 {
		t.Fatal(s.FolderFind.Selected, s.Explorer.Tab().Current.Scroll)
	}
	s.StepFolderFind(-1, 3)
	if s.FolderFind.Selected != rows[4].Path {
		t.Fatal("up")
	}
	if s.SelectFolderFind(filepath.Join(t.TempDir(), "unseen")) {
		t.Fatal("outside select")
	}
	s.EndFolderFind()
	if _, ok := s.SelectedFolderFind(); ok {
		t.Fatal("selection after close")
	}
}
