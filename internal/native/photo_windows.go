//go:build windows

package native

import (
	"context"
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
	"image"
	"path/filepath"
	"strings"
	"unsafe"
)

type photoLoad struct {
	generation uint64
	photo      model.PhotoResult
	progress   *model.PhotoProgress
}

func (h *host) requestPhoto(path string) {
	h.stopGIF()
	h.state.Photo.GIF = nil
	h.state.Photo.GIFStatus = ""
	h.photoGeneration++
	h.state.Photo.Loading = true
	h.state.Photo.Progress = model.PhotoProgress{Stage: "Waiting for image reader"}
	h.state.Photo.Error = ""
	h.state.Photo.Path = path
	h.photoPending = path
	h.startPhotoWorker()
}
func (h *host) startPhotoWorker() {
	if h.photoBusy || h.photoPending == "" {
		return
	}
	h.photoBusy = true
	path, gen := h.photoPending, h.photoGeneration
	h.photoPending = ""
	if h.photoResult == nil {
		h.photoResult = make(chan photoLoad, 1)
	}
	ch, hwnd := h.photoResult, h.hwnd
	known := append([]string(nil), h.state.Photo.Picked...)
	if h.state.Photo.FavoritesOnly {
		known = append([]string(nil), h.state.Photo.Favorites...)
	}
	go func() {
		ch <- photoLoad{generation: gen, photo: loadPhotoPlatform(path, func(p model.PhotoProgress) {
			ch <- photoLoad{generation: gen, progress: &p}
			pPostMessage.Call(hwnd, 0x8023, 0, 0)
		}, known)}
		pPostMessage.Call(hwnd, 0x8023, 0, 0)
	}()
}
func (h *host) finishPhoto() {
	select {
	case r := <-h.photoResult:
		if r.progress != nil {
			if r.generation == h.photoGeneration {
				h.state.Photo.Progress = *r.progress
			}
			return
		}
		h.photoBusy = false
		if r.generation == h.photoGeneration {
			h.state.Photo.Apply(r.photo)
			if r.photo.GIFStatus != "" {
				h.state.Status = "GIF first frame only: " + r.photo.GIFStatus
			}
			h.startGIF(false)
			h.requestPhotoThumbs()
		}
		h.startPhotoWorker()
	default:
	}
}
func (h *host) photoPicker() {
	paths, e := chooseFiles(h.hwnd, "Images\x00*.png;*.jpg;*.jpeg;*.gif;*.bmp;*.webp;*.tif;*.tiff;*.ico;*.heic;*.heif;*.avif\x00All files\x00*.*", "Open photos", "", true)
	if e != nil {
		h.state.Status = e.Error()
		return
	}
	paths = model.CleanPhotoPaths(paths, 256)
	if len(paths) > 0 {
		h.cancelPhotoFolder()
		h.state.Photo.FolderPartial = false
		h.state.Photo.Slideshow = false
		pKillTimer.Call(h.hwnd, 13)
		h.state.Photo.Picked = nil
		if len(paths) > 1 {
			h.state.Photo.Picked = paths
		}
		h.state.Photo.FavoritesOnly = false
		h.state.Photo.Gallery = false
		h.state.Photo.Thumbs = nil
		h.state.Photo.ThumbSeen = nil
		h.requestPhoto(paths[0])
	}
}

type photoThumbnail struct {
	path string
	im   image.Image
}

func (h *host) requestPhotoThumbs() {
	p := &h.state.Photo
	if h.photoThumbBusy {
		return
	}
	if p.Thumbs == nil {
		p.Thumbs = map[string]image.Image{}
		p.ThumbSeen = map[string]bool{}
	}
	wanted := p.ThumbnailPaths()
	keep := map[string]bool{}
	for _, v := range wanted {
		keep[v] = true
	}
	if len(p.ThumbSeen) > 100 {
		for v := range p.ThumbSeen {
			if !keep[v] {
				delete(p.ThumbSeen, v)
				delete(p.Thumbs, v)
			}
		}
	}
	for _, path := range wanted {
		if p.ThumbSeen[path] {
			continue
		}
		p.ThumbSeen[path] = true
		h.photoThumbBusy = true
		if h.photoThumbResult == nil {
			h.photoThumbResult = make(chan photoThumbnail, 1)
		}
		ch, hwnd := h.photoThumbResult, h.hwnd
		go func() {
			ch <- photoThumbnail{path, loadPhotoThumbnailPlatform(path)}
			pPostMessage.Call(hwnd, 0x8045, 0, 0)
		}()
		return
	}
}
func (h *host) finishPhotoThumb() {
	select {
	case r := <-h.photoThumbResult:
		h.photoThumbBusy = false
		p := &h.state.Photo
		if p.Thumbs != nil {
			for _, v := range p.ThumbnailPaths() {
				if v == r.path {
					p.Thumbs[v] = r.im
					p.ThumbSeen[v] = true
					break
				}
			}
		}
		h.requestPhotoThumbs()
	default:
	}
}

