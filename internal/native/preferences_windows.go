//go:build windows

package native

import (
	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
	"os"
	"reflect"
	"time"
)

type preferenceStamp struct {
	at   time.Time
	size int64
}

func preferenceFileStamp(path string) (preferenceStamp, bool) {
	if i, e := os.Stat(path); e == nil {
		return preferenceStamp{i.ModTime(), i.Size()}, true
	}
	return preferenceStamp{}, false
}
func (h *host) watchPreferences() {
	if h.configPath == "" || h.sidebarDrag.Active || h.drag.Action != "" {
		return
	}
	stamp, ok := preferenceFileStamp(h.configPath)
	if !ok || stamp == h.prefStamp {
		return
	}
	p, e := model.LoadPreferences(h.configPath)
	if e != nil {
		return
	}
	before := h.state.Preferences()
	h.preferencesLoaded = true
	h.state.ApplyPreferences(p)
	if before.WallpaperPath != h.state.WallpaperPath {
		h.wallpaperReload()
	}
	h.prefStamp = stamp
	if !reflect.DeepEqual(before, h.state.Preferences()) {
		if !h.state.IndependentWindow() && !h.state.IndependentDesktop() {
			h.refreshWindows()
		}
		if h.note.hwnd != 0 {
			pInvalidate.Call(h.note.hwnd, 0, 1)
		}
		h.applyCaption()
		h.redraw(h.hwnd)
	}
}
func (h *host) savePreferences(action string) {
	h.prefsEdited = true
	if h.configPath == "" {
		return
	}
	name, _ := windows.UTF16PtrFromString("Local\\WinGoBloomPreferences")
	mutex, e := windows.CreateMutex(nil, false, name)
	if mutex == 0 {
		h.state.Status = "Could not open preferences lock"
		return
	}
	if e != nil && e != windows.ERROR_ALREADY_EXISTS {
		windows.CloseHandle(mutex)
		h.state.Status = e.Error()
		return
	}
	defer windows.CloseHandle(mutex)
	status, e := windows.WaitForSingleObject(mutex, 1000)
	if e != nil || (status != 0 && status != 0x80) {
		h.state.Status = "Preferences busy; try again"
		return
	}
	defer windows.ReleaseMutex(mutex)
	desired := h.state.Preferences()
	if current, e := model.LoadPreferences(h.configPath); e == nil {
		desired = model.MergePreferences(current, desired, action)
	}
	if err := model.SavePreferences(h.configPath, desired); err != nil {
		h.state.Status = "Could not save preferences: " + err.Error()
		return
	}
	priorWallpaper := h.state.WallpaperPath
	h.state.ApplyPreferences(desired)
	if priorWallpaper != h.state.WallpaperPath {
		h.wallpaperReload()
	}
	h.prefStamp, _ = preferenceFileStamp(h.configPath)
	// Files sidebar geometry is local UI state. Enumerating unrelated HWNDs
	// and reapplying the OS caption during the toggle delays its first frame.
	if action != "sidebar:toggle" && action != "sidebar:resize" && action != "tabs:expand" && action != "tabs:collapse" {
		if !h.state.IndependentDesktop() {
			h.refreshWindows()
		}
		h.applyCaption()
	}
}
