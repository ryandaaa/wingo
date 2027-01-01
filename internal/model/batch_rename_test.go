package model

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBatchRenamePlanAndScope(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"z.txt", "a.png"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(name), 0600); err != nil {
			t.Fatal(err)
		}
	}
	s := New(root)
	s.Window = "Files"
	s.NativeMode = true
	s.Explorer.ReadOnly = true
	s.Explorer.LiveEdit = true
	s.Explorer.Jump(root)
	s.Explorer.SelectPaths([]string{filepath.Join(root, "z.txt"), filepath.Join(root, "a.png")})
	if !s.BeginBatchRename() {
		t.Fatal("preview not available")
	}
	s.BatchRename.Prefix = "Trip"
	plan, err := s.BatchRename.Plan()
	if err != nil || len(plan) != 2 || plan[0].Name != "Trip_01.png" || plan[1].Name != "Trip_02.txt" {
		t.Fatal(plan, err)
	}
	if !s.BatchRenameMatchesSelection() {
		t.Fatal("unchanged selection refused")
	}
	s.Explorer.Select(filepath.Join(root, "a.png"))
	if s.BatchRenameMatchesSelection() {
		t.Fatal("stale selection accepted")
	}
	s.BatchRename.Prefix = "../escape"
	if _, err := s.BatchRename.Plan(); err == nil {
		t.Fatal("unsafe prefix accepted")
	}
	s.CloseBatchRename()
	if s.Panel != "" || s.Focus != "" {
		t.Fatal("preview didn't close")
	}
}
