//go:build windows

package native

import (
	"github.com/ryandaaa/wingo/internal/model"
	"strings"
)

func (h *host) folderPinAction(action string) bool {
	if path, ok := strings.CutPrefix(action, "folderpin:open:"); ok {
		if !h.state.HasFolderPin(path) {
			return true
		}
		if share, ok := model.NetworkFolderPin(path); ok {
			if !h.state.Explorer.ReadOnly {
				return true
			}
			if model.SameFolderPin(h.state.Explorer.Root, share) {
				if h.state.Explorer.Tab().Special != "" || !model.SameFolderPin(h.state.Explorer.Tab().Current.Path, share) {
					h.state.Explorer.Jump(share)
				}
				h.state.Panel = ""
				h.state.Focus = ""
			} else {
				h.launchSurface("files", share)
			}
			return true
		}
		if model.Inside(h.state.Explorer.Root, path) {
			h.state.Window = "Files"
			h.state.Panel = ""
			h.state.Focus = ""
			if h.state.Explorer.Tab().Special != "" || !model.SameFolderPin(h.state.Explorer.Tab().Current.Path, path) {
				h.state.Explorer.Jump(path)
			}
		} else if h.state.Explorer.ReadOnly {
			// An explicit pin outside this window's scoped folder opens an
			// independent read-only Files window, not an elevated edit root.
			h.launchSurface("files", path)
		}
		return true
	}
	add := strings.HasPrefix(action, "folderpin:add:")
	remove := strings.HasPrefix(action, "folderpin:remove:")
	if !add && !remove {
		return false
	}
	path := strings.TrimPrefix(action, "folderpin:add:")
	if remove {
		path = strings.TrimPrefix(action, "folderpin:remove:")
	}
	if !h.state.ChangeFolderPin(path, add) {
		h.state.Status = "Folder pin is unavailable"
		return true
	}
	if h.state.Explorer.ReadOnly {
		h.savePreferences(action)
	}
	return true
}
