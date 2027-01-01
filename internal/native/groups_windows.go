//go:build windows

package native

import (
	"github.com/ryandaaa/wingo/internal/model"
	"os"
	"strings"
)

type identityCacheEntry struct {
	Identity model.WindowIdentity
	AppID    string
}

func (h *host) requestShortcutIdentities() {
	if h.shortcutResults != nil {
		return
	}
	ch := make(chan []model.ShortcutIdentity, 1)
	h.shortcutResults = ch
	apps := append([]model.App(nil), h.baseApps...)
	hwnd := h.hwnd
	go func() {
		ch <- append(model.PackageShortcutIdentities(apps), readShortcutIdentities(apps)...)
		pPostMessage.Call(hwnd, 0x8020, 0, 0)
	}()
}
func (h *host) finishShortcutIdentities() {
	select {
	case v := <-h.shortcutResults:
		h.shortcuts = v
		h.refreshWindows()
	default:
	}
}
func groupRefs(windows []windowApp, prior map[uintptr]identityCacheEntry, comReady bool) ([]model.WindowRef, map[uintptr]identityCacheEntry) {
	next := map[uintptr]identityCacheEntry{}
	out := make([]model.WindowRef, 0, len(windows))
	own, _ := os.Executable()
	for _, w := range windows {
		id, ok := prior[w.Handle]
		if !ok || !id.Identity.Equal(w.Identity) {
			id = identityCacheEntry{Identity: w.Identity}
			if comReady {
				id.AppID = windowAUMID(w.Handle)
				if id.AppID == "" {
					id.AppID = processPackageAUMID(w.Identity)
				}
			}
		}
		name := w.Name
		if strings.EqualFold(own, w.Path) {
			if canonical, appID, internal := model.InternalAppFromTitle(w.Title); internal {
				name = canonical
				id.AppID = appID
			}
		}
		next[w.Handle] = id
		out = append(out, model.WindowRef{ID: uint64(w.Handle), Title: w.Title, Name: name, Path: w.Path, AppID: id.AppID, Token: w.Token, Minimized: w.Minimized, Maximized: w.Maximized, CanMinimize: w.CanMinimize, CanMaximize: w.CanMaximize, CanResize: w.CanResize, AlwaysOnTop: w.AlwaysOnTop})
	}
	return out, next
}
func (h *host) activateWindow(raw string) bool {
	if h.state.Panel == "Window switcher" {
		h.activateSwitcherTarget(raw)
		return true
	}
	h.stopSwitchFocus()
	w, ok := h.validatedWindow(raw)
	if !ok {
		h.staleWindowStatus()
		return true
	}
	if v, _, _ := pIsIconic.Call(w.Handle); v != 0 {
		pShowAsync.Call(w.Handle, 9)
	}
	pSetForeground.Call(selectedActivationHWND(w))
	if actual, _, _ := pForeground.Call(); !selectedFocusMatches(w, actual) && !trySelectedForeground(w) {
		h.state.Status = "Could not focus window. Select it again."
	}
	h.state.Panel = ""
	h.state.Focus = ""
	h.scheduleWindowRefresh(120)
	return true
}
