//go:build windows && amd64

package native

import (
	"errors"
	"runtime"
	"unsafe"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
)

var iidShellItemImageFactory = windows.GUID{Data1: 0xbcc18b79, Data2: 0xba16, Data3: 0x442f, Data4: [8]byte{0x80, 0xc4, 0x8a, 0x59, 0xc3, 0x0c, 0x46, 0x3b}}
var pThumbnailGetObject = gdi32.NewProc("GetObjectW")
var pThumbnailGetDIBits = gdi32.NewProc("GetDIBits")

type thumbnailBitmap struct {
	Type, Width, Height, WidthBytes int32
	Planes, BitsPixel               uint16
	Bits                            uintptr
}

func readCachedShellThumbnail(req model.ThumbRequest) model.ThumbResult {
	r := model.ThumbResult{ThumbRequest: req}
	fail := func(msg string) model.ThumbResult { r.Err = errors.New(msg); return r }
	entry := model.Entry{Path: req.Key.Path, Name: req.Key.Path, Size: req.Key.Size, Modified: req.Key.Modified, InfoKnown: true}
	if !req.ShellCache || !model.ShellCacheCandidate(req.Root, entry) {
		return fail("not eligible for cached Shell thumbnail")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hr, _, _ := pCoInitialize.Call(0, 2)
	if failed(hr) {
		return fail("Shell thumbnail service unavailable")
	}
	defer pCoUninitialize.Call()
	name, e := windows.UTF16PtrFromString(req.Key.Path)
	if e != nil {
		return fail("invalid thumbnail path")
	}
	var factory uintptr
	hr, _, _ = pShellItem.Call(uintptr(unsafe.Pointer(name)), 0, uintptr(unsafe.Pointer(&iidShellItemImageFactory)), uintptr(unsafe.Pointer(&factory)))
	runtime.KeepAlive(name)
	if failed(hr) || factory == 0 {
		if factory != 0 {
			com(factory, 2)
		}
		return fail("cached Shell image unavailable")
	}
	defer com(factory, 2)
	// SIZE is passed by value on amd64. Only cached actual thumbnails;
	// explicitly no extraction and no fallback to a per-instance icon.
	const edge = 192
	const flags = 0x8 | 0x10 // SIIGBF_THUMBNAILONLY | SIIGBF_INCACHEONLY | RESIZETOFIT(0)
	size := uintptr(uint64(edge) | uint64(edge)<<32)
	var bmp uintptr
	hr = com(factory, 3, size, flags, uintptr(unsafe.Pointer(&bmp)))
	if failed(hr) || bmp == 0 {
		if bmp != 0 {
			pDeleteObject.Call(bmp)
		}
		return fail("no cached Windows thumbnail")
	}
	defer pDeleteObject.Call(bmp)
	var bm thumbnailBitmap
	got, _, _ := pThumbnailGetObject.Call(bmp, unsafe.Sizeof(bm), uintptr(unsafe.Pointer(&bm)))
	if got != unsafe.Sizeof(bm) || bm.Width < 1 || bm.Width > edge || bm.Height == 0 || bm.Height < -edge || bm.Height > edge {
		return fail("cached thumbnail exceeds bounds")
	}
	w, hh := int(bm.Width), int(bm.Height)
	if hh < 0 {
		hh = -hh
	}
	buf := make([]byte, w*hh*4)
	bi := bitmapHeader{Size: 40, Width: int32(w), Height: -int32(hh), Planes: 1, Bits: 32}
	dc, _, _ := pCreateDC.Call(0)
	if dc == 0 {
		return fail("thumbnail GDI context unavailable")
	}
	defer pDeleteDC.Call(dc)
	n, _, _ := pThumbnailGetDIBits.Call(dc, bmp, 0, uintptr(hh), uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&bi)), 0)
	runtime.KeepAlive(buf)
	if n != uintptr(hh) {
		return fail("could not read cached thumbnail bitmap")
	}
	r.Image, r.Err = model.ShellBitmap(buf, w, hh)
	// Cached thumbnail dimensions do not describe the source document/video.
	return r
}
