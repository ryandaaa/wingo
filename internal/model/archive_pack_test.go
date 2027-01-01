package model

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestPackArchive(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "source")
	os.Mkdir(source, 0700)
	os.Mkdir(filepath.Join(source, "empty"), 0700)
	os.WriteFile(filepath.Join(source, "data.txt"), []byte("original"), 0600)
	dest := filepath.Join(dir, "packed.zip")
	if e := PackArchive(context.Background(), []string{source}, dest); e != nil {
		t.Fatal(e)
	}
	a := LoadArchive(dest)
	if a.Error != "" || a.Total != 8 {
		t.Fatal(a)
	}
	d, e := ExtractArchive(context.Background(), dest)
	if e != nil {
		t.Fatal(e)
	}
	b, _ := os.ReadFile(filepath.Join(d, "source", "data.txt"))
	if string(b) != "original" {
		t.Fatal(b)
	}
	if e = PackArchive(context.Background(), []string{source}, dest); e == nil {
		t.Fatal("overwrote existing")
	}
	if e = PackArchive(context.Background(), []string{source}, filepath.Join(source, "nested.zip")); e == nil {
		t.Fatal("archive self-inclusion")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	p := filepath.Join(dir, "cancel.zip")
	if e = PackArchive(ctx, []string{source}, p); e == nil {
		t.Fatal("cancel ignored")
	}
	if _, e = os.Stat(p); !os.IsNotExist(e) {
		t.Fatal("partial archive retained")
	}
}
