//go:build windows

package model

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/windows"
)

func TestDOSAliasFileTransactions(t *testing.T) {
	root := filepath.Join(t.TempDir(), "WinGo long preview workspace")
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	long, err := filepath.EvalSymlinks(root)
	if err != nil {
		t.Fatal(err)
	}
	p, err := windows.UTF16PtrFromString(long)
	if err != nil {
		t.Fatal(err)
	}
	var buf [32768]uint16
	n, err := windows.GetShortPathName(p, &buf[0], uint32(len(buf)))
	if err != nil || n == 0 || n >= uint32(len(buf)) {
		t.Skip("8.3 aliases unavailable on this volume")
	}
	short := windows.UTF16ToString(buf[:n])
	if strings.EqualFold(short, long) {
		// CI often has a short ancestor such as RUNNER~1 even when this
		// particular workspace is on a volume without new 8.3 names.
		if strings.EqualFold(root, long) {
			t.Skip("no distinct short spelling on this volume")
		}
		short = root
	}
	if !SamePathSpelling(short, long) {
		t.Fatal("DOS alias not recognized", short, long)
	}
	for _, name := range []string{"A", "B", "Recycle Bin"} {
		if err := os.Mkdir(filepath.Join(short, name), 0700); err != nil {
			t.Fatal(err)
		}
	}
	a, b := filepath.Join(short, "A"), filepath.Join(short, "B")
	src := filepath.Join(a, "original file.txt")
	if err := os.WriteFile(src, []byte("sentinel"), 0600); err != nil {
		t.Fatal(err)
	}
	e := NewExplorer(short)
	e.Jump(a)
	e.Select(src)
	if err := e.Copy(true); err != nil {
		t.Fatal(err)
	}
	e.Jump(b)
	if err := e.Paste(); err != nil {
		t.Fatal(err)
	}
	if e.Tab().Current.Selected != filepath.Join(b, filepath.Base(src)) {
		t.Fatal("selection spelling changed", e.Tab().Current.Selected)
	}
	if err := e.UndoMove(); err != nil {
		t.Fatal(err)
	}
	e.Jump(a)
	e.Select(src)
	if err := e.Recycle(); err != nil {
		t.Fatal(err)
	}
	e.Jump(filepath.Join(short, "Recycle Bin"))
	e.SelectAllPaths()
	if err := e.Restore(); err != nil {
		t.Fatal(err)
	}
	if content, err := os.ReadFile(src); err != nil || string(content) != "sentinel" {
		t.Fatal("restore mismatch", err)
	}
	plan := LiveFilePlan{Root: short, Op: "move", Destination: b, Sources: []string{src}}
	out, err := plan.Validate()
	if err != nil || !SamePathSpelling(out.Root, long) || !SamePathSpelling(out.Sources[0], src) {
		t.Fatal("live alias validation", out, err)
	}
	if _, err := (LiveFilePlan{Root: short, Op: "delete", Sources: []string{long}}).Validate(); err == nil {
		t.Fatal("root delete accepted through alternate spelling")
	}
	if content, err := os.ReadFile(src); err != nil || string(content) != "sentinel" {
		t.Fatal("live planning must not mutate source", err)
	}
}
