package model

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLiveFilePlanConfinesMutation(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	src := filepath.Join(root, "original.txt")
	dst := filepath.Join(root, "destination")
	os.WriteFile(src, []byte("keep"), 0600)
	os.Mkdir(dst, 0700)
	other := filepath.Join(outside, "other.txt")
	os.WriteFile(other, []byte("outside"), 0600)
	plan := LiveFilePlan{Root: root, Op: "move", Destination: dst, Sources: []string{src}}
	if _, err := plan.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []LiveFilePlan{
		{Root: root, Op: "move", Destination: dst, Sources: []string{other}},
		{Root: root, Op: "delete", Sources: []string{other}},
		{Root: root, Op: "delete", Sources: []string{root}},
		{Root: root, Op: "copy", Destination: outside, Sources: []string{src}},
		{Root: root, Op: "newfolder", Destination: root, Name: "CON"},
		{Root: root, Op: "rename", Name: "../bad", Sources: []string{src}},
		{Root: root, Op: "copy", Destination: dst, Sources: []string{dst}},
	} {
		if _, err := bad.Validate(); err == nil {
			t.Fatalf("accepted %+v", bad)
		}
	}
	if _, err := (LiveFilePlan{Root: root, Op: "copy", Destination: dst, Sources: []string{other}}).Validate(); err != nil {
		t.Fatal(err)
	}
	e := NewExplorer(root)
	e.ReadOnly, e.LiveEdit = true, true
	e.Jump(root)
	e.Select(src)
	if !e.CanEdit() {
		t.Fatal("native editing controls disabled")
	}
	if e.NewFolder("unsafe") == nil || e.Rename("unsafe") == nil || e.Recycle() == nil {
		t.Fatal("sandbox method mutated live data")
	}
	if got, _ := os.ReadFile(src); string(got) != "keep" {
		t.Fatal("source changed")
	}
}
