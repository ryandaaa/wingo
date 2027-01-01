//go:build windows

package native

import (
	"github.com/ryandaaa/wingo/internal/model"
)

func (h *host) watchDesktopCheckpoint() {
	path := model.DesktopCheckpointPath(h.configPath)
	stamp, exists := preferenceFileStamp(path)
	if h.desktopCheckpointKnown && exists && stamp == h.desktopCheckpointStamp {
		return
	}
	if h.desktopCheckpointKnown && !exists && h.desktopCheckpointStamp == (preferenceStamp{}) {
		return
	}
	c, e := model.LoadDesktopCheckpoint(h.configPath)
	if e != nil {
		h.desktopCheckpointKnown = true
		h.desktopCheckpointStamp = stamp
		h.state.DesktopLayoutSaved = false
		h.state.DesktopLayoutPrevious = false
		return
	}
	h.desktopCheckpointKnown = true
	h.desktopCheckpointStamp = stamp
	h.state.DesktopLayoutSaved = c.Saved != nil
	h.state.DesktopLayoutPrevious = c.BeforeRestore != nil
}

func (h *host) desktopCheckpointAction(action string) {
	if h.configPath == "" || !h.state.NativeMode || !h.state.DesktopLayer() || h.state.Window != "" {
		h.state.Status = "Desktop layout storage unavailable"
		return
	}
	if action == "desktop:save-layout" && (h.state.DesktopIconsHidden || h.frame.Image == nil || h.frame.Scale <= 0 || h.drag.Action != "") {
		h.state.Status = "Show icons and finish dragging before saving"
		return
	}
	unlock, e := lockPreferences()
	if e != nil {
		h.state.Status = e.Error()
		return
	}
	defer unlock()
	var visible map[string]model.DesktopCell
	if action == "desktop:save-layout" {
		visible = h.state.CaptureDesktopLayout(float64(h.frame.Image.Bounds().Dx())/h.frame.Scale, float64(h.frame.Image.Bounds().Dy())/h.frame.Scale)
	}
	p, c, e := model.ApplyDesktopCheckpoint(h.configPath, action, h.state.Preferences(), visible)
	if e != nil {
		h.state.Status = "Icon layout not changed: " + e.Error()
		return
	}
	h.state.DesktopLayoutSaved = c.Saved != nil
	h.state.DesktopLayoutPrevious = c.BeforeRestore != nil
	h.desktopCheckpointKnown = true
	h.desktopCheckpointStamp, _ = preferenceFileStamp(model.DesktopCheckpointPath(h.configPath))
	if action == "desktop:save-layout" {
		h.state.Notify("Desktop", "Icon layout saved", "Restore it from the desktop menu.", "save")
	} else {
		priorWallpaper := h.state.WallpaperPath
		h.state.ApplyPreferences(p)
		if priorWallpaper != h.state.WallpaperPath {
			h.wallpaperReload()
		}
		h.prefStamp, _ = preferenceFileStamp(h.configPath)
		h.prefsEdited = true
		h.state.Notify("Desktop", "Icon layout restored", "Files and shortcuts were not changed.", "check")
	}
	h.state.Status = ""
}
