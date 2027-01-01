//go:build windows && amd64

package native

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/ryandaaa/wingo/internal/model"
)

func TestLocalFileSHA256Fixture(t *testing.T) {
	dir := t.TempDir()
	name := filepath.Join(dir, "sample.bin")
	if err := os.WriteFile(name, []byte("abc"), 0600); err != nil {
		t.Fatal(err)
	}
	fi, err := os.Stat(name)
	if err != nil {
		t.Fatal(err)
	}
	entry := model.Entry{Path: name, Name: fi.Name(), InfoKnown: true, Size: fi.Size(), Modified: fi.ModTime()}
	hash, err := localFileSHA256(context.Background(), entry)
	if err != nil || hash != "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad" {
		t.Fatal(hash, err)
	}
	entry.Size++
	if _, err := localFileSHA256(context.Background(), entry); err == nil {
		t.Fatal("changed size accepted")
	}
	entry.Size--
	entry.Link = true
	if _, err := localFileSHA256(context.Background(), entry); err == nil {
		t.Fatal("link accepted")
	}
	entry.Link = false
	entry.Path = `\\example.invalid\share\sample.bin`
	if _, err := localFileSHA256(context.Background(), entry); err == nil {
		t.Fatal("network path accepted")
	}
}
