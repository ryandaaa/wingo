//go:build windows

package native

import (
	"bytes"
	"errors"
	"github.com/ryandaaa/wingo/internal/model"
	"image"
	"image/png"
	"unicode/utf16"
	"unsafe"
)

var (
	pOpenClip     = user32.NewProc("OpenClipboard")
	pCloseClip    = user32.NewProc("CloseClipboard")
	pGetClip      = user32.NewProc("GetClipboardData")
	pEmptyClip    = user32.NewProc("EmptyClipboard")
	pSetClip      = user32.NewProc("SetClipboardData")
	pGlobalAlloc  = kernel32.NewProc("GlobalAlloc")
	pGlobalLock   = kernel32.NewProc("GlobalLock")
	pGlobalUnlock = kernel32.NewProc("GlobalUnlock")
	pGlobalSize   = kernel32.NewProc("GlobalSize")
	pGlobalFree   = kernel32.NewProc("GlobalFree")
)

func readClipboard(hwnd uintptr) (string, error) {
	if r, _, _ := pOpenClip.Call(hwnd); r == 0 {
		return "", errors.New("clipboard is busy")
	}
	defer pCloseClip.Call()
	h, _, _ := pGetClip.Call(13)
	if h == 0 {
		return "", errors.New("clipboard contains no text")
	}
	size, _, _ := pGlobalSize.Call(h)
	if size < 2 || size > 2<<20 {
		return "", errors.New("clipboard text too large")
	}
	ptr, _, _ := pGlobalLock.Call(h)
	if ptr == 0 {
		return "", errors.New("clipboard could not be read")
	}
	defer pGlobalUnlock.Call(h)
	data := unsafe.Slice((*uint16)(unsafe.Pointer(ptr)), int(size)/2)
	n := 0
	for n < len(data) && data[n] != 0 {
		n++
	}
	return string(utf16.Decode(data[:n])), nil
}
func writeClipboard(hwnd uintptr, text string) error {
	return writeClipboardWithSequence(hwnd, text, 0)
}

func writeClipboardWithSequence(hwnd uintptr, text string, expected uintptr) error {
	units := append(utf16.Encode([]rune(text)), 0)
	h, _, _ := pGlobalAlloc.Call(2, uintptr(len(units)*2))
	if h == 0 {
		return errors.New("clipboard allocation failed")
	}
	owned := true
	defer func() {
		if owned {
			pGlobalFree.Call(h)
		}
	}()
	p, _, _ := pGlobalLock.Call(h)
	if p == 0 {
		return errors.New("clipboard allocation failed")
	}
	copy(unsafe.Slice((*uint16)(unsafe.Pointer(p)), len(units)), units)
	pGlobalUnlock.Call(h)
	if r, _, _ := pOpenClip.Call(hwnd); r == 0 {
		return errors.New("clipboard is busy")
	}
	defer pCloseClip.Call()
	if expected != 0 {
		if now, _, _ := pClipSequence.Call(); now != expected {
			return errors.New("Clipboard changed; checksum not copied")
		}
	}
	if r, _, _ := pEmptyClip.Call(); r == 0 {
		return errors.New("clipboard unavailable")
	}
	if r, _, _ := pSetClip.Call(13, h); r == 0 {
		return errors.New("clipboard copy failed")
	}
	owned = false
	return nil
}

// Only explicit note paste; never monitor or change clipboard history settings.
func readNoteClipboardImage(hwnd uintptr) (image.Image, error) {
	if ok, _, _ := pOpenClip.Call(hwnd); ok == 0 {
		return nil, errors.New("Clipboard is busy")
	}
	defer pCloseClip.Call()
	for _, format := range []uintptr{markerID("PNG"), 17, 8} {
		if format == 0 {
			continue
		}
		if ok, _, _ := pClipAvailable.Call(format); ok == 0 {
			continue
		}
		handle, _, _ := pGetClip.Call(format)
		if handle == 0 {
			continue
		}
		size, _, _ := pGlobalSize.Call(handle)
		if size == 0 || size > model.ClipImageBudget+256 {
			continue
		}
		ptr, _, _ := pGlobalLock.Call(handle)
		if ptr == 0 {
			continue
		}
		raw := unsafe.Slice((*byte)(unsafe.Pointer(ptr)), int(size))
		var im image.Image
		var err error
		if format != 17 && format != 8 {
			cfg, e := png.DecodeConfig(bytes.NewReader(raw))
			if e == nil && cfg.Width > 0 && cfg.Height > 0 && int64(cfg.Width)*int64(cfg.Height) <= model.ClipMaxImagePixels {
				im, err = png.Decode(bytes.NewReader(raw))
			}
		} else {
			im, err = model.DecodeClipboardDIB(raw)
		}
		pGlobalUnlock.Call(handle)
		if err == nil && im != nil {
			return im, nil
		}
	}
	return nil, errors.New("Clipboard contains no supported text or image")
}
