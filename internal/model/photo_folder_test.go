package model

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestPhotoFolderListsWithoutDecodingOrRecursing(t *testing.T) {
	root := t.TempDir()
	for _, n := range []string{"b.JPG", "a.png", "notes.txt", "bad.tiff"} {
		os.WriteFile(filepath.Join(root, n), []byte("not decoded"), 0600)
	}
	os.Mkdir(filepath.Join(root, "child"), 0700)
	os.WriteFile(filepath.Join(root, "child", "nested.png"), []byte("not scanned"), 0600)
	f, e := os.Open(root)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	r, e := ReadPhotoFolder(context.Background(), f, root, 100, 100)
	if e != nil || r.Partial || len(r.Paths) != 3 || filepath.Base(r.Paths[0]) != "a.png" {
		t.Fatal(r, e)
	}
	f2, _ := os.Open(root)
	defer f2.Close()
	clipped, e := ReadPhotoFolder(context.Background(), f2, root, 1, 100)
	if e != nil || !clipped.Partial || len(clipped.Paths) != 1 {
		t.Fatal(clipped, e)
	}
}
