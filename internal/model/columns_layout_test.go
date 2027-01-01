package model

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDismissFilesAddressEditWithoutNavigation(t *testing.T) {
	root := t.TempDir()
	s := New(root)
	s.Window = "Files"
	s.Explorer.Jump(root)
	s.FocusAddress()
	s.ReplaceText(filepath.Join(root, "Uncommitted"))
	if !s.DismissFilesAddressEdit() || s.Explorer.Tab().Current.Path != root || s.Focus != "" || s.Query != "" || s.Edit != (Edit{}) {
		t.Fatal("dismiss navigated or retained draft")
	}
	s.FocusAddress()
	s.ReplaceText("another draft")
	s.Act("noop")
	if s.Explorer.Tab().Current.Path != root || s.Focus != "" || s.Query != "" {
		t.Fatal("blank content click did not return to breadcrumb")
	}
	valid := filepath.Join(root, "Valid")
	if err := os.Mkdir(valid, 0700); err != nil {
		t.Fatal(err)
	}
	s.FocusAddress()
	s.ReplaceText(valid)
	s.Act("submit")
	if s.Explorer.Tab().Current.Path != valid || s.Focus != "" {
		t.Fatal("explicit address submission did not navigate")
	}
}
