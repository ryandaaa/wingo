//go:build windows

package native

import (
	"github.com/ryandaaa/wingo/internal/model"
	"strings"
)

func (h *host) requestInstalledApps() {
	if h.installedAppsResults != nil {
		return
	}
	h.state.AppsLoading = true
	h.installedAppsResults = make(chan []model.App, 1)
	hwnd, ch := h.hwnd, h.installedAppsResults
	go func() { ch <- listInstalledApps(); pPostMessage.Call(hwnd, 0x8038, 0, 0) }()
}
func (h *host) finishInstalledApps() {
	select {
	case installed := <-h.installedAppsResults:
		h.state.AppsLoading = false
		var shortcuts, packages []model.App
		for _, a := range installed {
			if a.Packaged() {
				packages = append(packages, a)
			} else {
				shortcuts = append(shortcuts, a)
			}
		}
		h.baseApps = model.MergeInstalledApps(h.baseApps, shortcuts, packages)
		// The initial internal-only defaults can expand once. Never overwrite
		// loaded settings or deliberate pin edits made during discovery.
		if model.CanExpandInitialPins(h.state.Pinned, h.state.DockPinned, h.preferencesLoaded, h.prefsEdited) {
			for _, wanted := range []string{"Jelajah", "Nada", "Baca", "Tonton", "Windows Terminal", "Calculator", "Notepad", "Microsoft Edge"} {
				for _, a := range h.baseApps {
					if strings.EqualFold(a.Name, wanted) {
						h.state.Pinned = append(h.state.Pinned, a.Name)
						break
					}
				}
			}
			h.state.DockPinned = append([]string(nil), h.state.Pinned...)
		}
		h.requestShortcutIdentities()
		h.refreshWindows()
	default:
	}
}

// The AppsFolder is authoritative for package activation. Suppress only
// desktop shortcut duplicates proven to point to the same enumerated AUMID.
func listInstalledApps() []model.App {
	shortcuts := listShortcuts()
	packages := listPackagedApps()
	if len(packages) == 0 {
		return shortcuts
	}
	ids := map[string]bool{}
	for _, a := range packages {
		ids[strings.ToLower(a.AUMID)] = true
	}
	duplicates := map[string]bool{}
	for _, id := range readShortcutIdentities(shortcuts) {
		if ids[strings.ToLower(id.AppID)] {
			duplicates[id.Name] = true
		}
	}
	out := make([]model.App, 0, len(shortcuts)+len(packages))
	for _, a := range shortcuts {
		if !duplicates[a.Name] {
			out = append(out, a)
		}
	}
	return append(out, packages...)
}
