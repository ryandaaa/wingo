package model

import (
	"os"
	"path/filepath"
	"testing"
)

func TestShellFileMenuSingleRealOrdinaryItem(t *testing.T) {
	root := t.TempDir()
	one := filepath.Join(root, "notes.txt")
	two := filepath.Join(root, "app.exe")
	for _, p := range []string{one, two} {
		if e := os.WriteFile(p, []byte("sample"), 0600); e != nil {
			t.Fatal(e)
		}
	}
	s := New(root)
	s.Window = "Files"
	s.NativeMode = true
	s.Explorer.ReadOnly = true
	s.Explorer.Jump(root)
	has := func(action string) bool {
		for _, i := range s.Menu.Items {
			if i.Action == action {
				return true
			}
		}
		return false
	}
	s.Context("select:"+one, 100, 100)
	if !has("shell-file:open-with") || !has("shell-file:properties") || !has("file:checksum") {
		t.Fatal("missing real file actions", s.Menu.Items)
	}
	s.FileChecksumActive = true
	s.Context("select:"+one, 100, 100)
	if has("file:checksum") || !has("file:checksum-cancel") {
		t.Fatal("missing cancellation action")
	}
	s.FileChecksumActive = false
	s.Context("select:"+two, 100, 100)
	if has("shell-file:open-with") || !has("shell-file:properties") {
		t.Fatal("executable should not show Open with")
	}
	s.Explorer.SelectPaths([]string{one, two})
	s.Context("select:"+one, 100, 100)
	if has("shell-file:open-with") || has("shell-file:properties") || has("file:checksum") {
		t.Fatal("multi-selection exposed single item handoff")
	}
	s.Explorer.ReadOnly = false
	s.Explorer.Select(one)
	s.Context("select:"+one, 100, 100)
	if has("shell-file:open-with") || has("shell-file:properties") || has("file:checksum") {
		t.Fatal("sandbox exposes real handoff")
	}
}
