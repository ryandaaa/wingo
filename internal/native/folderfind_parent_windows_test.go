//go:build windows

package native

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ryandaaa/wingo/internal/model"
)

// Exercise the native containing-folder path against a disposable result.
// This bypasses neither the checked filesystem root nor the selected row.
func TestFolderFindNativeOpenContainingFolder(t *testing.T) {
	root := t.TempDir()
	parent := filepath.Join(root, "sub")
	if err := os.Mkdir(parent, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(parent, "Palette.txt")
	if err := os.WriteFile(path, []byte("fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	s := model.New(root)
	s.Window, s.NativeMode, s.Explorer.Async = "Files", true, true
	s.Explorer.Jump(root)
	s.Explorer.Tab().Query = "palette"
	key, ok := s.BeginFolderFind()
	if !ok || !s.ApplyFolderFind(key, []model.IndexEntry{{Path: path, Name: "Palette.txt"}}, model.IndexProgress{}, false, "") {
		t.Fatal("could not prepare search result")
	}
	h := &host{state: s}
	h.folderFindOpenParent(path + ".stale")
	if !s.FolderFindActive() || s.Explorer.Tab().Current.Path != root {
		t.Fatal("stale result opened")
	}
	h.folderFindOpenParent(path)
	if s.FolderFind.Active || s.Explorer.FindLocked || s.Explorer.Tab().Current.Path != parent || s.Explorer.Tab().Current.Selected != path {
		t.Fatalf("valid result not opened: status=%q active=%v locked=%v current=%q selected=%q", s.Status, s.FolderFind.Active, s.Explorer.FindLocked, s.Explorer.Tab().Current.Path, s.Explorer.Tab().Current.Selected)
	}
}
