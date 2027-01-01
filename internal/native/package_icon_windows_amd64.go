//go:build windows && amd64

package native

import (
	"image"
	"runtime"
	"unsafe"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
)

// Called only by the bounded installed-icon worker on its initialized STA.
// Ask the Windows Shell for the app's true icon, never launch the item or
// guess package resource paths. Keep the generic icon if Windows refuses.
func packagedAppIcon(id string) image.Image {
	if !model.ValidPackageAUMID(id) {
		return nil
	}
	name, err := windows.UTF16PtrFromString("shell:AppsFolder\\" + id)
	if err != nil || pShellItem.Find() != nil {
		return nil
	}
	var factory uintptr
	hr, _, _ := pShellItem.Call(uintptr(unsafe.Pointer(name)), 0,
		uintptr(unsafe.Pointer(&iidShellItemImageFactory)), uintptr(unsafe.Pointer(&factory)))
	runtime.KeepAlive(name)
	if factory != 0 {
		defer com(factory, 2)
	}
	if failed(hr) || factory == 0 {
		return nil
	}
	const edge = 96
	const iconOnly = 0x4 // SIIGBF_ICONONLY
	size := uintptr(uint64(edge) | uint64(edge)<<32)
	var bmp uintptr
	hr = com(factory, 3, size, iconOnly, uintptr(unsafe.Pointer(&bmp)))
	if bmp != 0 {
		defer pDeleteObject.Call(bmp)
	}
	if failed(hr) || bmp == 0 {
		return nil
	}
	var bm thumbnailBitmap
	got, _, _ := pThumbnailGetObject.Call(bmp, unsafe.Sizeof(bm), uintptr(unsafe.Pointer(&bm)))
	if got != unsafe.Sizeof(bm) || bm.Width < 1 || bm.Width > edge || bm.Height == 0 || bm.Height < -edge || bm.Height > edge {
		return nil
	}
	w, h := int(bm.Width), int(bm.Height)
	if h < 0 {
		h = -h
	}
	buf := make([]byte, w*h*4)
	bi := bitmapHeader{Size: 40, Width: int32(w), Height: -int32(h), Planes: 1, Bits: 32}
	dc, _, _ := pCreateDC.Call(0)
	if dc == 0 {
		return nil
	}
	defer pDeleteDC.Call(dc)
	n, _, _ := pThumbnailGetDIBits.Call(dc, bmp, 0, uintptr(h), uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&bi)), 0)
	runtime.KeepAlive(buf)
	if n != uintptr(h) {
		return nil
	}
	img, e := model.ShellBitmap(buf, w, h)
	if e != nil {
		return nil
	}
	return img
}
