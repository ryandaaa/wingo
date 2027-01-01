//go:build windows

package native

import (
	"fmt"
	"runtime"
	"strings"
	"unsafe"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
)

type namespaceResult struct {
	Key      string
	Listing  model.NamespaceListing
	Recycle  map[string]recycleNativeItem
	Portable map[string]portableRoute
}
type restoreResult struct {
	ID      string
	Err     error
	Warning string
}

// At most one Windows Shell discovery and one recycle metadata scan are
// active, independently. A hung network service cannot stall window input,
// trigger an unbounded goroutine queue, or block the local Recycle Bin scan.
func (h *host) ensureNamespace() {
	if h.hwnd == 0 || h.smoke != nil || h.state.Window != "Files" || !h.state.Explorer.ReadOnly {
		return
	}
	ex := &h.state.Explorer
	key := ex.NamespaceKey()
	if key == "" {
		return
	}
	h.requestNamespace(key, false)
}
func (h *host) requestNamespace(key string, force bool) {
	if key == "" || !h.state.Explorer.ReadOnly {
		return
	}
	recycle := key == model.RecycleNamespace
	portable := model.PortableNamespaceKey(key)
	if recycle && (h.recycleScanBusy || h.recycleRestoreBusy) || portable && (h.portableScanBusy || h.portableCopyBusy) || !recycle && !portable && h.networkScanBusy {
		if force {
			h.state.Status = "Windows is still reading or restoring this location"
		}
		return
	}
	if !h.state.Explorer.BeginNamespace(key, force) {
		return
	}
	if h.namespaceResults == nil {
		h.namespaceResults = make(chan namespaceResult, 3)
	}
	ch, hwnd := h.namespaceResults, h.hwnd
	route := h.portableRoutes[key]
	if recycle {
		h.recycleScanBusy = true
	} else if portable {
		h.portableScanBusy = true
	} else {
		h.networkScanBusy = true
	}
	go func() {
		result := namespaceResult{Key: key}
		if recycle {
			result.Listing, result.Recycle = enumerateRecycleNamespace()
		} else if portable {
			result.Listing, result.Portable = enumeratePortableNamespace(key, route)
		} else {
			result.Listing = enumerateNetworkNamespace(key)
		}
		ch <- result
		pPostMessage.Call(hwnd, 0x802e, 0, 0)
	}()
}
func (h *host) finishNamespace() {
	select {
	case r := <-h.namespaceResults:
		if r.Key == model.RecycleNamespace {
			h.recycleScanBusy = false
			h.recycleEntries = r.Recycle
		} else if model.PortableNamespaceKey(r.Key) {
			h.portableScanBusy = false
			if h.portableRoutes == nil {
				h.portableRoutes = map[string]portableRoute{}
			}
			if h.portableFileRoutes == nil {
				h.portableFileRoutes = map[string]portableRoute{}
			}
			// Refresh invalidates old leaf routes for this parent. File metadata cannot
			// consume the independent folder navigation budget.
			for k, v := range h.portableFileRoutes {
				if v.ParentKey == r.Key {
					delete(h.portableFileRoutes, k)
				}
			}
			for i, row := range r.Listing.Rows {
				if row.PortableCopyable {
					key := model.PortableFilePrefix + row.ID
					route, ok := r.Portable[key]
					if !ok || len(h.portableFileRoutes) >= 4096 {
						r.Listing.Rows[i].PortableCopyable = false
						r.Listing.Partial = true
					} else {
						h.portableFileRoutes[key] = route
					}
					continue
				}
				key := model.PortableFolderPrefix + row.ID
				route, ok := r.Portable[key]
				if !ok {
					continue
				}
				if _, known := h.portableRoutes[key]; !known && len(h.portableRoutes) >= 1024 {
					r.Listing.Rows[i].Dir = false
					r.Listing.Rows[i].Kind = "Folder (navigation limit)"
					r.Listing.Partial = true
					continue
				}
				h.portableRoutes[key] = route
			}
		} else {
			h.networkScanBusy = false
		}
		h.state.Explorer.FinishNamespace(r.Key, r.Listing)
	default:
	}
}
func (h *host) namespaceAction(a string) bool {
	ex := &h.state.Explorer
	key := ex.NamespaceKey()
	switch a {
	case "system:recycle-bin", "system:network":
		// Stock Shell remains an explicit fallback, never used to fabricate WinGo rows.
		path := "shell:RecycleBinFolder"
		if a == "system:network" {
			path = "shell:NetworkPlacesFolder"
			if s, ok := strings.CutPrefix(key, model.NetworkServerPrefix); ok {
				path = s
			}
		}
		if err := shellOpen(path, h.hwnd); err != nil {
			h.state.Status = err.Error()
		}
		return true
	case "refresh":
		if key != "" {
			h.requestNamespace(key, true)
			return true
		}
	case "namespace-copy-out":
		if model.PortableNamespaceKey(key) {
			h.beginPortableCopy()
		}
		return true
	case "namespace-open":
		if key == "" {
			return true
		}
		h.openNamespaceSelected()
		return true
	case "namespace-restore":
		if key == model.RecycleNamespace {
			h.beginRecycleRestore()
		}
		return true
	}
	// Shell namespaces are not ordinary editable directories. Guard direct
	// keyboard/clipboard/drop paths even in an opt-in live-edit window.
	if key != "" && (strings.HasPrefix(a, "fileop:") || strings.HasPrefix(a, "archive:open-selected") || strings.HasPrefix(a, "pack:selected") || strings.HasPrefix(a, "photo:open-selected") || strings.HasPrefix(a, "note:open-selected") || a == "newfolder" || a == "live-edit:enable") {
		h.state.Status = "This shell location is read-only"
		return true
	}
	return false
}
func (h *host) openNamespaceSelected() {
	ex := &h.state.Explorer
	key := ex.NamespaceKey()
	if key == "" || key == model.RecycleNamespace {
		return
	}
	row, ok := ex.NamespaceEntry(ex.Tab().Current.Selected)
	if !ok {
		return
	}
	if model.PortableNamespaceKey(key) {
		if !row.Dir {
			h.state.Status = "Use Copy to folder for supported portable files"
			return
		}
		child := model.PortableFolderPrefix + row.ID
		if _, ok := h.portableRoutes[child]; !ok {
			h.state.Status = "Device folder unavailable; refresh and select again"
			return
		}
		ex.ShowNamespace(child)
		h.state.Panel = ""
		h.state.Focus = ""
		h.state.Status = ""
		return
	}
	if key == model.NetworkNamespace {
		server, ok := model.UNCServer(row.Path)
		if ok {
			ex.ShowNamespace(model.NetworkServerPrefix + server)
			h.state.Focus = ""
			h.state.Panel = ""
			h.state.Status = ""
		}
		return
	}
	if s, _, ok := model.UNCShare(row.Path); ok && strings.EqualFold(s, strings.TrimPrefix(key, model.NetworkServerPrefix)) {
		// New read-only window rooted at exactly the user-selected share.
		h.launchSurface("files", row.Path)
	}
}
func (h *host) beginRecycleRestore() {
	if h.recycleRestoreBusy || h.recycleScanBusy || h.liveFileBusy {
		h.state.Status = "Wait for the current file operation or refresh"
		return
	}
	ex := &h.state.Explorer
	selected, ok := ex.NamespaceEntry(ex.Tab().Current.Selected)
	item, exists := h.recycleEntries[selected.ID]
	if !ok || !exists || selected.ID == "" {
		h.state.Status = "Select a recycled item"
		return
	}
	if _, err := model.ValidRestoreDestination(item.Info.Original, item.Drive); err != nil {
		h.state.Status = err.Error() + ". Use Windows Recycle Bin for this item."
		return
	}
	msg, _ := windows.UTF16PtrFromString("Restore this item to its original location?\n\n" + item.Info.Original + "\n\nExisting files will not be overwritten. If the destination is unavailable, the item stays in the bin.")
	title, _ := windows.UTF16PtrFromString("Restore from Recycle Bin")
	answer, _, _ := pNoteMessage.Call(h.hwnd, uintptr(unsafe.Pointer(msg)), uintptr(unsafe.Pointer(title)), 0x134)
	runtime.KeepAlive(msg)
	runtime.KeepAlive(title)
	if answer != 6 {
		return
	}
	h.clearLiveHistory()
	h.recycleRestoreBusy = true
	h.state.Status = "Restoring selected item…"
	if h.restoreResults == nil {
		h.restoreResults = make(chan restoreResult, 1)
	}
	ch, hwnd, id := h.restoreResults, h.hwnd, selected.ID
	go func() {
		warning, err := restoreRecycleItem(item)
		ch <- restoreResult{id, err, warning}
		pPostMessage.Call(hwnd, 0x802f, 0, 0)
	}()
}
func (h *host) finishRecycleRestore() {
	select {
	case r := <-h.restoreResults:
		h.recycleRestoreBusy = false
		if r.Err != nil {
			h.state.Status = fmt.Sprintf("Restore not completed: %v", r.Err)
		} else if r.Warning != "" {
			h.state.Status = r.Warning
		} else {
			h.state.Status = "Item restored"
			h.state.Notify("Files", "Item restored", "The selected item was returned to its original location.", "folder-open")
		}
		h.requestNamespace(model.RecycleNamespace, true)
	default:
	}
}
