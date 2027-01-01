//go:build windows && amd64

package native

import (
	"github.com/ryandaaa/wingo/internal/model"
	"os"
	"path/filepath"
	"testing"
	"unsafe"
)

func TestShellFileDialogABIAndStaleEntry(t *testing.T) {
	if unsafe.Sizeof(openAsInfo{}) != 24 || unsafe.Sizeof(shellExecuteInfo{}) != 112 {
		t.Fatal("shell ABI size")
	}
	p := filepath.Join(t.TempDir(), "sample.txt")
	if e := os.WriteFile(p, []byte("a"), 0600); e != nil {
		t.Fatal(e)
	}
	st, e := os.Stat(p)
	if e != nil {
		t.Fatal(e)
	}
	entry := model.Entry{Path: p, InfoKnown: true, Size: st.Size(), Modified: st.ModTime()}
	if e = verifiedShellFile(entry); e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(p, []byte("changed"), 0600); e != nil {
		t.Fatal(e)
	}
	if e = verifiedShellFile(entry); e == nil {
		t.Fatal("stale entry accepted")
	}
}
