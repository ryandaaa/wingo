package model

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFolderPinsSandboxIsolation(t *testing.T) {
	s := New(t.TempDir())
	s.Window = "Files"
	actual := filepath.Join(t.TempDir(), "Work")
	s.ApplyPreferences(Preferences{FolderPins: []string{actual}})
	if len(s.VisibleFolderPins()) != 0 {
		t.Fatal("real pins leaked into sandbox")
	}
	folder := filepath.Join(s.Explorer.Root, "sample")
	if err := os.MkdirAll(folder, 0700); err != nil {
		t.Fatal(err)
	}
	s.Explorer.Jump(folder)
	if !s.ChangeFolderPin(folder, true) || !s.HasFolderPin(folder) {
		t.Fatal("session pin")
	}
	if len(s.Preferences().FolderPins) != 1 || s.Preferences().FolderPins[0] != actual {
		t.Fatal("sample persisted", s.Preferences())
	}
	if s.ChangeFolderPin(actual, true) {
		t.Fatal("outside sandbox pin")
	}
	s.ApplyPreferences(Preferences{FolderPins: []string{actual}})
	if !s.HasFolderPin(folder) {
		t.Fatal("preference refresh erased session pin")
	}
	s.Explorer.ReadOnly = true
	if s.HasFolderPin(folder) || !s.HasFolderPin(actual) {
		t.Fatal("bad mode isolation")
	}
	if !s.ChangeFolderPin(actual, false) || len(s.FolderPins) != 0 {
		t.Fatal("external pin unremoveable")
	}
}
func TestFolderPinsPersistentMergePreservesOtherWindows(t *testing.T) {
	root := t.TempDir()
	a, b, c := filepath.Join(root, "one"), filepath.Join(root, "two"), filepath.Join(root, "three")
	current := Preferences{FolderPins: []string{a, b}, Dark: true}
	desired := Preferences{FolderPins: []string{a, c}, Dark: false}
	merged := MergePreferences(current, desired, "folderpin:add:"+c)
	if len(merged.FolderPins) != 3 || !merged.Dark || merged.FolderPins[2] != c {
		t.Fatal(merged)
	}
	merged = MergePreferences(merged, desired, "folderpin:remove:"+a)
	if len(merged.FolderPins) != 2 || merged.FolderPins[0] != b {
		t.Fatal(merged)
	}
	// Invalid path/control/device entries cannot become launch targets.
	if got := CleanFolderPins([]string{a, a, "relative", "", filepath.Join(root, "bad\nname")}); len(got) != 1 {
		t.Fatal(got)
	}
}
func TestFolderPinMenuOnlyDirectoryAndNoReadOnlyMutation(t *testing.T) {
	s := New(t.TempDir())
	s.Window = "Files"
	s.Explorer.ReadOnly = true
	folder := filepath.Join(s.Explorer.Root, "Work")
	os.MkdirAll(folder, 0700)
	file := filepath.Join(s.Explorer.Root, "file.txt")
	os.WriteFile(file, nil, 0600)
	s.Explorer.Jump(s.Explorer.Root)
	if s.CanPinFolder(file) {
		t.Fatal("file pin")
	}
	s.Context("go:"+folder, 10, 10)
	found := false
	for _, m := range s.Menu.Items {
		if m.Action == "folderpin:add:"+folder {
			found = true
		}
		if m.Action == "fileop:delete" {
			t.Fatal("read-only delete")
		}
	}
	if !found {
		t.Fatal(s.Menu)
	}
	if !s.ChangeFolderPin(folder, true) {
		t.Fatal("pin")
	}
	s.Context("folderpin:open:"+folder, 10, 10)
	if len(s.Menu.Items) != 2 || s.Menu.Items[1].Action != "folderpin:remove:"+folder {
		t.Fatal(s.Menu)
	}
}
