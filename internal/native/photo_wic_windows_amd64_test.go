//go:build windows && amd64

package native

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/image/tiff"
)

func TestNativeWICPhotoTiffAndIcon(t *testing.T) {
	im := image.NewNRGBA(image.Rect(0, 0, 640, 480))
	for y := 0; y < 480; y++ {
		for x := 0; x < 640; x++ {
			im.SetNRGBA(x, y, color.NRGBA{R: 200, G: 30, B: 70, A: 255})
		}
	}
	var buf bytes.Buffer
	if e := tiff.Encode(&buf, im, nil); e != nil {
		t.Fatal(e)
	}
	decoded, format, e := decodeWICPhoto(buf.Bytes(), ".tiff", false)
	if e != nil || format != "tiff" || decoded.Bounds() != im.Bounds() {
		t.Fatalf("TIFF: %q %v", format, e)
	}
	if got := color.NRGBAModel.Convert(decoded.At(1, 1)).(color.NRGBA); got != (color.NRGBA{200, 30, 70, 255}) {
		t.Fatalf("incorrect pixel %+v", got)
	}
	thumb, _, e := decodeWICPhoto(buf.Bytes(), ".tif", true)
	if e != nil || thumb.Bounds() != image.Rect(0, 0, 320, 240) {
		t.Fatalf("TIFF thumbnail: %v", e)
	}
	if _, _, e := decodeWICPhoto(buf.Bytes(), ".ico", false); e == nil {
		t.Fatal("wrong container accepted")
	}
	if _, _, e := decodeWICPhoto([]byte("not image"), ".tiff", false); e == nil {
		t.Fatal("bad image accepted")
	}
	// Legacy 2x2 32-bit ICO with a doubled-height DIB and zero AND mask.
	ico := make([]byte, 22+40+16+8)
	binary.LittleEndian.PutUint16(ico[2:], 1)
	binary.LittleEndian.PutUint16(ico[4:], 1)
	ico[6], ico[7] = 2, 2
	binary.LittleEndian.PutUint16(ico[10:], 1)
	binary.LittleEndian.PutUint16(ico[12:], 32)
	binary.LittleEndian.PutUint32(ico[14:], 64)
	binary.LittleEndian.PutUint32(ico[18:], 22)
	dib := ico[22:]
	binary.LittleEndian.PutUint32(dib, 40)
	binary.LittleEndian.PutUint32(dib[4:], 2)
	binary.LittleEndian.PutUint32(dib[8:], 4)
	binary.LittleEndian.PutUint16(dib[12:], 1)
	binary.LittleEndian.PutUint16(dib[14:], 32)
	for i := 40; i < 56; i += 4 {
		dib[i], dib[i+1], dib[i+2], dib[i+3] = 70, 30, 200, 255
	}
	icon, format, e := decodeWICPhoto(ico, ".ico", false)
	if e != nil || format != "ico" || icon.Bounds() != image.Rect(0, 0, 2, 2) {
		t.Fatalf("ICO: %q %v", format, e)
	}
}
func TestWICOrientationOptions(t *testing.T) {
	want := []uintptr{0, 8, 2, 16, 11, 1, 9, 3}
	for i, v := range want {
		if got := photoWICOrientation(uint16(i + 1)); got != v {
			t.Fatalf("orientation %d=%d want %d", i+1, got, v)
		}
	}
}

func TestWICPhotoLocalAlbumAndSizeBoundary(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "scan.tiff")
	var buf bytes.Buffer
	if e := tiff.Encode(&buf, image.NewNRGBA(image.Rect(0, 0, 400, 200)), nil); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(path, buf.Bytes(), 0600); e != nil {
		t.Fatal(e)
	}
	sibling := filepath.Join(dir, "next.tif")
	if e := os.WriteFile(sibling, buf.Bytes(), 0600); e != nil {
		t.Fatal(e)
	}
	r := loadPhotoPlatform(path, nil)
	if r.Err != nil || r.Format != "tiff" || r.Image == nil || len(r.Album) != 2 || r.Album[r.Index] != path || len(r.Colors) == 0 {
		t.Fatalf("local WIC album: %+v", r)
	}
	thumb := loadPhotoThumbnailPlatform(path)
	if thumb == nil || thumb.Bounds() != image.Rect(0, 0, 320, 160) {
		t.Fatal("native thumbnail unavailable")
	}
	large := filepath.Join(dir, "large.tiff")
	if e := os.WriteFile(large, []byte{1}, 0600); e != nil {
		t.Fatal(e)
	}
	if e := os.Truncate(large, maxWICPhotoBytes+1); e != nil {
		t.Fatal(e)
	}
	if _, _, e := readWICPhoto(large); e == nil {
		t.Fatal("oversize accepted")
	}
}

// Synthetic uncompressed baseline TIFF: 2x1 RGB, orientation=6.
// Test the actual installed native codec's metadata and rotation, not just
// the numeric WIC enum mapping.
func TestWICTiffOrientationNativePixels(t *testing.T) {
	const entryCount = 11
	const bitsOffset = 8 + 2 + entryCount*12 + 4
	const pixelsOffset = bitsOffset + 6
	b := make([]byte, pixelsOffset+6)
	copy(b, "II")
	binary.LittleEndian.PutUint16(b[2:], 42)
	binary.LittleEndian.PutUint32(b[4:], 8)
	binary.LittleEndian.PutUint16(b[8:], entryCount)
	entries := [][4]uint32{
		{256, 4, 1, 2}, {257, 4, 1, 1}, {258, 3, 3, bitsOffset}, {259, 3, 1, 1},
		{262, 3, 1, 2}, {273, 4, 1, pixelsOffset}, {274, 3, 1, 6}, {277, 3, 1, 3},
		{278, 4, 1, 1}, {279, 4, 1, 6}, {284, 3, 1, 1},
	}
	for i, e := range entries {
		off := 10 + i*12
		binary.LittleEndian.PutUint16(b[off:], uint16(e[0]))
		binary.LittleEndian.PutUint16(b[off+2:], uint16(e[1]))
		binary.LittleEndian.PutUint32(b[off+4:], e[2])
		binary.LittleEndian.PutUint32(b[off+8:], e[3])
	}
	for i := 0; i < 3; i++ {
		binary.LittleEndian.PutUint16(b[bitsOffset+i*2:], 8)
	}
	copy(b[pixelsOffset:], []byte{255, 0, 0, 0, 0, 255})
	im, _, e := decodeWICPhoto(b, ".tiff", false)
	if e != nil || im == nil || im.Bounds() != image.Rect(0, 0, 1, 2) {
		t.Fatalf("oriented TIFF: %v %v", im, e)
	}
	top := color.NRGBAModel.Convert(im.At(0, 0)).(color.NRGBA)
	bottom := color.NRGBAModel.Convert(im.At(0, 1)).(color.NRGBA)
	if top != (color.NRGBA{R: 255, A: 255}) || bottom != (color.NRGBA{B: 255, A: 255}) {
		t.Fatalf("rotation pixels %v %v", top, bottom)
	}
}
