//go:build windows

package native

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
)

func TestCommandPromptFolderPlanNoInterpolation(t *testing.T) {
	// & and parentheses are legal folder name characters, not command strings.
	dir := filepath.Join(t.TempDir(), "a & (b)")
	if e := os.Mkdir(dir, 0700); e != nil {
		t.Fatal(e)
	}
	cmd, e := commandPromptForFolder(model.Entry{Path: dir, Dir: true, InfoKnown: true})
	if e != nil {
		t.Fatal(e)
	}
	system, e := windows.GetSystemDirectory()
	if e != nil {
		t.Fatal(e)
	}
	if cmd.Path != filepath.Join(system, "cmd.exe") || cmd.Dir != dir || len(cmd.Args) != 2 || cmd.Args[1] != "/D" || cmd.SysProcAttr.CreationFlags != windows.CREATE_NEW_CONSOLE {
		t.Fatalf("unexpected plan %v %q", cmd.Args, cmd.Dir)
	}
	if _, e := commandPromptForFolder(model.Entry{Path: dir, Dir: false, InfoKnown: true}); e == nil {
		t.Fatal("file accepted")
	}
	if _, e := commandPromptForFolder(model.Entry{Path: filepath.Join(dir, "missing"), Dir: true, InfoKnown: true}); e == nil {
		t.Fatal("missing folder accepted")
	}
}
