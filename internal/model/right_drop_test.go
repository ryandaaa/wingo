package model

import (
	"path/filepath"
	"testing"
	"time"
)

func TestRightFileDropOnlyExplicitChildDestination(t *testing.T) {
	root := t.TempDir()
	source := Entry{Path: filepath.Join(root, "a.txt"), Name: "a.txt", InfoKnown: true, Modified: time.Unix(50, 0), Size: 3}
	dest := Entry{Path: filepath.Join(root, "Folder"), Name: "Folder", Dir: true, InfoKnown: true}
	d := RightFileDrop{Root: root, Parent: root, Destination: dest.Path, Entries: []Entry{source}}
	rows := []Entry{source, dest}
	for _, op := range []string{"copy", "move"} {
		p, err := d.Plan(op, rows)
		if err != nil || p.Op != op || len(p.Sources) != 1 || p.Destination != dest.Path {
			t.Fatal(p, err)
		}
	}
	if _, err := d.Plan("", rows); err == nil {
		t.Fatal("drop performed without choice")
	}
	d.Entries = append(d.Entries, dest)
	if _, err := d.Plan("move", rows); err == nil {
		t.Fatal("self-destination")
	}
	d.Entries = []Entry{source}
	rows[0].Size++
	if _, err := d.Plan("copy", rows); err == nil {
		t.Fatal("stale metadata")
	}
	d.Destination = root
	if _, err := d.Plan("move", rows); err == nil {
		t.Fatal("same-folder move")
	}
}
