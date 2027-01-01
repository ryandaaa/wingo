//go:build windows

package native

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/ryandaaa/wingo/internal/model"
)

// Ordinary temporary fixture only. No reading personal folders or generating
// Shell thumbnails, and no write outside the Go test temp directory.
func TestNativeThumbnailLocalFixture(t *testing.T) {
	if os.Getenv("WINGO_TEST_NATIVE_FILES") != "1" {
		t.Skip("native file fixture test opt-in")
	}
	root := t.TempDir()
	path := filepath.Join(root, "picture.png")
	f, e := os.Create(path)
	if e != nil {
		t.Fatal(e)
	}
	if e = png.Encode(f, image.NewRGBA(image.Rect(0, 0, 640, 320))); e != nil {
		f.Close()
		t.Fatal(e)
	}
	f.Close()
	info, e := os.Stat(path)
	if e != nil {
		t.Fatal(e)
	}
	req := model.ThumbRequest{Key: model.ThumbKey{Path: path, Size: info.Size(), Modified: info.ModTime()}, Root: root, DecodePhoto: true, ShellCache: true}
	r := readLocalThumbnail(req)
	if r.Err != nil || r.Image == nil || r.Width != 640 || r.Height != 320 {
		t.Fatalf("%+v", r)
	}
	req.Key.Size++
	if r := readLocalThumbnail(req); r.Err == nil || r.Image != nil {
		t.Fatal("changed metadata accepted")
	}
	req.Root = t.TempDir()
	if r := readLocalThumbnail(req); r.Err == nil {
		t.Fatal("outside root accepted")
	}
}
func TestNativeFileTypeIconProbe(t *testing.T) {
	if os.Getenv("WINGO_TEST_NATIVE_FILES") != "1" {
		t.Skip("native file fixture test opt-in")
	}
	if fileTypeIcon("C:\\user\\secret.txt") != nil {
		t.Fatal("real path accepted")
	}
	if fileTypeIcon("file.url") != nil {
		t.Fatal("URL handler accepted")
	}
	if im := fileTypeIcon("file.txt"); im != nil && (im.Bounds().Dx() != 32 || im.Bounds().Dy() != 32) {
		t.Fatal("unexpected icon bounds")
	}
}
