//go:build windows

package native

import (
	"github.com/ryandaaa/wingo/internal/model"
	"strings"
)

// Only the Studio Looks page watches this tiny companion; other shell
// processes already synchronize the active appearance using settings.json.
func (h *host) readLooks(force, redraw bool) {
	s := h.state
	if h.configPath == "" {
		s.LooksUnavailable = true
		s.LooksStatus = "Look storage unavailable"
		return
	}
	stamp, exists := preferenceFileStamp(model.AppearanceLooksPath(h.configPath))
	if !force && h.looksKnown && ((exists && stamp == h.looksStamp) || (!exists && h.looksStamp == (preferenceStamp{}))) {
		return
	}
	c, e := model.LoadAppearanceLooks(h.configPath)
	h.looksKnown = true
	h.looksStamp = stamp
	s.AppearanceLooks = c
	s.LooksUnavailable = e != nil
	if e != nil {
		s.LooksStatus = "Saved looks unavailable; existing data was not changed"
	} else {
		s.LooksStatus = ""
	}
	if redraw && h.hwnd != 0 {
		h.redraw(h.hwnd)
	}
}
func (h *host) lookAction(action string) bool {
	s := h.state
	if action == "studio:looks" && s.Window == "Studio" && s.NativeMode {
		s.Act(action)
		h.readLooks(true, false)
		return true
	}
	if !strings.HasPrefix(action, "looks:") {
		return false
	}
	if s.Window != "Studio" || s.StudioPage != "Looks" || !s.NativeMode || h.configPath == "" {
		return true
	}
	unlock, e := lockPreferences()
	if e != nil {
		s.LooksStatus = e.Error()
		return true
	}
	defer unlock()
	p, c, e := model.ApplyAppearanceLook(h.configPath, action, s.Preferences())
	if e != nil {
		h.readLooks(true, false)
		s.LooksStatus = "Look not changed: " + e.Error()
		return true
	}
	s.AppearanceLooks = c
	s.LooksUnavailable = false
	h.looksKnown = true
	h.looksStamp, _ = preferenceFileStamp(model.AppearanceLooksPath(h.configPath))
	if strings.HasPrefix(action, "looks:apply:") {
		priorWallpaper := s.WallpaperPath
		s.ApplyPreferences(p)
		if priorWallpaper != s.WallpaperPath {
			h.wallpaperReload()
		}
		h.prefStamp, _ = preferenceFileStamp(h.configPath)
		h.prefsEdited = true
		h.applyCaption()
		s.LooksStatus = "Look applied"
	} else {
		s.LooksStatus = "Current look saved"
	}
	return true
}
