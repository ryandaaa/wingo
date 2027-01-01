//go:build windows && amd64

package native

import (
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows"
)

// Exercise the native handle primitive on synthetic files only. Never touch
// the real Recycle Bin or inspect other users' content.
func TestRecycleRestoreHandleSandbox(t *testing.T) {
	if os.Getenv("WINGO_TEST_NATIVE_FILES") != "1" {
		t.Skip("requires Windows native file tests")
	}
	root := t.TempDir()
	dst := filepath.Join(root, "destination")
	if err := os.Mkdir(dst, 0700); err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(root, "recycled.txt")
	existing := filepath.Join(dst, "existing.txt")
	for path, data := range map[string]string{src: "recycled", existing: "existing"} {
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	h, _, err := recycleOpen(src, windows.DELETE|windows.FILE_READ_ATTRIBUTES, windows.FILE_SHARE_READ, false)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if h != windows.InvalidHandle {
			windows.CloseHandle(h)
		}
	}()
	parent, err := recycleOpenDir(dst)
	if err != nil {
		t.Fatal(err)
	}
	defer windows.CloseHandle(parent)
	if err := renameRecycleHandle(h, parent, "existing.txt"); err == nil {
		t.Fatal("overwrite was accepted")
	}
	if _, err := os.Stat(src); err != nil {
		t.Fatal("source changed after conflict", err)
	}
	if b, err := os.ReadFile(existing); err != nil || string(b) != "existing" {
		t.Fatalf("destination changed: %v %s", err, b)
	}
	if err := renameRecycleHandle(h, parent, "restored.txt"); err != nil {
		t.Fatal(err)
	}
	windows.CloseHandle(h)
	h = windows.InvalidHandle
	if _, err := os.Stat(src); !os.IsNotExist(err) {
		t.Fatal("original still present", err)
	}
	if b, err := os.ReadFile(filepath.Join(dst, "restored.txt")); err != nil || string(b) != "recycled" {
		t.Fatalf("restore wrong: %v %s", err, b)
	}
	metadata := filepath.Join(root, "metadata.txt")
	if err := os.WriteFile(metadata, []byte("temporary metadata"), 0600); err != nil {
		t.Fatal(err)
	}
	mh, _, err := recycleOpen(metadata, windows.DELETE|windows.GENERIC_READ, windows.FILE_SHARE_READ, false)
	if err != nil {
		t.Fatal(err)
	}
	deleteFlag := byte(1)
	err = windows.SetFileInformationByHandle(mh, windows.FileDispositionInfo, &deleteFlag, 1)
	windows.CloseHandle(mh)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(metadata); !os.IsNotExist(err) {
		t.Fatal("metadata not deleted", err)
	}
}
