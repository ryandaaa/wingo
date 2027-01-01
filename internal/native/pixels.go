package native

import (
	"encoding/binary"
	"image"
)

func copyPremultipliedBGRA(im *image.RGBA, dst []byte) { copyPremultipliedBGRAFrom(im, dst, 0) }
func copyPremultipliedBGRAFrom(im *image.RGBA, dst []byte, top int) {
	copyBGRARows(im, dst, top, false)
}

// bgra reuses the D2D/GDI upload buffer and keeps window pixels opaque.
// Layered docks use the same channel conversion but retain original alpha.
func bgra(im *image.RGBA, buf []byte) []byte {
	n := im.Bounds().Dx() * im.Bounds().Dy() * 4
	if cap(buf) < n {
		buf = make([]byte, n)
	} else {
		buf = buf[:n]
	}
	copyBGRARows(im, buf, 0, true)
	return buf
}

func copyBGRARows(im *image.RGBA, dst []byte, top int, opaque bool) {
	width, height := im.Bounds().Dx()*4, im.Bounds().Dy()
	for y := max(0, min(top, height)); y < height; y++ {
		srcRow := im.Pix[y*im.Stride : y*im.Stride+width]
		dstRow := dst[y*width : (y+1)*width]
		if opaque {
			swapRBOpaque(srcRow, dstRow)
		} else {
			swapRBAlpha(srcRow, dstRow)
		}
	}
}

func swapRBAlpha(src, dst []byte) {
	// Two RGBA pixels per word. Use explicit little-endian loads rather
	// than unsafe pointer casts so unaligned subimages remain supported.
	for len(src) >= 8 {
		v := binary.LittleEndian.Uint64(src[:8])
		binary.LittleEndian.PutUint64(dst[:8], v&0xff00ff00ff00ff00|(v&0x000000ff000000ff)<<16|(v&0x00ff000000ff0000)>>16)
		src, dst = src[8:], dst[8:]
	}
	if len(src) == 4 {
		v := binary.LittleEndian.Uint32(src)
		binary.LittleEndian.PutUint32(dst, v&0xff00ff00|(v&0xff)<<16|(v>>16)&0xff)
	}
}
func swapRBOpaque(src, dst []byte) {
	for len(src) >= 8 {
		v := binary.LittleEndian.Uint64(src[:8])
		binary.LittleEndian.PutUint64(dst[:8], 0xff000000ff000000|v&0x0000ff000000ff00|(v&0x000000ff000000ff)<<16|(v&0x00ff000000ff0000)>>16)
		src, dst = src[8:], dst[8:]
	}
	if len(src) == 4 {
		v := binary.LittleEndian.Uint32(src)
		binary.LittleEndian.PutUint32(dst, 0xff000000|v&0x0000ff00|(v&0xff)<<16|(v>>16)&0xff)
	}
}
