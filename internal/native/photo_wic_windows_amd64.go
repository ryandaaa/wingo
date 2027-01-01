//go:build windows && amd64

package native

import (
	"errors"
	"image"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"unsafe"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
)

var clsidPhotoWIC = windows.GUID{Data1: 0xcacaf262, Data2: 0x9370, Data3: 0x4615, Data4: [8]byte{0xa1, 0x3b, 0x9f, 0x55, 0x39, 0xda, 0x4c, 0x0a}}
var iidPhotoWIC = windows.GUID{Data1: 0xec5ec8a9, Data2: 0xc395, Data3: 0x4314, Data4: [8]byte{0x9c, 0x77, 0x54, 0xd7, 0xa9, 0x35, 0xff, 0x70}}
var photoWICRGBA = windows.GUID{Data1: 0xf5c7ad2d, Data2: 0x6a8d, Data3: 0x43dd, Data4: [8]byte{0xa7, 0xa8, 0xa2, 0x99, 0x35, 0x26, 0x1a, 0xe9}}
var photoWICTiff = windows.GUID{Data1: 0x163bcc30, Data2: 0xe2e9, Data3: 0x4f0b, Data4: [8]byte{0x96, 0x1d, 0xa3, 0xe9, 0xfd, 0xb7, 0x88, 0xa3}}
var photoWICIco = windows.GUID{Data1: 0xa3a860c4, Data2: 0x338f, Data3: 0x4c17, Data4: [8]byte{0x91, 0x9a, 0xfb, 0xa4, 0xb5, 0x62, 0x8f, 0x21}}
var photoWICHeif = windows.GUID{Data1: 0xe1e62521, Data2: 0x6787, Data3: 0x405b, Data4: [8]byte{0xa3, 0x39, 0x50, 0x07, 0x15, 0xb5, 0x76, 0x3f}}

const maxWICPhotoBytes = 64 << 20

func photoWICFormat(ext string, g windows.GUID) string {
	switch strings.ToLower(ext) {
	case ".tif", ".tiff":
		if g == photoWICTiff {
			return "tiff"
		}
	case ".ico":
		if g == photoWICIco {
			return "ico"
		}
	case ".heic", ".heif":
		if g == photoWICHeif {
			return "heif"
		}
	case ".avif":
		if g == photoWICHeif {
			return "heif/avif"
		}
	}
	return ""
}
func photoWICSize(source uintptr) (uint32, uint32, bool) {
	var w, h uint32
	if source == 0 || failed(com(source, 3, uintptr(unsafe.Pointer(&w)), uintptr(unsafe.Pointer(&h)))) {
		return 0, 0, false
	}
	return w, h, w > 0 && h > 0 && w <= 16000 && h <= 16000 && uint64(w)*uint64(h) <= 32_000_000
}

// WIC applies flips before rotation.
func photoWICOrientation(o uint16) uintptr {
	switch o {
	case 2:
		return 8
	case 3:
		return 2
	case 4:
		return 16
	case 5:
		return 3 | 8
	case 6:
		return 1
	case 7:
		return 1 | 8
	case 8:
		return 3
	}
	return 0
}
func photoWICTiffOrientation(frame uintptr) uintptr {
	var reader uintptr
	if failed(com(frame, 8, uintptr(unsafe.Pointer(&reader)))) || reader == 0 {
		return 0
	}
	defer com(reader, 2)
	key, _ := windows.UTF16PtrFromString("/ifd/{ushort=274}")
	var value propVariant
	if failed(com(reader, 5, uintptr(unsafe.Pointer(key)), uintptr(unsafe.Pointer(&value)))) {
		return 0
	}
	defer pPropVariantClear.Call(uintptr(unsafe.Pointer(&value)))
	if value.VT != 18 {
		return 0
	} // VT_UI2
	return photoWICOrientation(uint16(value.Ptr))
}

