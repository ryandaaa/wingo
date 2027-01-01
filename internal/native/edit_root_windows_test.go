//go:build windows

package native

import "testing"

func TestEditableRootRejectsVolumesAndRemotePaths(t *testing.T) {
	for _, path := range []string{`C:\`, `D:\`, `\\server\share\folder`, `\\?\C:\Users\Example`, `folder\sample`} {
		if ValidateEditableRoot(path) == nil {
			t.Fatalf("unsafe editable root accepted %q", path)
		}
	}
}