var pSetPhotoWindowLong = user32.NewProc("SetWindowLongPtrW")

func (h *host) togglePhotoFullscreen() {
	p := &h.state.Photo
	if !h.state.IndependentWindow() {
		h.state.PreviewMax = !h.state.PreviewMax
		p.Fullscreen = h.state.PreviewMax
		return
	}
	if p.Fullscreen {
		pSetPhotoWindowLong.Call(h.hwnd, ^uintptr(15), h.photoFullStyle)
		r := h.photoFullRect
		pSetWindowPos.Call(h.hwnd, 0, uintptr(r.L), uintptr(r.T), uintptr(r.R-r.L), uintptr(r.B-r.T), 0x0034)
		p.Fullscreen = false
		return
	}
	info, e := monitorArea(h.hwnd)
	if e != nil {
		return
	}
	var prior rect
	if ok, _, _ := pWindowRect.Call(h.hwnd, uintptr(unsafe.Pointer(&prior))); ok == 0 {
		return
	}
	style, _, _ := pGetWindowLong.Call(h.hwnd, ^uintptr(15))
	h.photoFullStyle = style
	h.photoFullRect = prior
	pSetPhotoWindowLong.Call(h.hwnd, ^uintptr(15), style&^uintptr(0x00CF0000))
	r := info.Monitor
	pSetWindowPos.Call(h.hwnd, 0, uintptr(r.L), uintptr(r.T), uintptr(r.R-r.L), uintptr(r.B-r.T), 0x0034)
	p.Fullscreen = true
}
func (h *host) photoExtraAction(a string) bool {
	p := &h.state.Photo
	switch a {
	case "photo:copy":
		h.requestPhotoCopy()
	case "photo:gallery":
		h.stopGIF()
		p.Gallery = true
		p.Slideshow = false
		pKillTimer.Call(h.hwnd, 13)
		p.BrowseOffset = 0
		h.requestPhotoThumbs()
	case "photo:all":
		p.FavoritesOnly = false
		p.BrowseOffset = 0
		h.requestPhotoThumbs()
	case "photo:favorites":
		p.FavoritesOnly = true
		p.BrowseOffset = 0
		h.requestPhotoThumbs()
	case "photo:favorite":
		p.ToggleFavorite()
		h.savePreferences("photo:favorite:" + p.Path)
	case "photo:layout":
		p.Uniform = !p.Uniform
		p.BrowseOffset = 0
		h.requestPhotoThumbs()
	case "photo:details":
		p.Details = !p.Details
	case "photo:theme":
		h.state.Dark = !h.state.Dark
		h.savePreferences("theme")
	case "photo:fullscreen":
		h.togglePhotoFullscreen()
	case "photo:gif":
		if p.GIFPlaying {
			h.stopGIF()
		} else {
			h.startGIF(true)
		}
	case "photo:slideshow":
		p.Slideshow = !p.Slideshow
		if p.Slideshow {
			pSetTimer.Call(h.hwnd, 13, 3000, 0)
		} else {
			pKillTimer.Call(h.hwnd, 13)
		}
	default:
		if col, ok := strings.CutPrefix(a, "photo:color:"); ok {
			for _, v := range p.Colors {
				if col == v {
					if e := writeClipboard(h.hwnd, col); e != nil {
						h.state.Status = e.Error()
					} else {
						h.state.Status = "Copied " + col
					}
					break
				}
			}
			return true
		}
		if path, ok := strings.CutPrefix(a, "photo:view:"); ok {
			for _, v := range p.GalleryPaths() {
				if path == v {
					p.Gallery = false
					h.requestPhoto(v)
					break
				}
			}
			return true
		}
		if path, ok := strings.CutPrefix(a, "photo:frame:"); ok {
			for _, v := range p.Album {
				if path == v {
					h.requestPhoto(v)
					break
				}
			}
			return true
		}
		return false
	}
	return true
}
func (h *host) photoRect() (model.Rect, bool) {
	for _, v := range h.frame.Hits {
		if v.Action == "photo:canvas" {
			return v.Rect, true
		}
	}
	return model.Rect{}, false
}
func (h *host) photoZoom(factor, x, y float64) {
	r, ok := h.photoRect()
	if !ok {
		return
	}
	h.state.Photo.ZoomAt(r.W, r.H, h.frame.Scale, x/h.frame.Scale-r.X-r.W/2, y/h.frame.Scale-r.Y-r.H/2, factor)
}
func (h *host) photoCenterZoom(factor float64) {
	r, ok := h.photoRect()
	if ok {
		h.state.Photo.ZoomAt(r.W, r.H, h.frame.Scale, 0, 0, factor)
	}
}
func (h *host) photoStep(delta int) {
	if !h.state.Photo.Loading {
		if p := h.state.Photo.Neighbor(delta); p != "" {
			h.requestPhoto(p)
		}
	}
}

