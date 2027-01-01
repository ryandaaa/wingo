package model

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLivingFolderTargetsCurrentAndSelectedAndRealChildren(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "Project")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	child := filepath.Join(dir, "notes.txt")
	if err := os.WriteFile(child, []byte("notes"), 0600); err != nil {
		t.Fatal(err)
	}
	s := New(root)
	s.Window = "Files"
	s.Explorer.Jump(dir)
	s.Explorer.Detail = true
	v, ok := s.InspectorTarget()
	if !ok || !v.Folder || v.Selected || v.Path != dir {
		t.Fatal(v, ok)
	}
	if got, ok := s.InspectorChild(child); !ok || got.Name != "notes.txt" {
		t.Fatal(got, ok)
	}
	if _, ok := s.InspectorChild(filepath.Join(root, "fake.txt")); ok {
		t.Fatal("outside or fake child")
	}
	s.Explorer.Select(child)
	v, ok = s.InspectorTarget()
	if !ok || v.Folder || !v.Selected || v.Path != child {
		t.Fatal(v, ok)
	}
	if _, ok := s.InspectorChild(child); ok {
		t.Fatal("selected file has no children")
	}
}
func TestReviewRecentDetailsOnlyActualScopedObservation(t *testing.T) {
	s := New(t.TempDir())
	s.Window = "Files"
	p := filepath.Join(s.Explorer.Root, "note.txt")
	s.RecordRecent(p, time.Now(), 4, true)
	if !s.ReviewRecentDetails(p) || !s.Explorer.Detail || s.Explorer.Tab().Current.Selected != p {
		t.Fatal("recent selected")
	}
	if s.ReviewRecentDetails(filepath.Join(s.Explorer.Root, "not-recent.txt")) {
		t.Fatal("fake recent")
	}
}
func TestDialogPathParsingSingleMultipleAndRejectTraversal(t *testing.T) {
	root := t.TempDir()
	single, err := DialogFilePaths([]string{filepath.Join(root, "A.txt")})
	if err != nil || len(single) != 1 {
		t.Fatal(single, err)
	}
	multi, err := DialogFilePaths([]string{root, "A.txt", "B.png", "A.txt"})
	if err != nil || len(multi) != 2 || multi[1] != filepath.Join(root, "B.png") {
		t.Fatal(multi, err)
	}
	if _, err = DialogFilePaths([]string{root, "../other.txt"}); err == nil {
		t.Fatal("traversal accepted")
	}
}