// Decode one still frame from a bounded immutable byte stream. Only the
// installed Windows imaging component is used; no codec installation,
// network, arbitrary COM class selection or unbounded pixel allocation.
func decodeWICPhoto(data []byte, ext string, thumb bool) (image.Image, string, error) {
	bad := func(msg string) (image.Image, string, error) { return nil, "", errors.New(msg) }
	if len(data) == 0 || len(data) > maxWICPhotoBytes || pRecentMemoryStream.Find() != nil {
		return bad("Windows image stream unavailable")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hr, _, _ := pCoInitialize.Call(0, 0) // worker MTA
	if failed(hr) {
		return bad("Windows imaging component unavailable")
	}
	defer pCoUninitialize.Call()
	stream, _, _ := pRecentMemoryStream.Call(uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)))
	runtime.KeepAlive(data)
	if stream == 0 {
		return bad("Windows image stream unavailable")
	}
	defer com(stream, 2)
	var factory uintptr
	hr, _, _ = pCoCreate.Call(uintptr(unsafe.Pointer(&clsidPhotoWIC)), 0, 1, uintptr(unsafe.Pointer(&iidPhotoWIC)), uintptr(unsafe.Pointer(&factory)))
	if failed(hr) || factory == 0 {
		return bad("Windows imaging component unavailable")
	}
	defer com(factory, 2)
	var decoder uintptr
	if failed(com(factory, 4, stream, 0, 0, uintptr(unsafe.Pointer(&decoder)))) || decoder == 0 {
		return bad("Windows codec unavailable or image unreadable")
	}
	defer com(decoder, 2)
	var container windows.GUID
	if failed(com(decoder, 5, uintptr(unsafe.Pointer(&container)))) {
		return bad("Unable to verify image format")
	}
	format := photoWICFormat(ext, container)
	if format == "" {
		return bad("Image format did not match a supported Windows codec")
	}
	var frame uintptr
	if failed(com(decoder, 13, 0, uintptr(unsafe.Pointer(&frame)))) || frame == 0 {
		return bad("Windows codec could not read the first image")
	}
	defer com(frame, 2)
	if _, _, ok := photoWICSize(frame); !ok {
		return bad("Image exceeds preview's 32 megapixel limit")
	}
	source := frame
	if format == "tiff" {
		if orientation := photoWICTiffOrientation(frame); orientation != 0 {
			var rotator uintptr
			if failed(com(factory, 13, uintptr(unsafe.Pointer(&rotator)))) || rotator == 0 {
				return bad("Could not create TIFF orientation transform")
			}
			defer com(rotator, 2)
			if failed(com(rotator, 8, source, orientation)) {
				return bad("Could not orient TIFF")
			}
			source = rotator
		}
	}
	w, h, ok := photoWICSize(source)
	if !ok {
		return bad("Image dimensions unavailable")
	}
	if thumb && max(w, h) > 320 {
		ratio := 320. / float64(max(w, h))
		nw, nh := max(uint32(1), uint32(float64(w)*ratio)), max(uint32(1), uint32(float64(h)*ratio))
		var scaler uintptr
		if failed(com(factory, 11, uintptr(unsafe.Pointer(&scaler)))) || scaler == 0 {
			return bad("Windows thumbnail scaler unavailable")
		}
		defer com(scaler, 2)
		if failed(com(scaler, 8, source, uintptr(nw), uintptr(nh), 3)) {
			return bad("Windows thumbnail scaling failed")
		}
		source = scaler
		w, h = nw, nh
	}
	var converter uintptr
	if failed(com(factory, 10, uintptr(unsafe.Pointer(&converter)))) || converter == 0 {
		return bad("Windows pixel converter unavailable")
	}
	defer com(converter, 2)
	if failed(com(converter, 8, source, uintptr(unsafe.Pointer(&photoWICRGBA)), 0, 0, 0, 0)) {
		return bad("Windows pixel conversion failed")
	}
	cw, ch, ok := photoWICSize(converter)
	if !ok || cw != w || ch != h {
		return bad("Decoded image dimensions changed")
	}
	im := image.NewNRGBA(image.Rect(0, 0, int(w), int(h)))
	if failed(com(converter, 7, 0, uintptr(im.Stride), uintptr(len(im.Pix)), uintptr(unsafe.Pointer(&im.Pix[0])))) {
		return bad("Windows image pixel read failed")
	}
	return im, format, nil
}

