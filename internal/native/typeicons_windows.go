//go:build windows

package native

import (
	"image"
	"runtime"
	"unsafe"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
)

// SHGFI_USEFILEATTRIBUTES uses the extension association; never pass a real
// filesystem path or query an instance handler during scrolling.
func fileTypeIcon(probe string) image.Image {
	if !model.TypeIconProbeValid(probe) {
		return nil
	}
	u, err := windows.UTF16PtrFromString(probe)
	if err != nil {
		return nil
	}
	var info shellInfo
	res, _, _ := pSHGetFileInfo.Call(uintptr(unsafe.Pointer(u)), windows.FILE_ATTRIBUTE_NORMAL, uintptr(unsafe.Pointer(&info)), unsafe.Sizeof(info), 0x100|0x10)
	runtime.KeepAlive(u)
	if res == 0 || info.Icon == 0 {
		if info.Icon != 0 {
			pDestroyIcon.Call(info.Icon)
		}
		return nil
	}
	defer pDestroyIcon.Call(info.Icon)
	return bitmapFromIcon(info.Icon)
}

func (h *host) startTypeIconWorker() {
	h.typeIconJobs = make(chan string, 4)
	h.typeIconResults = make(chan model.TypeIconResult, 8)
	jobs, results, hwnd := h.typeIconJobs, h.typeIconResults, h.hwnd
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		hr, _, _ := pCoInitialize.Call(0, 2)
		if !failed(hr) {
			defer pCoUninitialize.Call()
		}
		for key := range jobs {
			var im image.Image
			if !failed(hr) {
				im = fileTypeIcon(key)
			}
			results <- model.TypeIconResult{Key: key, Image: im}
			pPostMessage.Call(hwnd, 0x8039, 0, 0)
		}
	}()
}
func (h *host) dispatchTypeIcons() {
	if h.typeIconJobs == nil {
		return
	}
	h.typeIconBacklog = append(h.typeIconBacklog, h.state.Explorer.TypeIcons.TakeRequests()...)
	for len(h.typeIconBacklog) > 0 {
		select {
		case h.typeIconJobs <- h.typeIconBacklog[0]:
			h.typeIconBacklog = h.typeIconBacklog[1:]
		default:
			return
		}
	}
}
func (h *host) receiveTypeIcons() {
	for {
		select {
		case v := <-h.typeIconResults:
			h.state.Explorer.TypeIcons.Apply(v)
		default:
			h.dispatchTypeIcons()
			return
		}
	}
}
