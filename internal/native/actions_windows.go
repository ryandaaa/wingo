//go:build windows

package native

import (
	"encoding/base64"
	"github.com/ryandaaa/wingo/internal/model"
	"os"
	"strconv"
	"strings"
	"time"
	"unsafe"
)

func (h *host) systemAction(a string) bool {
	if h.shellFileAction(a) {
		return true
	}
	if h.wallpaperAction(a) {
		return true
	}
	if h.libraryAction(a) {
		return true
	}
	if a == "focus:notes-find" && h.state.NoteSpace.Active && h.state.NoteSpace.FindOpen {
		h.state.SetFocus("notes-find")
		pNoteFocus.Call(h.hwnd)
		return true
	}
	if a == "focus:notes-search" && h.state.NoteSpace.Active {
		h.state.SetFocus("notes-search")
		pNoteFocus.Call(h.hwnd)
		return true
	}
	if target, ok := strings.CutPrefix(a, "qa:external-folder:"); ok {
		return h.systemAction("external-folder:" + target)
	}
	if h.bloomFilesAction(a) {
		return true
	}
	if p, ok := strings.CutPrefix(a, "recentfile:"); ok {
		h.openRecentPath(p)
		return true
	}
	if h.desktopAction(a) {
		return true
	}
	if h.folderPinAction(a) {
		return true
	}
	if a == "copy-path" {
		return h.copySelectedPath()
	}
	if h.openSearchNewResult(a) || h.openSearchResult(a) || h.fileNavigation(a) || h.fileTabAction(a) {
		return true
	}
	if name, ok := strings.CutPrefix(a, "app:new:"); ok && h.state.IndependentDock() {
		return h.openNewApp(name)
	}
	if action, ok := strings.CutPrefix(a, "window:"); ok && h.state.IndependentDock() {
		kind, target, found := strings.Cut(action, ":")
		if found {
			return h.requestWindowChange(kind, target)
		}
		return true
	}
	if target, ok := strings.CutPrefix(a, "window-menu:"); ok && h.state.IndependentDock() {
		var p point
		if result, _, _ := pCursorPoint.Call(uintptr(unsafe.Pointer(&p))); result != 0 && h.frame.Scale > 0 {
			pScreenToClient.Call(h.hwnd, uintptr(unsafe.Pointer(&p)))
			h.state.Context("activate-window:"+target, float64(p.X)/h.frame.Scale, float64(p.Y)/h.frame.Scale)
		}
		return true
	}
	if a == "desktop:show" && h.state.IndependentDock() {
		h.showDesktopAction()
		return true
	}
	if a == "shell:return" && !h.state.IndependentWindow() {
		if h.state.OverlayBrutal {
			_ = brutalSignalStop(h.state)
		}
		pPostMessage.Call(h.hwnd, 0x0010, 0, 0)
		return true
	}
	if h.liveJobAction(a) {
		return true
	}
	if feature, ok := strings.CutPrefix(a, "access:"); ok {
		if h.state.Panel == "Accessibility" {
			h.requestAccessibility(feature)
		}
		return true
	}
	if h.notificationAction(a) {
		return true
	}
	if h.namespaceAction(a) {
		return true
	}
	if a == "live-edit:enable" {
		h.confirmLiveEdit()
		return true
	}
	if h.liveFileAction(a) {
		return true
	}
	if action, ok := strings.CutPrefix(a, "media:"); ok {
		h.requestMedia(action)
		return true
	}
	if a == "radio:wifi" || a == "radio:bluetooth" {
		r := h.state.Devices.Radios
		kind, target := int32(1), r.WiFi
		if a == "radio:bluetooth" {
			kind, target = 3, r.Bluetooth
		}
		if !r.Busy && target.CanChange {
			h.requestRadios(kind, !target.On)
		}
		return true
	}
	if value, ok := strings.CutPrefix(a, "vpn:"); ok {
		if value == "refresh" {
			h.requestVPN("", "")
			return true
		}
		action, id, found := strings.Cut(value, ":")
		if found && (action == "connect" || action == "disconnect") {
			for _, p := range h.state.Devices.VPN.Profiles {
				if p.ID == id {
					h.requestVPN(id, action)
					break
				}
			}
		}
		return true
	}
	if a == "power:toggle" {
		p := h.state.Devices.Power
		if p.Busy {
			return true
		}
		if !p.CanChange || h.state.Devices.BatterySaver {
			if err := shellOpen("ms-settings:batterysaver", h.hwnd); err != nil {
				h.state.Status = err.Error()
			}
			return true
		}
		target := model.PowerEfficiency
		if p.Chosen == model.PowerEfficiency {
			target = h.powerBefore
			if !target.Valid() || target == model.PowerEfficiency {
				target = model.PowerBalanced
			}
		} else {
			h.powerBefore = p.Chosen
		}
		h.requestPowerMode(target)
		return true
	}
	if target, ok := strings.CutPrefix(a, "power-mode:"); ok {
		h.requestPowerMode(model.PowerMode(target))
		return true
	}
	if h.clipAction(a) {
		return true
	}
	if h.captureAction(a) {
		return true
	}
	if h.packAction(a) {
		return true
	}
	if h.ejectDeviceAction(a) {
		return true
	}
	if h.runAction(a) || h.shortcutAction(a) || h.workspaceAction(a) || h.jumpAction(a) || h.emojiAction(a) {
		return true
	}
	if h.tileAction(a) {
		return true
	}
	if h.snapAction(a) {
		return true
	}
	if h.registryAction(a) {
		return true
	}
	if h.eventAction(a) {
		return true
	}
	if h.deviceInventoryAction(a) {
		return true
	}
	if h.archiveAction(a) {
		return true
	}
	if h.noteAction(a) {
		return true
	}
	if path, ok := strings.CutPrefix(a, "player:open-file:"); ok {
		if h.state.Window == "Files" && h.state.Explorer.Tab().Current.Selected == path && len(h.state.Explorer.SelectedPaths()) == 1 && model.IsPlayerMedia(path) {
			h.launchSurface("media", path)
		}
		return true
	}
	if strings.HasPrefix(a, "player:") && h.playerAction(a) {
		return true
	}
	if strings.HasPrefix(a, "photo:") {
		if h.photoExtraAction(a) {
			return true
		}
		switch a {
		case "photo:open":
			h.photoPicker()
		case "photo:open-selected":
			p := h.state.Explorer.Tab().Current.Selected
			if model.IsPhoto(p) {
				h.launchSurface("photo", p)
			}
		case "photo:prev":
			h.photoStep(-1)
		case "photo:next":
			h.photoStep(1)
		case "photo:in":
			h.photoCenterZoom(1.25)
		case "photo:out":
			h.photoCenterZoom(.8)
		case "photo:fit":
			h.state.Photo.ToggleActual()
		case "photo:rotate":
			h.state.Photo.Rotate(1)
		}
		return true
	}

	if a == "calc:theme" {
		h.state.Dark = !h.state.Dark
		h.savePreferences("theme")
		return true
	}
	if kind, ok := strings.CutPrefix(a, "calc:unit:menu:"); ok {
		var pt point
		if result, _, _ := pCursorPoint.Call(uintptr(unsafe.Pointer(&pt))); result != 0 && h.frame.Scale > 0 {
			pScreenToClient.Call(h.hwnd, uintptr(unsafe.Pointer(&pt)))
			h.state.CalcUnitMenu(kind, float64(pt.X)/h.frame.Scale, float64(pt.Y)/h.frame.Scale)
		}
		return true
	}
	if a == "search-calc:copy" || a == "calc:copy" {
		v := h.state.CalcResult
		if a == "calc:copy" && h.state.CalcConverter {
			var e error
			v, e = h.state.CalcUnitResult()
			if e != nil {
				h.state.Status = e.Error()
				return true
			}
		}
		if a == "calc:copy" && h.state.CalcProgrammer {
			var e error
			v, e = h.state.ProgrammerResult()
			if e != nil {
				h.state.Status = e.Error()
				return true
			}
		}
		if a == "calc:copy" && v == "" && !h.state.CalcConverter && !h.state.CalcProgrammer {
			if n, err := h.state.CalcValue(); err == nil {
				v = model.FormatCalculation(n)
			}
		}
		if a == "search-calc:copy" {
			var ok bool
			v, ok = model.SearchCalculation(h.state.Query)
			if !ok {
				return true
			}
		}
		if v != "" {
			if e := writeClipboard(h.hwnd, v); e != nil {
				h.state.Status = e.Error()
			} else {
				h.state.Status = "Result copied"
			}
		}
		return true
	}

	if v, ok := strings.CutPrefix(a, "mix:"); ok {
		token, p, ok := strings.Cut(v, ":")
		if !ok {
			return true
		}
		id, err := base64.RawURLEncoding.DecodeString(token)
		n, e := strconv.Atoi(p)
		if err != nil || e != nil {
			return true
		}
		if !h.audio.setSession(string(id), n, nil) {
			h.state.Status = "That audio session is unavailable"
		}
		h.requestAudioDetails()
		return true
	}
	if v, ok := strings.CutPrefix(a, "mixmute:"); ok {
		id, err := base64.RawURLEncoding.DecodeString(v)
		if err != nil {
			return true
		}
		for _, s := range h.state.Devices.AudioDetails.Sessions {
			if s.ID == string(id) {
				mute := !s.Muted
				if !h.audio.setSession(s.ID, 0, &mute) {
					h.state.Status = "Could not change session mute"
				}
				break
			}
		}
		h.requestAudioDetails()
		return true
	}

	if a == "thispc" {
		h.state.Explorer.ShowDrives()
		h.state.Window = "Files"
		h.state.Panel = ""
		h.state.Focus = ""
		h.requestDrives()
		return true
	}
	if a == "refresh" && h.state.Explorer.Tab().Special == "Drives" {
		h.requestDrives()
		return true
	}
	if path, ok := strings.CutPrefix(a, "external-folder:"); ok {
		// These actions are produced only for enumerated drives and known folders.
		allowed := false
		for _, d := range h.state.Drives {
			if d.Path == path {
				allowed = true
				break
			}
		}
		for _, p := range h.state.Places {
			if p.Path == path {
				allowed = true
				break
			}
		}
		if allowed && h.state.Explorer.ReadOnly {
			h.launchSurface("files", path)
		} else {
			h.state.Status = "Folder unavailable in this preview"
		}
		return true
	}

	if a == "dock:hide" && h.state.IndependentDock() {
		if !h.trayRegistered {
			h.state.Status = "Tray icon unavailable; use Exit dock instead"
			return true
		}
		h.toggleDock()
		return true
	}
	if a == "group:preview-toggle" && h.state.Panel == "Windows" {
		h.state.GroupPreview = !h.state.GroupPreview
		if h.state.GroupPreview {
			h.state.GroupPreviewUnavailable = nil
		}
		h.state.PanelScroll = 0
		return true
	}
	if v, ok := strings.CutPrefix(a, "live-window:"); ok {
		return h.activateWindow(v)
	}
	if v, ok := strings.CutPrefix(a, "activate-window:"); ok {
		return h.activateWindow(v)
	}
	if strings.HasPrefix(a, "task:") && h.taskAction(a) {
		return true
	}
	if strings.HasPrefix(a, "disk:") && h.diskAction(a) {
		return true
	}
	if a == "folderfind:begin" {
		h.beginFolderFind()
		return true
	}
	if a == "folderfind:close" {
		h.stopFolderFind()
		return true
	}
	if path, ok := strings.CutPrefix(a, "folderfind:select:"); ok {
		if h.state.SelectFolderFind(path) {
			h.state.Focus = ""
		}
		return true
	}
	if path, ok := strings.CutPrefix(a, "folderfind:parent:"); ok {
		h.folderFindOpenParent(path)
		return true
	}
	if path, ok := strings.CutPrefix(a, "folderfind:open:"); ok {
		if h.state.FolderFindContains(path) {
			h.openIndexedPath(path)
		}
		return true
	}
	if a == "index:cancel" {
		h.cancelIndex()
		return true
	}
	if a == "index:volumes" {
		h.beginVolumeIndex()
		return true
	}
	if a == "index:build" {
		h.beginIndex()
		return true
	}
	if v, ok := strings.CutPrefix(a, "fileop:"); ok && h.fileAction(v) {
		return true
	}
	if a == "bluetooth:refresh" {
		h.requestBluetooth()
		return true
	}
	if v, ok := strings.CutPrefix(a, "brightness:"); ok {
		n, err := strconv.Atoi(v)
		if err == nil && h.state.Devices.BrightnessAvailable {
			h.requestBrightness(&n)
		}
		return true
	}
	if h.audioSwitchAction(a) {
		return true
	}
	if h.wifiAction(a) {
		return true
	}
	if a == "wifi:refresh" {
		if !h.state.Devices.WiFiChanging {
			h.state.Devices.WiFiStatus = "Scanning nearby networks…"
			h.requestWiFiMode(true, true)
		}
		return true
	}
	if v, ok := strings.CutPrefix(a, "volume:"); ok {
		n, err := strconv.Atoi(v)
		if err == nil && h.audio.set(n) {
			h.refreshDevice()
		} else {
			h.state.Status = "Could not change output volume"
		}
		return true
	}
	if a == "mute" {
		if h.audio.mute(!h.state.Devices.Muted) {
			h.refreshDevice()
		} else {
			h.state.Status = "Could not change mute state"
		}
		return true
	}
	if v, ok := strings.CutPrefix(a, "system-settings:"); ok {
		allowed := map[string]bool{"network-wifi": true, "bluetooth": true, "network-vpn": true, "powersleep": true, "sound": true, "display": true, "network-airplanemode": true, "privacy-location": true, "nightlight": true, "notifications": true, "batterysaver": true, "easeofaccess": true, "easeofaccess-keyboard": true, "easeofaccess-narrator": true, "easeofaccess-magnifier": true}
		if allowed[v] {
			if err := shellOpen("ms-settings:"+v, h.hwnd); err != nil {
				h.state.Status = err.Error()
			}
		}
		return true
	}
	return false
}

