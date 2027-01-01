package model

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCreateFolderInlineRenameNoOverwrite(t *testing.T) {
	root := t.TempDir()
	s := New(root)
	s.Window = "Files"
	s.Explorer.Jump(root)
	if err := os.Mkdir(filepath.Join(root, "New folder"), 0700); err != nil {
		t.Fatal(err)
	}
	s.Act("newfolder")
	if !s.InlineRenameValid() || s.SelectedText() != "New folder (2)" {
		t.Fatalf("inline rename not ready: %q %q", s.Focus, s.SelectedText())
	}
	created := filepath.Join(root, "New folder (2)")
	if _, err := os.Stat(created); err != nil {
		t.Fatal("must create before rename", err)
	}
	s.ReplaceText("Design")
	s.Enter()
	if _, err := os.Stat(filepath.Join(root, "Design")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "New folder")); err != nil {
		t.Fatal("original touched", err)
	}
	s.Act("newfolder")
	created = s.RenameTarget
	s.ReplaceText("Not committed")
	s.SetFocus("")
	if _, err := os.Stat(created); err != nil {
		t.Fatal("Escape should retain default", err)
	}
	s.Act("newfolder")
	original := s.RenameTarget
	s.ReplaceText("Wrong target")
	s.Explorer.Select(filepath.Join(root, "Design"))
	s.Enter()
	if _, err := os.Stat(original); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "Wrong target")); !os.IsNotExist(err) {
		t.Fatal("renamed wrong item")
	}
	s.Explorer.ReadOnly = true
	s.Act("newfolder")
	if s.Focus == "rename" {
		t.Fatal("read only started rename")
	}
}
func TestListingObservedRealStagesAndStaleGeneration(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("a"), 0600); err != nil {
		t.Fatal(err)
	}
	e := NewExplorer(root)
	e.Async = true
	if _, err := e.Read(root, ""); err != ErrLoading {
		t.Fatal(err)
	}
	requests := e.TakeRequests()
	if len(requests) != 1 {
		t.Fatal(requests)
	}
	var updates []ListingProgress
	result := ReadListingObserved(requests[0], func(r ListingResult) {
		if !e.ApplyListing(r) {
			t.Fatal("progress ignored")
		}
		updates = append(updates, *r.Progress)
	})
	if len(updates) < 3 || updates[0].Stage != "enumerate" || updates[len(updates)-1].Read != 1 || updates[len(updates)-1].Total != 1 {
		t.Fatal(updates)
	}
	if !e.ApplyListing(result) || len(result.Entries) != 1 {
		t.Fatal(result)
	}
	if e.ListingProgress(root).Stage != "" {
		t.Fatal("progress retained after completion")
	}
	e.InvalidateListings()
	if e.ApplyListing(ListingResult{ListingRequest: requests[0], Progress: &updates[0]}) {
		t.Fatal("stale progress accepted")
	}
}
