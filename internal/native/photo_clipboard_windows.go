//go:build windows

package native

import (
	"errors"
	"unsafe"

	"github.com/ryandaaa/wingo/internal/model"
)

type photoClipboardResult struct {
	data     model.PhotoClipboardData
	err      error
	sequence uintptr
}

func (h *host) requestPhotoCopy() {
	p := &h.state.Photo
	if h.photoCopyBusy {
		h.state.Status = "Finishing the current image copy"
		return
	}
	if p.Gallery || p.Loading || p.Error != "" || p.Image == nil {
		return
	}
	sequence, _, _ := pClipSequence.Call()
	if sequence == 0 {
		h.state.Status = "Clipboard sequence unavailable"
		return
	}
	im := p.Image
	if p.GIF != nil {
		var e error
		im, e = model.SnapshotPhotoFrame(im)
		if e != nil {
			h.state.Status = e.Error()
			return
		}
	}
	rotation, flip := p.Rotation, p.Flip
	h.photoCopyBusy = true
	if h.photoCopyResult == nil {
		h.photoCopyResult = make(chan photoClipboardResult, 1)
	}
	ch, hwnd := h.photoCopyResult, h.hwnd
	go func() {
		data, e := model.PreparePhotoClipboard(im, rotation, flip)
		ch <- photoClipboardResult{data: data, err: e, sequence: sequence}
		pPostMessage.Call(hwnd, 0x8074, 0, 0)
	}()
}
func allocPhotoClipboard(data []byte) (uintptr, error) {
	if len(data) == 0 {
		return 0, errors.New("No image pixels")
	}
	h, _, _ := pGlobalAlloc.Call(2, uintptr(len(data)))
	if h == 0 {
		return 0, errors.New("Clipboard allocation failed")
	}
	ptr, _, _ := pGlobalLock.Call(h)
	if ptr == 0 {
		pGlobalFree.Call(h)
		return 0, errors.New("Clipboard allocation failed")
	}
	copy(unsafe.Slice((*byte)(unsafe.Pointer(ptr)), len(data)), data)
	pGlobalUnlock.Call(h)
	return h, nil
}
func publishPhotoClipboard(hwnd uintptr, data model.PhotoClipboardData, expectedSequence uintptr) (string, error) {
	format := markerID("PNG")
	if format == 0 {
		return "", errors.New("PNG clipboard format unavailable")
	}
	// Prepare both owned buffers before touching the user's existing clipboard.
	pngHandle, e := allocPhotoClipboard(data.PNG)
	if e != nil {
		return "", e
	}
	defer func() {
		if pngHandle != 0 {
			pGlobalFree.Call(pngHandle)
		}
	}()
	dibHandle, e := allocPhotoClipboard(data.DIB)
	if e != nil {
		return "", e
	}
	defer func() {
		if dibHandle != 0 {
			pGlobalFree.Call(dibHandle)
		}
	}()
	if ok, _, _ := pOpenClip.Call(hwnd); ok == 0 {
		return "", errors.New("Clipboard is busy")
	}
	defer pCloseClip.Call()
	// The encoding worker may have taken time. Do not overwrite clipboard
	// content the user copied elsewhere after the original keypress.
	current, _, _ := pClipSequence.Call()
	if expectedSequence == 0 || current != expectedSequence {
		return "", errors.New("Clipboard changed; copy the image again")
	}
	if ok, _, _ := pEmptyClip.Call(); ok == 0 {
		return "", errors.New("Clipboard unavailable")
	}
	pngOK, _, _ := pSetClip.Call(format, pngHandle)
	if pngOK != 0 {
		pngHandle = 0
	}
	dibOK, _, _ := pSetClip.Call(8, dibHandle)
	if dibOK != 0 {
		dibHandle = 0
	}
	if pngOK != 0 && dibOK != 0 {
		return "Image copied", nil
	}
	if pngOK != 0 {
		return "PNG copied; legacy bitmap unavailable", nil
	}
	if dibOK != 0 {
		return "Bitmap copied; transparency unavailable", nil
	}
	return "", errors.New("Could not copy image")
}
func (h *host) finishPhotoCopy() {
	select {
	case r := <-h.photoCopyResult:
		h.photoCopyBusy = false
		if r.err != nil {
			h.state.Status = r.err.Error()
			return
		}
		status, e := publishPhotoClipboard(h.hwnd, r.data, r.sequence)
		if e != nil {
			h.state.Status = e.Error()
		} else {
			h.state.Status = status
		}
	default:
	}
}