func (h *host) openSelected() {
	if h.state.Explorer.FindLocked {
		return
	}
	if h.state.Explorer.NamespaceKey() != "" {
		h.openNamespaceSelected()
		return
	}
	p := h.state.Explorer.Tab().Current.Selected
	if p == "" {
		return
	}
	info, err := os.Stat(p)
	if err != nil {
		h.state.Status = err.Error()
		return
	}
	if info.IsDir() {
		h.state.Explorer.Go(p)
		return
	}
	if err = shellOpen(p, h.hwnd); err != nil {
		h.state.Status = err.Error()
	} else {
		h.state.RecordRecent(p, time.Now(), info.Size(), true)
	}
}

func (h *host) openPath(p string) {
	if !model.Inside(h.state.Explorer.Root, p) {
		return
	}
	info, err := os.Stat(p)
	if err != nil {
		h.state.Status = err.Error()
		return
	}
	h.state.Panel = ""
	h.state.Focus = ""
	if info.IsDir() {
		if h.state.IndependentDock() {
			h.launchSurface("files", p)
			return
		}
		h.state.Window = "Files"
		h.state.Explorer.Jump(p)
		return
	}
	if err = shellOpen(p, h.hwnd); err != nil {
		h.state.Status = err.Error()
	} else {
		h.state.RecordRecent(p, time.Now(), info.Size(), true)
	}
}

func (h *host) refreshWiFi() {
	h.state.Devices.WiFiStatus = "Reading available networks…"
	h.requestWiFi(true)
}
