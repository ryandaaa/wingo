package model

import (
	"path/filepath"
	"testing"
)

func TestFolderFindContextReadOnlyAndExactPath(t *testing.T) {
	s := New(t.TempDir())
	s.NativeMode = true
	s.Explorer.Async = true
	s.Window = "Files"
	s.Explorer.Jump(s.Explorer.Root)
	s.Explorer.Tab().Query = "file"
	k, _ := s.BeginFolderFind()
	p := filepath.Join(k.Folder, "sub", "file.txt")
	s.ApplyFolderFind(k, []IndexEntry{{Path: p, Name: "file.txt"}}, IndexProgress{}, false, "")
	s.Context("folderfind:select:"+p, 20, 20)
	if len(s.Menu.Items) != 3 || s.Menu.Items[0].Action != "folderfind:open:"+p || s.Menu.Items[1].Action != "folderfind:parent:"+p {
		t.Fatal(s.Menu)
	}
	if s.FolderFind.Selected != p || len(s.Explorer.SelectedPaths()) != 0 {
		t.Fatal("selection guard")
	}
	s.Context("noop", 20, 20)
	if len(s.Menu.Items) != 0 {
		t.Fatal("background exposes mutation actions")
	}
	s.Explorer.Tab().Query = "different"
	s.Context("folderfind:select:"+p, 20, 20)
	if len(s.Menu.Items) != 0 {
		t.Fatal("stale menu")
	}
}