// Validate local regular input and pin the exact source bytes. No automatic
// fallback to remote or linked files for a native codec or its thumbnails.
func readWICPhoto(path string) ([]byte, os.FileInfo, error) {
	root, _, e := openLocalIndexRoot(filepath.Dir(path))
	if e != nil {
		return nil, nil, errors.New("Windows codec requires an ordinary local image")
	}
	defer root.Close()
	name := filepath.Base(path)
	before, e := root.Lstat(name)
	if e != nil || !before.Mode().IsRegular() || !model.IndexItemAllowed(before) || before.Size() <= 0 || before.Size() > maxWICPhotoBytes {
		return nil, nil, errors.New("Windows codec requires a regular image up to 64 MiB")
	}
	f, e := root.Open(name)
	if e != nil {
		return nil, nil, e
	}
	defer f.Close()
	opened, e := f.Stat()
	if e != nil || !os.SameFile(before, opened) || !opened.Mode().IsRegular() || !model.IndexItemAllowed(opened) || opened.Size() != before.Size() {
		return nil, nil, errors.New("Image changed while opening")
	}
	raw, e := io.ReadAll(io.LimitReader(f, maxWICPhotoBytes+1))
	if e != nil {
		return nil, nil, e
	}
	if len(raw) > maxWICPhotoBytes {
		return nil, nil, errors.New("Image grew during read")
	}
	after, e := root.Lstat(name)
	if e != nil || !os.SameFile(before, after) || before.Size() != after.Size() || !before.ModTime().Equal(after.ModTime()) || int64(len(raw)) != before.Size() {
		return nil, nil, errors.New("Image changed while reading")
	}
	return raw, after, nil
}

func loadPhotoPlatform(path string, emit func(model.PhotoProgress), albums ...[]string) model.PhotoResult {
	var known []string
	if len(albums) > 0 {
		known = albums[0]
	}
	if !model.IsWindowsCodecPhoto(path) {
		return model.LoadPhotoKnownAlbum(path, emit, known)
	}
	r := model.PhotoResult{Path: path}
	if emit != nil {
		emit(model.PhotoProgress{Stage: "Reading Windows image codec"})
	}
	data, info, e := readWICPhoto(path)
	if e != nil {
		r.Err = e
		return r
	}
	if emit != nil {
		emit(model.PhotoProgress{Stage: "Decoding image", Bytes: info.Size()})
	}
	r.Image, r.Format, r.Err = decodeWICPhoto(data, filepath.Ext(path), false)
	if r.Err != nil {
		return r
	}
	r.Bytes, r.Modified = info.Size(), info.ModTime()
	r = model.PhotoResultMetadata(r, emit)
	if len(known) > 0 {
		r.Album = append([]string(nil), known...)
		return model.FinalizePhotoAlbum(r)
	}
	// Reopen the same explicitly selected local directory with the normal
	// confined-root guard; do not follow later junctions for album discovery.
	if root, _, e := openLocalIndexRoot(filepath.Dir(path)); e == nil {
		defer root.Close()
		if dir, e := root.Open("."); e == nil {
			defer dir.Close()
			entries, _ := dir.ReadDir(10000)
			for _, v := range entries {
				if !v.IsDir() && v.Type()&os.ModeSymlink == 0 && model.IsPhoto(v.Name()) {
					r.Album = append(r.Album, filepath.Join(filepath.Dir(path), v.Name()))
				}
			}
		}
	}
	return model.FinalizePhotoAlbum(r)
}
func loadPhotoThumbnailPlatform(path string) image.Image {
	if !model.IsWindowsCodecPhoto(path) {
		return model.LoadPhotoThumbnail(path)
	}
	data, _, e := readWICPhoto(path)
	if e != nil {
		return nil
	}
	im, _, e := decodeWICPhoto(data, filepath.Ext(path), true)
	if e != nil {
		return nil
	}
	return im
}