type photoPan struct {
	active bool
	x, y   float64
}

func (h *host) beginPhotoPan(x, y float64) bool {
	if h.state.Window != "Photo" || h.frame.HitAt(x, y) != "photo:canvas" || h.state.Photo.Image == nil {
		return false
	}
	h.photoPan = photoPan{true, x, y}
	pCapture.Call(h.hwnd)
	return true
}
func (h *host) updatePhotoPan(x, y float64) bool {
	if !h.photoPan.active {
		return false
	}
	if r, ok := h.photoRect(); ok {
		scale := h.frame.Scale
		h.state.Photo.Pan((x-h.photoPan.x)/scale, (y-h.photoPan.y)/scale, r.W, r.H, scale)
		h.photoPan.x, h.photoPan.y = x, y
		h.redraw(h.hwnd)
	}
	return true
}
func (h *host) endPhotoPan() bool {
	if !h.photoPan.active {
		return false
	}
	h.photoPan = photoPan{}
	pReleaseCapture.Call()
	return true
}

type photoFolderLoad struct {
	result model.PhotoFolderResult
	err    error
}

func (h *host) cancelPhotoFolder() {
	if h.photoFolderCancel != nil {
		h.photoFolderCancel()
		h.photoFolderCancel = nil
	}
	h.photoFolderResult = nil
	h.state.Photo.FolderScanning = false
}
func (h *host) photoFolderPicker() {
	initial := ""
	if h.state.Photo.Path != "" {
		initial = filepath.Dir(h.state.Photo.Path)
	}
	folder, e := chooseFolder(h.hwnd, initial, "Open photo folder")
	if e != nil {
		h.state.Status = e.Error()
		return
	}
	if folder == "" {
		return
	}
	h.cancelPhotoFolder()
	h.stopGIF()
	pKillTimer.Call(h.hwnd, 13)
	h.photoGeneration++
	h.photoPending = ""
	p := &h.state.Photo
	p.Gallery = true
	p.FavoritesOnly = false
	p.Slideshow = false
	p.Loading = false
	p.FolderScanning = true
	p.FolderPartial = false
	p.Picked = nil
	p.LibraryAlbum = nil
	p.Album = nil
	p.Image = nil
	p.Path = ""
	p.Thumbs = nil
	p.ThumbSeen = nil
	p.BrowseOffset = 0
	ctx, cancel := context.WithCancel(context.Background())
	h.photoFolderCancel = cancel
	ch := make(chan photoFolderLoad, 1)
	h.photoFolderResult = ch
	hwnd := h.hwnd
	go func() {
		var result photoFolderLoad
		root, _, err := openLocalIndexRoot(folder)
		if err != nil {
			result.err = err
		} else {
			defer root.Close()
			dir, err := root.Open(".")
			if err != nil {
				result.err = err
			} else {
				defer dir.Close()
				result.result, result.err = model.ReadPhotoFolder(ctx, dir, folder, 2048, 16384)
			}
		}
		ch <- result
		pPostMessage.Call(hwnd, 0x8075, 0, 0)
	}()
}
func (h *host) finishPhotoFolder() {
	if h.photoFolderResult == nil {
		return
	}
	select {
	case r := <-h.photoFolderResult:
		h.cancelPhotoFolder()
		if r.err != nil {
			h.state.Status = r.err.Error()
			return
		}
		p := &h.state.Photo
		p.FolderPartial = r.result.Partial
		p.Picked = append([]string(nil), r.result.Paths...)
		p.LibraryAlbum = append([]string(nil), r.result.Paths...)
		p.Album = append([]string(nil), r.result.Paths...)
		p.Index = 0
		p.BrowseOffset = 0
		if len(r.result.Paths) == 0 {
			h.state.Status = "No supported images in this folder"
		} else if r.result.Partial {
			h.state.Status = fmt.Sprintf("Showing %d photos; folder scan limit reached", len(r.result.Paths))
		}
		h.requestPhotoThumbs()
	default:
	}
}
