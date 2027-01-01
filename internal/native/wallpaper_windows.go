//go:build windows

package native

import (
	"errors"
	"image"
	"path/filepath"
	"strings"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
)

type wallpaperRequest struct {
	path       string
	generation uint64
	chosen     bool
}
type wallpaperResult struct {
	wallpaperRequest
	image  image.Image
	accent string
	err    error
}

func (h *host) wallpaperRelevant() bool {
	return h.state.IndependentDesktop() || h.state.Window == "Studio" || (!h.state.IndependentDock() && !h.state.IndependentWindow())
}

func localWallpaperPath(path string) bool {
	v := filepath.VolumeName(path)
	if model.CleanWallpaperPath(path) == "" || len(v) != 2 || v[1] != ':' {
		return false
	}
	p, e := windows.UTF16PtrFromString(v + "\\")
	if e != nil {
		return false
	}
	kind := windows.GetDriveType(p)
	if kind != windows.DRIVE_FIXED && kind != windows.DRIVE_REMOVABLE {
		return false
	}
	resolved, e := filepath.EvalSymlinks(path)
	return e == nil && strings.EqualFold(filepath.Clean(resolved), filepath.Clean(path))
}

// Preference reload and explicit picker share one bounded worker. A generation
// guards the UI against stale decode results; it never changes Windows itself.
func (h *host) wallpaperReload() {
	if !h.wallpaperRelevant() {
		return
	}
	s := h.state
	h.wallpaperGeneration++
	h.wallpaperPending = nil
	s.WallpaperImage = nil
	s.WallpaperLoadedPath = ""
	s.WallpaperStatus = ""
	s.WallpaperPendingName = ""
	s.WallpaperLoading = false
	if s.WallpaperPath != "" {
		h.queueWallpaper(s.WallpaperPath, false)
	}
}
func (h *host) queueWallpaper(path string, chosen bool) {
	h.wallpaperGeneration++
	h.state.WallpaperLoading = true
	h.state.WallpaperPendingName = filepath.Base(path)
	h.state.WallpaperStatus = ""
	h.wallpaperPending = &wallpaperRequest{path, h.wallpaperGeneration, chosen}
	h.startWallpaper()
}
func (h *host) startWallpaper() {
	if h.wallpaperBusy || h.wallpaperPending == nil {
		return
	}
	r := *h.wallpaperPending
	h.wallpaperPending = nil
	h.wallpaperBusy = true
	if h.wallpaperResults == nil {
		h.wallpaperResults = make(chan wallpaperResult, 1)
	}
	ch, hwnd := h.wallpaperResults, h.hwnd
	go func() {
		result := wallpaperResult{wallpaperRequest: r}
		if !localWallpaperPath(r.path) {
			result.err = errors.New("Choose an image on a local drive")
		} else {
			result.image, result.err = model.LoadWallpaper(r.path)
			if result.err == nil {
				result.accent = model.WallpaperAccent(result.image)
			}
		}
		ch <- result
		pPostMessage.Call(hwnd, 0x805d, 0, 0)
	}()
}
func (h *host) finishWallpaper() {
	select {
	case r := <-h.wallpaperResults:
		h.wallpaperBusy = false
		if r.generation == h.wallpaperGeneration {
			s := h.state
			s.WallpaperLoading = false
			s.WallpaperPendingName = ""
			if r.err != nil {
				s.WallpaperStatus = r.err.Error()
				if !r.chosen {
					s.WallpaperStatus = "Image unavailable; using Bloom"
					if s.WallpaperAccent != "" {
						s.WallpaperAccent = ""
						h.savePreferences("wallpaper:accent")
					}
				}
			} else {
				s.WallpaperPath = r.path
				s.WallpaperLoadedPath = r.path
				priorAccent := s.WallpaperAccent
				s.WallpaperImage = r.image
				s.WallpaperAccent = r.accent
				if r.chosen {
					h.savePreferences("wallpaper:set")
					s.WallpaperStatus = "Wallpaper applied"
				} else if priorAccent != r.accent {
					h.savePreferences("wallpaper:accent")
				}
			}
		}
		h.startWallpaper()
	default:
	}
}
func (h *host) wallpaperAction(a string) bool {
	if a != "wallpaper:choose" && a != "wallpaper:reset" && a != "wallpaper:cancel" {
		return false
	}
	if h.state.Window != "Studio" || h.state.StudioPage != "Wallpaper" {
		return true
	}
	if a == "wallpaper:cancel" {
		h.wallpaperGeneration++
		h.wallpaperPending = nil
		h.state.WallpaperLoading = false
		h.state.WallpaperPendingName = ""
		h.state.WallpaperStatus = "Image read cancelled"
		return true
	}
	if a == "wallpaper:reset" {
		h.state.WallpaperPath = ""
		h.state.WallpaperAccent = ""
		h.wallpaperReload()
		h.savePreferences("wallpaper:set")
		return true
	}
	if h.state.WallpaperLoading {
		return true
	}
	candidate, e := chooseFile(h.hwnd, "Images\x00*.png;*.jpg;*.jpeg;*.gif;*.bmp;*.webp", "Choose WinGo wallpaper", "", "", false)
	if e != nil {
		h.state.WallpaperStatus = e.Error()
		return true
	}
	if candidate != "" {
		h.queueWallpaper(candidate, true)
	}
	return true
}
