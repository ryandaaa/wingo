//go:build windows && amd64

package native

import (
	"github.com/ryandaaa/wingo/internal/model"
	"os"
	"path/filepath"
	"testing"
)

// Opt-in test only; runs operations on fresh temporary folders, never on
// real user content. No permission prompts, conflicts or delete operations.
func TestNativeFileOperationSandbox(t *testing.T) {
	if os.Getenv("WINGO_TEST_NATIVE_FILES") != "1" {
		t.Skip("requires interactive Windows test environment")
	}
	root := t.TempDir()
	src := filepath.Join(root, "hello.txt")
	if err := os.WriteFile(src, []byte("native smoke"), 0600); err != nil {
		t.Fatal(err)
	}
	dst := filepath.Join(root, "copy")
	for _, p := range []model.LiveFilePlan{
		{Root: root, Op: "newfolder", Destination: root, Name: "copy"},
		{Root: root, Op: "copy", Destination: dst, Sources: []string{src}},
		{Root: root, Op: "rename", Name: "renamed.txt", Sources: []string{filepath.Join(dst, "hello.txt")}},
	} {
		if err := runLiveFileOperation(0, p); err != nil {
			t.Fatal(err)
		}
	}
	if got, err := os.ReadFile(filepath.Join(dst, "renamed.txt")); err != nil || string(got) != "native smoke" {
		t.Fatal(got, err)
	}
	if got, err := os.ReadFile(src); err != nil || string(got) != "native smoke" {
		t.Fatal("source changed", err)
	}
}
func TestNativeDeviceReadOnly(t *testing.T) {
	if os.Getenv("WINGO_TEST_NATIVE_DEVICES") != "1" {
		t.Skip("requires interactive Windows test environment")
	}
	// Do not log any session titles, VPN profile names or hardware names.
	_ = powerSnapshot()
	_ = readOrChangeRadios(0, false)
	_ = readOrChangeMedia("", model.MediaSession{})
	_ = vpnSnapshot()
	_ = accessibilitySnapshot()
}
