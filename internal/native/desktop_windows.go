//go:build windows

package native

import (
	"github.com/ryandaaa/wingo/internal/model"
	"strings"
	"unsafe"
)

func (h *host) desktopAction(a string) bool {
	if id, ok := strings.CutPrefix(a, "desktop-file:open:"); ok {
		return h.openDesktopFile(id)
	}
	if !strings.HasPrefix(a, "desktop:") && !strings.HasPrefix(a, "desktop-icon:") {
		return false
	}
	if !h.state.DesktopLayer() {
		return true
	}
	if strings.HasPrefix(a, "desktop:icon-size:") {
		h.desktopCheckpointAction(a)
		return true
	}
	action := ""
	if id, ok := strings.CutPrefix(a, "desktop-icon:"); ok {
		if _, found := h.state.DesktopFileAt(id); found {
			h.state.SelectDesktopIcon(id, false)
			return true
		}
		action = h.state.DesktopIconAction(id)
	} else {
		switch a {
		case "desktop:open-folder":
			action = h.state.DesktopFolderAction()
		case "desktop:refresh":
			if h.state.IndependentDesktop() {
				h.requestDesktopFiles(true)
				return true
			}
			h.state.Explorer.InvalidateListings()
			h.state.InvalidateIndex()
			h.refreshWindows()
			h.state.Panel = ""
			h.state.Focus = ""
			return true
		case "desktop:toggle-icons":
			h.state.DesktopIconsHidden = !h.state.DesktopIconsHidden
			if h.state.DesktopIconsHidden {
				h.state.SetDesktopSelection(nil)
			}
			h.savePreferences(a)
			return true
		case "desktop:icon-size-menu":
			var p point
			if result, _, _ := pCursorPoint.Call(uintptr(unsafe.Pointer(&p))); result != 0 && h.frame.Scale > 0 {
				pScreenToClient.Call(h.hwnd, uintptr(unsafe.Pointer(&p)))
				h.state.Context(a, float64(p.X)/h.frame.Scale, float64(p.Y)/h.frame.Scale)
			}
			return true
		case "desktop:save-layout", "desktop:restore-layout", "desktop:restore-previous-layout":
			h.desktopCheckpointAction(a)
			return true
		case "desktop:reset":
			h.state.DesktopPositions = nil
			h.savePreferences(a)
			return true
		}
	}
	if h.state.IndependentDesktop() {
		switch {
		case action == "thispc":
			return h.launchSurface("files-pc", "")
		case action == "namespace:"+model.RecycleNamespace:
			return h.launchSurface("files-recycle", "")
		case strings.HasPrefix(action, "jump:"):
			return h.launchSurface("files", strings.TrimPrefix(action, "jump:"))
		}
	}
	if action != "" && !h.systemAction(action) && !h.appAction(action) {
		h.state.Act(action)
	}
	return true
}
