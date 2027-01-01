package model

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCommandFolderMenuScope(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "dir")
	file := filepath.Join(root, "file.txt")
	if e := os.Mkdir(dir, 0700); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(file, []byte("file"), 0600); e != nil {
		t.Fatal(e)
	}
	s := New(root)
	s.Window = "Files"
	s.NativeMode = true
	s.Explorer.ReadOnly = true
	s.Explorer.Jump(root)
	has := func(a string) bool {
		for _, i := range s.Menu.Items {
			if i.Action == a {
				return true
			}
		}
		return false
	}
	s.Context("select:"+dir, 100, 100)
	if !has("folder-command:selected") {
		t.Fatal("selected folder needs handoff")
	}
	s.Context("select:"+file, 100, 100)
	if has("folder-command:selected") {
		t.Fatal("file exposes handoff")
	}
	s.Explorer.SelectPaths([]string{dir, file})
	s.Context("select:"+dir, 100, 100)
	if has("folder-command:selected") {
		t.Fatal("multi-selection exposed handoff")
	}
	s.Context("noop", 100, 100)
	if !has("folder-command:current") {
		t.Fatal("current folder needs handoff")
	}
	s.Explorer.ShowNamespace(PortableNamespace)
	s.Context("noop", 100, 100)
	if has("folder-command:current") {
		t.Fatal("virtual namespace exposed handoff")
	}
	s.Explorer.Jump(root)
	s.Explorer.ReadOnly = false
	s.Context("noop", 100, 100)
	if has("folder-command:current") {
		t.Fatal("sandbox exposed handoff")
	}
}
