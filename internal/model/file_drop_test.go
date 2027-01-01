package model

import (
	"path/filepath"
	"testing"
)

func TestFileDropFolderScope(t *testing.T) {
	root := t.TempDir()
	sub := filepath.Join(root, "sub")
	file := filepath.Join(root, "file.txt")
	link := filepath.Join(root, "link")
	entries := []Entry{{Path: sub, Dir: true}, {Path: file}, {Path: link, Dir: true, Link: true}}
	for _, v := range []struct {
		act   string
		blank bool
		want  string
	}{{"noop", true, root}, {"go:" + sub, false, sub}, {"select:" + sub, false, sub}, {"noop", false, ""}, {"select:" + file, false, ""}, {"go:" + link, false, ""}, {"go:" + filepath.Dir(root), false, ""}, {"newfolder", true, ""}} {
		got, ok := FileDropFolder(root, v.act, v.blank, entries)
		if got != v.want || ok != (v.want != "") {
			t.Fatal(v, got, ok)
		}
	}
}
