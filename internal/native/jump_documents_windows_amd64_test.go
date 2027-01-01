//go:build windows && amd64

package native

import (
	"os"
	"path/filepath"
	"testing"
)

func TestJumpDocumentRejectsUnsafeTargets(t *testing.T) {
	root := t.TempDir()
	// Existing local-document validator must not follow a link or a remote path.
	for _, base := range []string{"document.pdf", "program.exe", "shortcut.lnk", "unknown.bin"} {
		path := filepath.Join(root, base)
		if err := os.WriteFile(path, []byte("disposable fixture"), 0600); err != nil {
			t.Fatal(err)
		}
		if got := validJumpDocument(path); got != (base == "document.pdf") {
			t.Errorf("%s accepted=%v", base, got)
		}
	}
	for _, path := range []string{`\\server\share\secret.pdf`, `C:\a.txt:payload.pdf`, `C:doc.pdf`, `C:\doc.pdf:stream`, filepath.Join(root, "missing.pdf")} {
		if validJumpDocument(path) {
			t.Errorf("invalid path accepted: %s", path)
		}
	}
}
