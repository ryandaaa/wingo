package model

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAddressNavigation(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "Document")
	os.Mkdir(dir, 0700)
	s := New(root)
	s.Explorer.Jump(root)
	s.FocusAddress()
	s.ReplaceText("Document")
	s.Enter()
	if s.Explorer.Tab().Current.Path != dir || s.Focus != "" {
		t.Fatal(s.Explorer.Tab().Current)
	}
	s.FocusAddress()
	s.ReplaceText("../..")
	s.Enter()
	if s.Focus != "address" || s.Status == "" || s.Explorer.Tab().Current.Path != dir {
		t.Fatal("escape accepted")
	}
}
