package model

import (
	"fmt"
	"os"
	"path/filepath"
)

// NextFolderName never overwrites an existing item. The create operation
// independently checks for conflicts, including a race after this probe.
func NextFolderName(parent string) (string, error) {
	for n := 1; n <= 1000; n++ {
		name := "New folder"
		if n > 1 {
			name = fmt.Sprintf("New folder (%d)", n)
		}
		_, err := os.Lstat(filepath.Join(parent, name))
		if os.IsNotExist(err) {
			return name, nil
		}
		if err != nil {
			return "", err
		}
	}
	return "", fmt.Errorf("No available default folder name")
}

func (s *State) BeginInlineRename(path string) {
	if path == "" || !s.Explorer.CanEdit() || filepath.Dir(path) != s.Explorer.Tab().Current.Path {
		return
	}
	s.Explorer.Tab().Query = ""
	s.Explorer.Select(path)
	s.RenameTarget = path
	s.Query = filepath.Base(path)
	s.Status = ""
	s.SetFocus("rename")
	s.SelectAll()
}
func (s *State) InlineRenameValid() bool {
	return s.Focus == "rename" && s.Explorer.CanEdit() && s.RenameTarget != "" && s.RenameTarget == s.Explorer.Tab().Current.Selected && filepath.Dir(s.RenameTarget) == s.Explorer.Tab().Current.Path && len(s.Explorer.SelectedPaths()) == 1
}
