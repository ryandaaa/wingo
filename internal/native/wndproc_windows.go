//go:build windows

package native

import (
	"github.com/ryandaaa/wingo/internal/model"
	"github.com/ryandaaa/wingo/internal/ui"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"
	"unsafe"
)

func coords(lp uintptr) (float64, float64) {
	return float64(int16(lp & 0xffff)), float64(int16((lp >> 16) & 0xffff))
}
func wndProc(hwnd uintptr, msg uint32, wp, lp uintptr) uintptr {
	h := current
	if h == nil {
		r, _, _ := pDef.Call(hwnd, uintptr(msg), wp, lp)
		return r
	}
	if h.attentionMessage != 0 && msg == h.attentionMessage && hwnd == h.hwnd {
		h.receiveWindowAttention(wp, lp)
		return 0
	}
	if h.desktopDismissMessage != 0 && msg == h.desktopDismissMessage {
		h.dismissDesktopClick(wp)
		return 0
	}
	if h.trayRestartMessage != 0 && msg == h.trayRestartMessage {
		h.verifyTrayRecovery(true)
		h.redraw(hwnd)
		return 0
	}
	switch msg {
	case trayCallback:
		if uint32(lp) == 0x0205 {
			h.trayMenu()
		} else if uint32(lp) == 0x0202 {
			h.toggleDock()
		}
		return 0
	case 0x0218: // WM_POWERBROADCAST: refresh real readings on power change/resume
		if h.hwnd == hwnd && h.state.IndependentDock() && h.smoke == nil && (wp == 0x0a || wp == 0x12 || wp == 0x07) {
			h.refreshBatteryStatus()
			h.redraw(hwnd)
			return 1
		}
	case 0x007e, 0x001a: // display/settings changed
		if msg == 0x007e {
			h.dockMonitor.Handle = 0
			if h.filesFull != nil && !h.filesFullBusy {
				h.checkFilesFullscreen(true)
				h.redraw(hwnd)
				return 0
			}
		}
		if h.state.IndependentDock() && h.hwnd != 0 {
			if msg == 0x001a && wp == 0x2f && h.state.UsesTopBar() {
				h.scheduleWindowRefresh(40)
			}
			h.redraw(hwnd)
			return 0
		}
	case 0x0021: // WM_MOUSEACTIVATE: desktop never steals focus
		if h.state.IndependentDesktop() {
			return 3
		}
	case 0x0006: // dismiss panel when another window activates
		if wp&0xffff == 0 && h.state.DismissFilesAddressEdit() {
			h.redraw(hwnd)
		}
		if h.state.IndependentDock() && wp&0xffff != 0 {
			if lp != 0 && lp != h.hwnd {
				h.focusBeforeDock = lp
			}
			if h.state.IsSearchPanel() {
				pNoteFocus.Call(h.hwnd)
			}
		}
		if h.state.IndependentDock() && wp&0xffff == 0 && (h.state.Panel != "" || len(h.state.Menu.Items) > 0) {
			if h.captureChildActivation(lp) {
				break
			}
			if h.startFocusAcquiring && h.state.IsSearchPanel() {
				break
			}
			if h.state.Panel == "Window switcher" {
				// A prior foreground transfer can arrive during the next
				// held Alt gesture. Leave the active selection intact.
				if alt, _, _ := pGetKey.Call(0x12); int16(alt) < 0 {
					break
				}
			}
			h.state.Panel = ""
			h.state.Focus = ""
			h.state.Menu = model.ContextMenu{}
			h.redraw(hwnd)
		}
	case 0x0084: // hit testing: layered alpha zero also passes clicks through
		if h.state.IndependentDock() && h.frame.Image != nil {
			x, y := coords(lp)
			p := point{int32(x), int32(y)}
			pScreenToClient.Call(hwnd, uintptr(unsafe.Pointer(&p)))
			if !h.frame.Image.Bounds().Empty() && p.X >= 0 && p.Y >= 0 && int(p.X) < h.frame.Image.Bounds().Dx() && int(p.Y) < h.frame.Image.Bounds().Dy() && h.frame.Image.RGBAAt(int(p.X), int(p.Y)).A > 0 && h.frame.HitAt(float64(p.X), float64(p.Y)) != "" {
				return 1
			}
			return ^uintptr(0)
		}

	case 0x0020:
		if h.state.Window == "Capture" && h.state.Capture.Overlay {
			a := h.state.Hover
			if h.captureDragging {
				a = "capture:handle:" + h.captureHandle
			}
			id := uintptr(0)
			switch a {
			case "capture:canvas":
				id = 32515
			case "capture:move", "capture:handle:move":
				id = 32646
			case "capture:handle:n", "capture:handle:s":
				id = 32645
			case "capture:handle:w", "capture:handle:e":
				id = 32644
			case "capture:handle:nw", "capture:handle:se":
				id = 32642
			case "capture:handle:ne", "capture:handle:sw":
				id = 32643
			}
			if id != 0 {
				cursor, _, _ := pLoadCursor.Call(0, id)
				pSidebarCursor.Call(cursor)
				return 1
			}
		}
		if h.sidebarDrag.Active || h.state.Hover == "sidebar:resize" {
			cursor, _, _ := pLoadCursor.Call(0, 32644)
			pSidebarCursor.Call(cursor)
			return 1
		}
	case 0x0024: // WM_GETMINMAXINFO
		if !h.state.IndependentDock() && lp != 0 {
			info := (*minMaxInfo)(unsafe.Pointer(lp))
			dpi := uintptr(96)
			if pDPI.Find() == nil {
				if d, _, _ := pDPI.Call(hwnd); d != 0 {
					dpi = d
				}
			}
			minW, minH := int32(690*dpi/96), int32(440*dpi/96)
			if h.state.Window == "Clipboard" {
				minW, minH = int32(300*dpi/96), int32(300*dpi/96)
			}
			if h.state.Window == "Capture" && h.state.Capture.Toast {
				minW, minH = int32(410*dpi/96), int32(126*dpi/96)
			}
			if area, e := workArea(hwnd); e == nil {
				minW = min(minW, area.R-area.L)
				minH = min(minH, area.B-area.T)
			}
			info.MinTrackSize = point{minW, minH}
			return 0
		}
	case 0x0133: // WM_CTLCOLOREDIT
		if h.state.NoteSpace.Active && lp == h.notes.title && lp != 0 {
			p := ui.NotesPalette(h.state.Dark)
			return h.libraryTitleColor(wp, p.Ink, p.Paper)
		}
		if lp == h.note.hwnd && lp != 0 {
			return h.noteColors(wp)
		}
	case 0x004e: // WM_NOTIFY native rich selection
		if h.state.NoteSpace.Active && lp != 0 {
			header := (*struct {
				From, ID uintptr
				Code     uint32
			})(unsafe.Pointer(lp))
			if header.From == h.notes.body.hwnd && header.Code == 0x0702 && !h.notes.updating {
				h.libraryFormatState()
				h.redraw(hwnd)
				return 0
			}
		}
	case 0x0111: // WM_COMMAND / EDIT EN_CHANGE
		if h.state.NoteSpace.Active && (lp == h.notes.title || lp == h.notes.body.hwnd) && lp != 0 && uint16(wp>>16) == 0x0300 && !h.notes.updating {
			h.libraryChanged()
			return 0
		}
		if lp == h.note.hwnd && lp != 0 && uint16(wp>>16) == 0x0300 && !h.note.updating {
			h.noteReadText()
			h.redraw(hwnd)
			return 0
		}
	case 0x0010:
		if h.ejectRequestBusy {
			h.state.Status = "Wait for Windows to finish safe eject"
			h.redraw(hwnd)
			return 0
		}
		if h.state.Capture.Recording.Active {
			h.stopRecording()
			return 0
		}
		if h.state.NoteSpace.Active && !h.libraryCloseAllowed() {
			h.redraw(hwnd)
			return 0
		}
		if h.state.Packing {
			if h.packCancel != nil {
				h.packCancel()
			}
			h.state.Status = "Cancelling archive…"
			h.redraw(hwnd)
			return 0
		}
		if h.state.Archive.Extracting {
			if h.archiveCancel != nil {
				h.archiveCancel()
			}
			h.state.Status = "Cancelling extraction…"
			h.redraw(hwnd)
			return 0
		}
		if h.note.hwnd != 0 && !h.confirmDiscardNote() {
			return 0
		}
		if h.diskCancel != nil {
			h.diskCancel()
		}
		if h.archiveExport.running {
			h.cancelArchiveExport()
			h.state.Status = "Cancelling archive drag…"
			h.redraw(hwnd)
			return 0
		}
		if h.importBusy || h.liveFileBusy || h.recycleRestoreBusy || h.fileExportActive {
			h.state.Status = "Wait for the current file operation, or cancel in its Windows dialog"
			h.redraw(hwnd)
			return 0
		}
		h.stopTiling()
		h.disableShortcuts()
		h.recordSmokeReturn()
		h.saveOwnWindowGeometry()
		pDestroyWindow.Call(hwnd)
		return 0
	case 0x00ff: // WM_INPUT; DefWindowProc still handles raw-input cleanup
		h.handleDockTouchpadRaw(lp)
	case 0x00fe: // WM_INPUT_DEVICE_CHANGE
		if wp == 2 {
			h.handleDockTouchpadRemoval(lp)
		}
	case 0x0312:
		h.interruptDockTouchpad()
		h.onShortcut(wp)
		return 0
	case 0x031D:
		if h.clipListening {
			h.recordClip(false)
			h.redraw(hwnd)
		}
		return 0
	case 0x0002:
		h.stopWindowAttention()
		if h.checksumCancel != nil {
			h.checksumCancel()
		}
		h.cancelArchiveExport()
		if h.recordCtl != nil {
			h.recordCtl.stop.Store(true)
		}
		if h.taskBootCancel != nil {
			h.taskBootCancel()
		}
		h.closeDockDrop()
		h.closeLiveThumbs()
		if h.eventCancel != nil {
			h.eventCancel()
		}
		h.closeIndexWorkers()
		if h.folderFindRun != nil {
			h.folderFindRun.cancel()
		}
		h.closeNotificationConsent(true)
		h.stopNotificationWatch()
		if h.notices.cancel != nil {
			h.notices.cancel()
		}
		if h.clipListening {
			h.stopClip()
		}
		h.removeTray()
		pKillTimer.Call(hwnd, 1)
		pQuit.Call(0)
		return 0 // destroy
	case 0x0003: // WM_MOVE: normal screen bounds only
		if h.hwnd == hwnd {
			h.observeOwnWindowGeometry(false)
		}
	case 0x0005:
		if h.hwnd == hwnd && wp == 0 {
			h.observeOwnWindowGeometry(false)
		}
		h.state.FilesDetailScroll = 0
		h.layoutNoteEditor()
		if !h.state.IndependentDock() {
			h.redraw(hwnd)
		}
		return 0 // size
	case 0x0014:
		return 1 // erase: entire buffer painted
	case 0x000F:
		if h.state.IndependentDock() {
			var ps paint
			pBegin.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
			pEnd.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		} else {
			h.paint(hwnd)
		}
		return 0
	case 0x02E0:
		if h.filesFull != nil && !h.filesFullBusy {
			h.checkFilesFullscreen(true)
			h.redraw(hwnd)
			return 0
		}
		if h.state.IndependentDock() {
			if h.hwnd != 0 {
				h.redraw(hwnd)
			}
			return 0
		}
		if lp != 0 {
			r := (*rect)(unsafe.Pointer(lp))
			pSetWindowPos.Call(hwnd, 0, uintptr(r.L), uintptr(r.T), uintptr(r.R-r.L), uintptr(r.B-r.T), 0x0014)
		}
		h.redraw(hwnd)
		return 0
	case 0x0201:
		if h.rightFileDrag.Pressed != "" {
			h.cancelRightFileDrag()
			return 0
		}
		h.cancelPixelScroll()
		h.cancelNoteBodyWheel()
		if h.state.IndependentDesktop() {
			h.notifyDesktopOutsideClick()
		}
		x, y := coords(lp)
		h.pressed = h.frame.HitAt(x, y)
		if h.pressed != "focus:address" {
			h.state.DismissFilesAddressEdit()
		}
		h.leftButtonDown = true
		if h.beginPanelScrollbar(x, y) {
			return 0
		}
		if h.beginSidebarDrag(x, y) {
			return 0
		}
		if h.beginCaptureDrag(x, y) {
			return 0
		}
		if h.beginPhotoPan(x, y) {
			return 0
		}
		if h.beginSlider(x, y) {
			return 0
		}
		if h.frame.Image != nil {
			h.beginDrag(x, y)
		}
		h.redraw(hwnd)
		return 0
	case 0x0215, 0x001f:
		h.cancelRightFileDrag()
		h.leftButtonDown = false
		h.pressed = ""
		h.cancelPanelScrollbar()
		h.captureDragging = false
		h.photoPan = photoPan{}
		h.cancelSlider()
		h.cancelSidebarDrag()
		h.cancelDrag()
		return 0
	case 0x02A3:
		h.leftButtonDown = false
		h.mouseTracked = false
		h.state.Hover = ""
		h.pressed = ""
		h.redraw(hwnd)
		return 0
	case 0x0200:
		h.trackMouseLeave()
		x, y := coords(lp)
		if h.updateRightFileDrag(x, y) {
			return 0
		}
		if h.updatePanelScrollbar(y) {
			return 0
		}
		if h.updateSidebarDrag(x) {
			return 0
		}
		if h.state.Window == "Capture" && h.state.Capture.Overlay && h.state.Capture.Mode == "Window" && h.state.Capture.Countdown == 0 && h.frame.HitAt(x, y) == "capture:canvas" {
			if p, ok := h.capturePoint(x, y); ok {
				before := h.state.Capture.SelectedWindow
				h.state.Capture.WindowAt(p)
				if before != h.state.Capture.SelectedWindow {
					h.redraw(hwnd)
				}
			}
		}
		if h.updateCaptureDrag(x, y) {
			return 0
		}
		if h.updatePhotoPan(x, y) {
			return 0
		}
		if h.updateSlider(x) {
			return 0
		}
		if h.updateDrag(x, y) {
			return 0
		}
		a := h.frame.HitAt(x, y)
		if a != h.state.Hover {
			h.state.Hover = a
			h.redraw(hwnd)
		}
		return 0
	case 0x0233:
		paths, err := readDrop(wp)
		if err == nil && h.state.IndependentDock() {
			err = h.legacyDockDrop(wp, paths)
			pDragFinish.Call(wp)
			if err != nil {
				h.state.Status = err.Error()
			}
			h.redraw(hwnd)
			return 0
		}
		var dropPoint point
		inClient, _, _ := pFileDragPoint.Call(wp, uintptr(unsafe.Pointer(&dropPoint)))
		pDragFinish.Call(wp)
		if h.state.NoteSpace.Active {
			h.libraryImportDropped(paths, err)
		} else if err != nil {
			h.state.Status = err.Error()
		} else if h.state.Window == "Files" && h.state.IndependentWindow() {
			if inClient == 0 {
				h.state.Status = "Drop inside an editable folder"
			} else if target := h.filesDropAt(float64(dropPoint.X), float64(dropPoint.Y)); target != "" {
				h.beginImportAt(paths, target, true)
			} else {
				h.state.Status = "Choose an editable folder to drop files into"
			}
		} else if h.state.Window != "Files" {
			h.state.Status = "Open a folder before dropping files"
		} else {
			h.beginImport(paths)
		}
		h.redraw(hwnd)
		return 0
	case 0x0207: // middle button
		if h.state.IndependentDesktop() {
			h.notifyDesktopOutsideClick()
		}
		h.middlePressed = ""
		if h.state.IndependentDock() {
			x, y := coords(lp)
			a := h.frame.HitAt(x, y)
			if strings.HasPrefix(a, "app:") {
				h.middlePressed = a
			}
		}
		return 0
	case 0x0208:
		if h.state.IndependentDock() && h.middlePressed != "" {
			x, y := coords(lp)
			a := h.frame.HitAt(x, y)
			if a == h.middlePressed {
				h.openNewApp(strings.TrimPrefix(a, "app:"))
				h.redraw(hwnd)
			}
		}
		h.middlePressed = ""
		return 0
	case 0x0204:
		x, y := coords(lp)
		h.beginRightFileDrag(x, y)
		if h.rightFileDrag.Pressed != "" {
			return 0
		}
	case 0x0205:
		if h.state.IndependentDesktop() {
			h.notifyDesktopOutsideClick()
		}
		x, y := coords(lp)
		if h.finishRightFileDrag(x, y) {
			return 0
		}
		a := h.frame.HitAt(x, y)
		if h.legacyTrayClick(a, traySecondary, x, y) {
			h.redraw(hwnd)
			return 0
		}
		if a == "" && h.state.DesktopLayer() && h.state.Window == "" && h.state.Panel == "" {
			a = "desktop:background"
		}
		h.state.Context(a, x/h.frame.Scale, y/h.frame.Scale)
		h.redraw(hwnd)
		return 0
	case 0x0202:
		armed, down := h.leftButtonDown, h.pressed
		h.leftButtonDown = false
		h.pressed = ""
		sx, sy := coords(lp)
		if h.endPanelScrollbar(sy) {
			return 0
		}
		if h.endSidebarDrag(sx) {
			return 0
		}
		if h.endCaptureDrag(sx, sy) {
			return 0
		}
		if h.endPhotoPan() {
			return 0
		}
		if h.endSlider(sx) {
			return 0
		}
		// Final button-up coordinates are authoritative for a captured
		// drag even when Windows coalesced the final WM_MOUSEMOVE.
		if h.drag.Action != "" {
			h.updateDrag(sx, sy)
		}
		if h.endDrag() {
			return 0
		}
		x, y := coords(lp)
		a := h.frame.HitAt(x, y)
		if !model.ClickReleaseMatches(armed, down, a) {
			h.redraw(hwnd)
			return 0
		}
		if h.legacyTrayClick(a, trayPrimary, x, y) {
			h.redraw(hwnd)
			return 0
		}
		if len(h.state.Menu.Items) > 0 {
			if !strings.HasPrefix(a, "menu:") {
				h.rightDropPlan = model.RightFileDrop{}
				h.state.Menu = model.ContextMenu{}
				h.redraw(hwnd)
				return 0
			}
			a = strings.TrimPrefix(a, "menu:")
			h.state.Menu = model.ContextMenu{}
		}
		if a == "dock:exit" {
			pPostMessage.Call(hwnd, 0x0010, 0, 0)
			return 0
		}
		if a == "close" && h.state.IndependentWindow() {
			pPostMessage.Call(hwnd, 0x0010, 0, 0)
			return 0
		}
		if h.state.Window == "Files" && (strings.HasPrefix(a, "select:") || strings.HasPrefix(a, "go:")) {
			h.state.Explorer.ResetTypeahead()
			ctrl, _, _ := pGetKey.Call(0x11)
			shift, _, _ := pGetKey.Call(0x10)
			if int16(ctrl) < 0 || int16(shift) < 0 {
				_, p, _ := strings.Cut(a, ":")
				if h.state.Focus == "rename" {
					h.state.SetFocus("")
				}
				h.state.Explorer.SelectModified(p, int16(ctrl) < 0, int16(shift) < 0)
				h.redraw(hwnd)
				return 0
			}
		}
		if id, ok := strings.CutPrefix(a, "desktop-icon:"); ok && h.state.DesktopLayer() {
			ctrl, _, _ := pGetKey.Call(0x11)
			if int16(ctrl) < 0 {
				h.state.SelectDesktopIcon(id, true)
				h.redraw(hwnd)
				return 0
			}
		}
		h.dispatchSurfaceAction(hwnd, a)
		return 0
	case 0x0203:
		x, y := coords(lp)
		if h.state.Window == "Photo" && h.frame.HitAt(x, y) == "photo:canvas" {
			h.state.Photo.ToggleActual()
			h.redraw(hwnd)
			return 0
		}
		a := h.frame.HitAt(x, y)
		if id, ok := strings.CutPrefix(a, "desktop-icon:"); ok && h.state.IndependentDesktop() {
			if _, found := h.state.DesktopFileAt(id); found {
				h.openDesktopFile(id)
				h.redraw(hwnd)
				return 0
			}
		}
		if name, ok := strings.CutPrefix(a, "archive:select:"); ok && h.state.Window == "Archive" {
			h.state.Archive.Enter(name)
			h.redraw(hwnd)
			return 0
		}
		if a == "preview:move" && h.state.Surface == model.SurfacePreview {
			h.state.PreviewMax = !h.state.PreviewMax
			h.redraw(hwnd)
			return 0
		}
		if path, ok := strings.CutPrefix(a, "folderfind:select:"); ok {
			if h.state.SelectFolderFind(path) {
				h.openIndexedPath(path)
				h.redraw(hwnd)
			}
		} else if id, ok := strings.CutPrefix(a, "namespace-select:"); ok {
			if _, found := h.state.Explorer.NamespaceEntry(id); found {
				h.state.Explorer.Select(id)
				h.openNamespaceSelected()
				h.redraw(hwnd)
			}
		} else if path, ok := strings.CutPrefix(a, "select:"); ok {
			h.state.Explorer.Select(path)
			h.openSelected()
			h.redraw(hwnd)
		}
		return 0
	case 0x020C:
		if h.filesKeyScope() {
			button := uint16(wp >> 16)
			if button == 1 || button == 2 {
				action := "back"
				if button == 2 {
					action = "forward"
				}
				h.fileNavigation(action)
				h.redraw(hwnd)
				return 1
			}
		}
		r, _, _ := pDef.Call(hwnd, uintptr(msg), wp, lp)
		return r
	case 0x020A:
		if h.state.Window == "Photo" {
			x, y := coords(lp)
			pt := point{int32(x), int32(y)}
			pScreenToClient.Call(hwnd, uintptr(unsafe.Pointer(&pt)))
			factor := .8
			if int16(wp>>16) > 0 {
				factor = 1.25
			}
			if h.frame.HitAt(float64(pt.X), float64(pt.Y)) == "photo:canvas" {
				h.photoZoom(factor, float64(pt.X), float64(pt.Y))
			} else {
				for _, r := range h.frame.Scrolls {
					if r.Rect.Contains(float64(pt.X)/h.frame.Scale, float64(pt.Y)/h.frame.Scale) {
						delta := -int(int16(wp>>16)) / 120
						if r.Path == "@photo-gallery" {
							h.state.Photo.BrowseOffset = max(0, min(r.Limit, h.state.Photo.BrowseOffset+delta*6))
						}
						if r.Path == "@photo-film" {
							h.state.Photo.FilmOffset = max(-h.state.Photo.Index, min(r.Limit, h.state.Photo.FilmOffset+delta))
						}
						h.requestPhotoThumbs()
						break
					}
				}
			}
			h.redraw(hwnd)
			return 0
		}
		if len(h.state.Menu.Items) > 0 || h.state.Panel != "" || h.state.Window == "Files" || h.state.Window == "Tasks" || h.state.Window == "Devices" || h.state.Window == "Events" || h.state.Window == "Registry" || h.state.Window == "Disk" || h.state.Window == "Archive" || h.state.Window == "Clipboard" || h.state.Window == "Studio" || h.state.Window == "Calc" || h.state.NoteSpace.Active {
			x, y := coords(lp)
			p := point{int32(x), int32(y)}
			pScreenToClient.Call(hwnd, uintptr(unsafe.Pointer(&p)))
			for ri := len(h.frame.Scrolls) - 1; ri >= 0; ri-- {
				r := h.frame.Scrolls[ri]
				if r.Rect.Contains(float64(p.X)/h.frame.Scale, float64(p.Y)/h.frame.Scale) {
					if r.Path == "@notes" || r.Path == "@all-apps" {
						h.queuePixelScroll(r.Path, -int(int16(wp>>16)))
						return 0
					}
					delta := -int(int16(wp>>16)) / 40
					if r.Path == "@legacy-tray" {
						h.state.LegacyTrayScroll = max(0, min(r.Limit, h.state.LegacyTrayScroll+delta/3))
					} else if r.Path == "@menu" {
						h.state.Menu.Scroll = max(0, min(r.Limit, h.state.Menu.Scroll+delta))
						h.state.Menu.KeyIndex = 0
					} else if r.Path == "@clip" {
						h.state.ClipHistory.Scroll = max(0, min(r.Limit, h.state.ClipHistory.Scroll+delta))
					} else if r.Path == "@archive" {
						h.state.Archive.Scroll = max(0, min(r.Limit, h.state.Archive.Scroll+delta))
					} else if r.Path == "@registry-keys" {
						h.state.Registry.KeyScroll = max(0, min(r.Limit, h.state.Registry.KeyScroll+delta))
					} else if r.Path == "@registry-values" {
						h.state.Registry.ValueScroll = max(0, min(r.Limit, h.state.Registry.ValueScroll+delta))
					} else if r.Path == "@registry-detail" {
						h.state.Registry.DetailScroll = max(0, min(r.Limit, h.state.Registry.DetailScroll+delta))
					} else if r.Path == "@events" {
						h.state.EventLog.Scroll = max(0, min(r.Limit, h.state.EventLog.Scroll+delta))
					} else if r.Path == "@event-detail" {
						h.state.EventLog.DetailScroll = max(0, min(r.Limit, h.state.EventLog.DetailScroll+delta))
					} else if r.Path == "@inventory-classes" {
						h.state.Inventory.ClassScroll = max(0, min(r.Limit, h.state.Inventory.ClassScroll+delta))
					} else if r.Path == "@inventory" {
						h.state.Inventory.Scroll = max(0, min(r.Limit, h.state.Inventory.Scroll+delta))
					} else if r.Path == "@emoji" {
						h.state.Emoji.Scroll = max(0, min(r.Limit, h.state.Emoji.Scroll+delta))
					} else if r.Path == "@shortcuts" {
						h.state.ShortcutScroll = max(0, min(r.Limit, h.state.ShortcutScroll+delta))
					} else if r.Path == "@jump" {
						h.state.JumpScroll = max(0, min(r.Limit, h.state.JumpScroll+delta))
					} else if r.Path == "@workspaces" {
						h.state.WorkspaceScroll = max(0, min(r.Limit, h.state.WorkspaceScroll+delta))
					} else if r.Path == "@workspaces-windows" {
						h.state.WorkspaceWindowScroll = max(0, min(r.Limit, h.state.WorkspaceWindowScroll+delta))
					} else if r.Path == "@tiling" {
						h.state.TilingScroll = max(0, min(r.Limit, h.state.TilingScroll+delta))
					} else if r.Path == "@disk" {
						h.state.DiskScroll = max(0, min(r.Limit, h.state.DiskScroll+delta))
					} else if r.Path == "@calc-history" {
						h.state.CalcHistoryScroll = max(0, min(r.Limit, h.state.CalcHistoryScroll+delta))

					} else if r.Path == "@task-boot-samples" {
						h.state.TaskBootSampleScroll = max(0, min(r.Limit, h.state.TaskBootSampleScroll+delta))
					} else if r.Path == "@task-boot-impact" {
						h.state.TaskBootImpactScroll = max(0, min(r.Limit, h.state.TaskBootImpactScroll+delta))
					} else if r.Path == "@task-detail" {
						step := 0
						if delta > 0 {
							step = 1
						} else if delta < 0 {
							step = -1
						}
						h.state.TaskDetailScroll = max(0, min(r.Limit, h.state.TaskDetailScroll+step))
					} else if r.Path == "@tasks" {
						h.state.TaskScroll = max(0, min(r.Limit, h.state.TaskScroll+delta))
					} else if r.Path == "@namespace" {
						t := h.state.Explorer.Tab()
						t.Current.Scroll = max(0, min(r.Limit, t.Current.Scroll+delta))
					} else if r.Path == "@files-home" {
						t := h.state.Explorer.Tab()
						step := 0
						if delta > 0 {
							step = 1
						} else if delta < 0 {
							step = -1
						}
						t.Current.Scroll = max(0, min(r.Limit, t.Current.Scroll+step))
					} else if r.Path == "@files-detail" {
						h.state.FilesDetailScroll = max(0, min(r.Limit, h.state.FilesDetailScroll+func() int {
							if delta < 0 {
								return -1
							}
							if delta > 0 {
								return 1
							}
							return 0
						}()))
					} else if r.Path == "@files-tabs" {
						h.state.Explorer.ScrollTabRail(max(1, int(r.Rect.H/model.FilesTabRowPitch)), delta)
					} else if r.Path == "@files-sidebar" {
						h.state.FilesSidebarScroll = max(0, min(r.Limit, h.state.FilesSidebarScroll+delta))
					} else if r.Path == "@studio" {
						h.state.StudioScroll = max(0, min(r.Limit, h.state.StudioScroll+func() int {
							if delta < 0 {
								return min(-1, delta/3)
							}
							if delta > 0 {
								return max(1, delta/3)
							}
							return 0
						}()))
					} else if r.Path == "@panel" {
						h.state.PanelScroll = max(0, min(r.Limit, h.state.PanelScroll+delta))
						h.showPanelScrollIndicator()
					} else if h.state.Panel == "" {
						if h.state.Window == "Files" && h.fileGrid() && !h.state.FolderFindActive() && r.Path == h.state.Explorer.Tab().Current.Path {
							h.scrollFileGrid(r.Path, r.Limit, -int(int16(wp>>16)))
						} else {
							h.gridWheelRemainder = 0
							h.state.Explorer.Scroll(r.Path, delta, r.Limit)
						}
					}
					break
				}
			}
			h.redraw(hwnd)
		}
		return 0
	case 0x0104: // WM_SYSKEYDOWN: only scoped Alt navigation, never Alt+F4/Tab
		if h.captureShortcutKey(wp) {
			h.redraw(hwnd)
			return 0
		}
		if h.filesKeyScope() && lp&(1<<29) != 0 {
			action := ""
			switch wp {
			case 0x25:
				action = "back"
			case 0x27:
				action = "forward"
			case 0x26:
				action = "up"
			}
			if action != "" {
				h.fileNavigation(action)
				h.redraw(hwnd)
				return 0
			}
			if wp == 'D' {
				h.state.FocusAddress()
				h.redraw(hwnd)
				return 0
			}
		}
		r, _, _ := pDef.Call(hwnd, uintptr(msg), wp, lp)
		return r
	case 0x0106:
		if h.filesKeyScope() && lp&(1<<29) != 0 && (wp == 'd' || wp == 'D') {
			return 0
		}
		r, _, _ := pDef.Call(hwnd, uintptr(msg), wp, lp)
		return r
	case 0x0100:
		if wp == 0x1b {
			h.rightDropPlan = model.RightFileDrop{}
			if h.rightFileDrag.Pressed != "" {
				h.cancelRightFileDrag()
				return 0
			}
		}
		if h.state.Panel == "Window switcher" {
			switch wp {
			case 0x1b:
				h.cancelWindowSwitcher()
				return 0
			case 0x0d:
				h.commitWindowSwitcher()
				return 0
			case 0x25:
				h.stepWindowSwitcher(-1)
				return 0
			case 0x27, 0x09:
				h.stepWindowSwitcher(1)
				return 0
			}
		}
		if h.emojiKey(wp) {
			h.redraw(hwnd)
			return 0
		}
		if h.captureShortcutKey(wp) {
			h.redraw(hwnd)
			return 0
		}
		ctrl, _, _ := pGetKey.Call(0x11)
		held := int16(ctrl) < 0
		shift, _, _ := pGetKey.Call(0x10)
		extend := int16(shift) < 0
		if h.state.NoteSpace.Active {
			if held && wp == 'F' {
				h.libraryAction("notes:find-open")
				return 0
			}
			if h.state.NoteSpace.FindOpen {
				if wp == 0x1b {
					h.libraryAction("notes:find-close")
					return 0
				}
				if wp == 0x72 || wp == 0x0d && h.state.Focus == "notes-find" {
					if extend {
						h.libraryAction("notes:find-prev")
					} else {
						h.libraryAction("notes:find-next")
					}
					return 0
				}
			}
		}
		if h.compactFilesDetail() && len(h.state.Menu.Items) == 0 {
			switch {
			case wp == 0x1b || wp == 0x08:
				h.state.Act("detail:close")
			case held && (wp == 'F' || wp == 'L'):
				h.state.Act("detail:close")
				if wp == 'F' {
					h.state.SetFocus("file")
					h.state.SelectAll()
				} else {
					h.state.FocusAddress()
				}
			default:
				for _, r := range h.frame.Scrolls {
					if r.Path != "@files-detail" {
						continue
					}
					switch wp {
					case 0x26, 0x21:
						h.state.FilesDetailScroll = max(0, h.state.FilesDetailScroll-1)
					case 0x28, 0x22:
						h.state.FilesDetailScroll = min(r.Limit, h.state.FilesDetailScroll+1)
					case 0x24:
						h.state.FilesDetailScroll = 0
					case 0x23:
						h.state.FilesDetailScroll = r.Limit
					}
				}
			}
			h.redraw(hwnd)
			return 0
		}
		if h.state.Window == "Photo" {
			handled := true
			switch wp {
			case 'C':
				if held {
					if lp&(1<<30) == 0 {
						h.requestPhotoCopy()
					}
				} else {
					handled = false
				}
			case 0x25, 0x21:
				h.photoStep(-1)
			case 0x08:
				h.photoExtraAction("photo:gallery")
			case 0x7a:
				h.togglePhotoFullscreen()
			case 0x27, 0x22, 0x20:
				h.photoStep(1)
			case 0x24:
				h.photoStep(-10000)
			case 0x23:
				h.photoStep(10000)
			case 0xbb, 0x6b:
				h.photoCenterZoom(1.25)
			case 0xbd, 0x6d:
				h.photoCenterZoom(.8)
			case 'F':
				h.state.Photo.ToggleActual()
			case 'R':
				if extend {
					h.state.Photo.Rotate(-1)
				} else {
					h.state.Photo.Rotate(1)
				}
			case 'O':
				if held {
					h.photoPicker()
				} else {
					handled = false
				}
			case 0x1b:
				if h.state.Photo.Fullscreen {
					h.togglePhotoFullscreen()
					break
				}
				if !h.state.Photo.Gallery {
					h.photoExtraAction("photo:gallery")
					break
				}
				if h.state.IndependentWindow() {
					pPostMessage.Call(hwnd, 0x0010, 0, 0)
				} else {
					h.state.Window = ""
				}
			default:
				handled = false
			}
			if handled {
				h.redraw(hwnd)
				return 0
			}
		}
		if h.state.Panel == "Windows" && len(h.state.Menu.Items) == 0 {
			switch wp {
			case 0x25, 0x26, 0x27, 0x28:
				delta := 1
				if wp == 0x25 || wp == 0x26 {
					delta = -1
				}
				visible := len(h.state.WindowGroups[h.state.GroupName])
				for _, r := range h.frame.Scrolls {
					if r.Path == "@panel" {
						visible -= r.Limit
						break
					}
				}
				h.state.StepGroupWindow(delta, visible)
				h.redraw(hwnd)
				return 0
			case 0x0d:
				if target, ok := h.state.SelectedGroupWindow(); ok {
					h.activateWindow(target.ActionID())
				} else {
					h.state.Status = "Window changed; choose it again"
				}
				h.redraw(hwnd)
				return 0
			}
		}
		switch {
		case h.state.Panel == "Run" && wp == 0x0d:
			if held && extend {
				h.runAction("run:admin")
			} else {
				h.runAction("run:execute")
			}
		case h.state.Panel == "Run" && wp == 0x09:
			if extend {
				h.runAction("run:complete-back")
			} else {
				h.runAction("run:complete")
			}
		case h.state.Panel == "Run" && wp == 0x26:
			h.runAction("run:up")
		case h.state.Panel == "Run" && wp == 0x28:
			h.runAction("run:down")
		case h.state.Window == "Clipboard" && wp == 0x1b:
			h.clipAction("clip:close")
		case h.state.Window == "Clipboard" && held && wp == 'F':
			h.state.SetFocus("clip")
			h.state.SelectAll()
		case h.state.Window == "Clipboard" && wp == 0x26:
			h.clipAction("clip:up")
		case h.state.Window == "Clipboard" && wp == 0x28:
			h.clipAction("clip:down")
		case h.state.Window == "Clipboard" && wp == 0x0d:
			h.clipAction("clip:paste")
		case h.state.Window == "Capture" && h.state.Capture.Toast && wp == 0x1b:
			h.captureAction("capture:toast-close")
		case h.state.Window == "Capture" && h.state.Capture.Overlay && wp == 0x1b:
			h.captureCancel()
		case h.state.Window == "Capture" && h.state.Capture.Overlay && (wp == 0x0d || held && (wp == 'V' || wp == 'C') && !h.state.Capture.Recording.Mode):
			h.captureAction("capture:confirm")
		case h.state.Window == "Capture" && h.state.Capture.Toast && held && (wp == 'V' || wp == 'C'):
			h.captureAction("capture:copy")
		case h.state.NoteSpace.Active && h.state.NoteSpace.ImageExpanded && wp == 0x1b:
			h.libraryAction("notes:image-close")
		case h.state.Window == "Registry" && held && wp == 'F':
			h.state.SetFocus("registry-search")
			h.state.SelectAll()
		case h.state.Window == "Registry" && held && wp == 'L':
			h.state.Registry.Address = h.state.Registry.Key
			h.state.SetFocus("registry-address")
			h.state.SelectAll()
		case h.state.Window == "Registry" && h.state.Focus == "registry-address" && wp == 0x0d:
			h.registryAction("registry:go")
		case h.state.Window == "Registry" && h.state.Focus == "registry-address" && wp == 0x1b:
			h.state.Registry.Address = h.state.Registry.Key
			h.state.Focus = ""
		case h.state.Window == "Events" && held && wp == 'F':
			h.state.SetFocus("events")
			h.state.SelectAll()
		case h.state.Window == "Devices" && held && wp == 'F':
			h.state.SetFocus("inventory")
			h.state.SelectAll()
		case h.state.Window == "Tasks" && held && wp == 'F':
			if h.state.TaskTab == "Performance" {
				h.state.TaskTab = "Processes"
				h.state.TaskScroll = 0
			}
			h.state.Act("focus:task")
			h.state.SelectAll()
		case h.state.Window == "Tasks" && wp == 0x1b && h.state.TaskSelected != 0:
			h.taskAction("task:close-detail")
		case h.state.Window == "Disk" && held && wp == 'F':
			h.state.SetFocus("disk-search")
			h.state.SelectAll()
		case h.state.Window == "Disk" && wp == 0x1b && h.state.DiskQuery != "":
			h.diskAction("disk:clear")
		case h.state.Window == "Disk" && wp == 0x08 && !h.state.TextFocused():
			h.diskAction("disk:up")
		case h.state.Window == "Archive" && held && wp == 'O':
			h.archiveAction("archive:open")
		case h.state.Window == "Archive" && held && wp == 'F':
			h.state.SetFocus("archive-search")
			h.state.SelectAll()
		case h.state.Window == "Archive" && held && wp == 'A' && !h.state.TextFocused():
			h.state.Archive.SelectAll()
		case h.state.Window == "Archive" && wp == 0x1b && h.state.Archive.ExtractPanel:
			h.archiveAction("archive:cancel")
		case h.state.Window == "Archive" && wp == 0x0d && h.state.Focus == "":
			if selected := h.state.Archive.SelectedPaths(); len(selected) == 1 {
				h.state.Archive.Go(selected[0])
			}
		case wp == 0x1b:
			if h.state.DismissFilesAddressEdit() {
				h.state.Status = ""
				h.redraw(hwnd)
				return 0
			}
			if h.state.IsSearchPanel() && h.state.IndependentDock() && len(h.state.Menu.Items) == 0 {
				h.state.Panel = ""
				h.state.Focus = ""
				h.restoreStartPriorFocus()
				h.redraw(hwnd)
				return 0
			}
			h.state.Explorer.ResetTypeahead()
			if h.state.FolderFindActive() {
				h.stopFolderFind()
			}
			h.state.Panel = ""
			h.state.Focus = ""
			h.state.Status = ""
			h.state.Menu = model.ContextMenu{}
		case !held && !extend && (wp == 0x26 || wp == 0x28) && h.state.FolderFindActive() && (h.state.Focus == "file" || h.state.Focus == "") && len(h.state.Menu.Items) == 0:
			visible := 0
			for _, hit := range h.frame.Hits {
				if strings.HasPrefix(hit.Action, "folderfind:select:") {
					visible++
				}
			}
			delta := 1
			if wp == 0x26 {
				delta = -1
			}
			h.state.StepFolderFind(delta, visible)
		case wp == 0x0d && h.state.FolderFindActive() && (h.state.Focus == "file" || h.state.Focus == "") && len(h.state.Menu.Items) == 0:
			if path, ok := h.state.SelectedFolderFind(); ok {
				for _, hit := range h.frame.Hits {
					if hit.Action == "folderfind:select:"+path {
						if held {
							h.folderFindOpenParent(path)
						} else {
							h.openIndexedPath(path)
						}
						break
					}
				}
			}
		case !held && !extend && (wp == 0x26 || wp == 0x28) && h.state.IsSearchPanel() && h.state.Focus == "search" && len(h.state.Menu.Items) == 0:
			delta := 1
			if wp == 0x26 {
				delta = -1
			}
			h.stepSearchResult(delta)
		case wp == 0x0d:
			if h.state.Focus == "search" && h.state.IsSearchPanel() && len(h.state.Menu.Items) == 0 {
				h.enterSearchResult()
				h.redraw(hwnd)
				return 0
			}
			if h.state.Focus == "" && h.state.Window == "Files" {
				h.openSelected()
			} else if !h.liveFileSubmit() {
				h.state.Enter()
			}
		case wp == 0x08 && !held && h.filesKeyScope() && h.state.Focus == "":
			h.fileNavigation("up")
		case wp == 0x08:
			if held && h.state.TextFocused() {
				h.state.MoveCaret(-1, true, true)
			}
			h.state.Erase()
		case h.state.TextFocused() && (wp == 0x25 || wp == 0x27):
			dir := -1
			if wp == 0x27 {
				dir = 1
			}
			h.state.MoveCaret(dir, held, extend)
		case h.state.TextFocused() && (wp == 0x24 || wp == 0x23):
			h.state.EdgeCaret(wp == 0x23, extend)
		case h.state.TextFocused() && wp == 0x2e:
			if held {
				h.state.MoveCaret(1, true, true)
			}
			h.state.DeleteForward()
		case h.state.TextFocused() && held && wp == 'A':
			h.state.SelectAll()
		case held && !extend && wp == 'O' && h.filesKeyScope() && !h.state.FolderFindActive():
			if lp&(1<<30) == 0 {
				if h.state.PicturesSurface() {
					h.bloomFilesAction("pictures:choose")
				} else {
					h.bloomFilesAction("recent:pick")
				}
			}
		case held && extend && wp == 'C' && h.filesKeyScope() && h.state.Focus == "":
			h.copySelectedPath()
		case h.state.TextFocused() && held && (wp == 'C' || wp == 'X'):
			if q := h.state.SelectedText(); q != "" {
				if err := writeClipboard(hwnd, q); err != nil {
					h.state.Status = err.Error()
				} else if wp == 'X' {
					h.state.ReplaceText("")
				}
			}
		case h.state.TextFocused() && held && wp == 'V':
			if q, err := readClipboard(hwnd); err != nil {
				h.state.Status = err.Error()
			} else {
				h.state.ReplaceText(q)
			}

		case !held && !extend && h.filesKeyScope() && h.state.Explorer.Tab().Current.Path == "" && h.state.Explorer.NamespaceKey() == "" && (wp == 0x21 || wp == 0x22 || wp == 0x24 || wp == 0x23):
			t := h.state.Explorer.Tab()
			for _, r := range h.frame.Scrolls {
				if r.Path != "@files-home" {
					continue
				}
				switch wp {
				case 0x21:
					t.Current.Scroll = max(0, t.Current.Scroll-1)
				case 0x22:
					t.Current.Scroll = min(r.Limit, t.Current.Scroll+1)
				case 0x24:
					t.Current.Scroll = 0
				case 0x23:
					t.Current.Scroll = r.Limit
				}
			}
		case !held && !extend && wp == 0x20 && h.filesKeyScope() && h.state.Focus == "" && !h.state.FolderFindActive():
			if !h.state.Explorer.TypeaheadActive(time.Now()) && lp&(1<<30) == 0 {
				if entry, ok := h.state.Explorer.EntryAt(h.state.Explorer.Tab().Current.Selected); ok && !entry.Dir {
					h.openSelected()
				}
			}
		case !held && !extend && h.filesKeyScope() && h.state.Focus == "" && (wp == 0x26 || wp == 0x28):
			delta := 1
			if wp == 0x26 {
				delta = -1
			}
			h.stepFileKeys(delta, true)
		case !held && !extend && h.filesKeyScope() && h.state.Focus == "" && h.fileGrid() && (wp == 0x25 || wp == 0x27):
			delta := 1
			if wp == 0x25 {
				delta = -1
			}
			h.stepFileKeys(delta, false)
		case !held && !extend && h.filesKeyScope() && h.state.Focus == "" && h.state.Explorer.NamespaceKey() == "" && (wp == 0x21 || wp == 0x22):
			visible, _ := h.fileKeyMetrics()
			if wp == 0x21 {
				visible = -visible
			}
			h.stepFileKeys(visible, false)
		case !held && !extend && h.filesKeyScope() && h.state.Focus == "" && h.state.Explorer.NamespaceKey() == "" && (wp == 0x24 || wp == 0x23):
			visible, cols := h.fileKeyMetrics()
			h.state.Explorer.SelectBoundary(wp == 0x23, visible)
			if h.fileGrid() {
				h.state.Explorer.AlignSelectedGrid(visible, cols)
			}
		case h.filesKeyScope() && (wp == 0x73 || (held && wp == 'L')):
			h.state.FocusAddress()
		case h.filesKeyScope() && (wp == 0x74 || (held && wp == 'R')):
			h.fileNavigation("refresh")

		case held && wp == 0x09 && h.filesKeyScope():
			ex := &h.state.Explorer
			n := len(ex.Tabs)
			delta := 1
			if extend {
				delta = -1
			}
			ex.SelectTab((ex.Active + n + delta) % n)
			h.state.Focus = ""
		case held && wp >= '1' && wp <= '9' && h.filesKeyScope():
			h.state.Explorer.SelectTab(int(wp - '1'))
			h.state.Focus = ""
		case h.filesKeyScope() && (wp == 0x72 || (held && wp == 'F')):
			h.state.SetFocus("file")
			h.state.SelectAll()
		case held && wp == 'K' && h.state.NoteSpace.Active:
			h.focusNotesSearch()
		case held && wp == 'K':
			h.state.Panel = "Search"
			h.state.ResetSearchCursor()
			h.state.SetFocus("search")
		case held && extend && wp == 'T' && h.filesKeyScope():
			if lp&(1<<30) == 0 {
				h.fileTabAction("reopentab")
			}
		case held && extend && wp == 'N' && h.filesKeyScope():
			if lp&(1<<30) == 0 {
				h.newFolderShortcut()
			}
		case held && !extend && (wp == 'T' || wp == 'N') && h.filesKeyScope():
			if lp&(1<<30) == 0 {
				h.fileTabAction("newtab")
			}
		case held && !extend && wp == 'W' && h.filesKeyScope():
			if lp&(1<<30) == 0 {
				h.fileTabAction("untab:" + strconv.Itoa(h.state.Explorer.Active))
			}
		case held && wp == 'A' && h.state.Focus == "" && h.state.Window == "Files":
			if h.state.Explorer.NamespaceKey() == "" {
				h.state.Explorer.SelectAllPaths()
			}
		case held && wp == 'C' && h.state.Focus == "" && h.state.Window == "Files":
			h.fileAction("copy")
		case held && wp == 'X' && h.state.Focus == "" && h.state.Window == "Files":
			h.fileAction("cut")
		case held && wp == 'V' && h.state.Focus == "" && h.state.Window == "Files":
			h.fileAction("paste")
		case held && !extend && wp == 'Z' && h.state.Focus == "" && h.filesKeyScope():
			if lp&(1<<30) != 0 {
				return 0
			}
			if !h.namespaceAction("fileop:undo") && !h.liveFileAction("fileop:undo") {
				h.state.Act("fileop:undo")
			}
		case held && !extend && wp == 'Y' && h.state.Focus == "" && h.filesKeyScope():
			if lp&(1<<30) == 0 && !h.namespaceAction("fileop:redo") {
				h.liveFileAction("fileop:redo")
			}
		case wp == 0x71 && h.state.Focus == "" && h.state.Window == "Files":
			if !h.namespaceAction("fileop:rename") && !h.liveFileAction("fileop:rename") {
				h.state.Act("fileop:rename")
			}
		case wp == 0x2e && h.state.Focus == "" && h.state.Window == "Files":
			if !h.namespaceAction("fileop:delete") && !h.liveFileAction("fileop:delete") {
				h.state.Act("fileop:delete")
			}
		default:
			r, _, _ := pDef.Call(hwnd, uintptr(msg), wp, lp)
			return r
		}
		h.redraw(hwnd)
		return 0
	case 0x0102:
		if h.compactFilesDetail() {
			return 0
		}
		u := uint16(wp)
		if u >= 0xd800 && u <= 0xdbff {
			h.high = u
			return 0
		}
		var ch rune
		if u >= 0xdc00 && u <= 0xdfff && h.high != 0 {
			ch = utf16.DecodeRune(rune(h.high), rune(u))
		} else {
			ch = rune(u)
		}
		h.high = 0
		if h.filesKeyScope() && h.state.Focus == "" && !h.state.FolderFindActive() {
			visible, cols := h.fileKeyMetrics()
			h.state.Explorer.Typeahead(ch, time.Now(), visible)
			if h.fileGrid() {
				h.state.Explorer.AlignSelectedGrid(visible, cols)
			}
		} else {
			h.state.Input(ch)
		}
		h.redraw(hwnd)
		return 0
	case recentRefreshMessage:
		h.applyRecent()
		return 0
	case 0x803c:
		h.folderFindProgress()
		h.redraw(hwnd)
		return 0
	case 0x803d:
		h.finishFolderFind()
		h.redraw(hwnd)
		return 0
	case checksumDoneMessage:
		h.finishFileChecksum()
		h.redraw(hwnd)
		return 0
	case 0x8060:
		h.finishPackageLaunch()
		h.redraw(hwnd)
		return 0
	case 0x805d:
		h.finishWallpaper()
		h.redraw(hwnd)
		return 0
	case 0x805b:
		h.recordProgress()
		return 0
	case 0x805c:
		h.finishRecording()
		return 0
	case 0x8059:
		if h.state.TaskBoot.Loading {
			h.state.TaskBoot.Progress = int(h.taskBootProgress.Load())
		}
		h.redraw(hwnd)
		return 0
	case 0x805a:
		h.finishBootHistory()
		h.redraw(hwnd)
		return 0
	case 0x8057:
		if p := h.registryProgress.Load(); p != nil && h.state.Registry.Loading && p.Key == h.state.Registry.Key {
			h.state.Registry.Progress = p.Count
		}
		h.redraw(hwnd)
		return 0
	case 0x8058:
		h.finishRegistryJob()
		h.redraw(hwnd)
		return 0
	case 0x8055:
		if p := h.eventProgress.Load(); p != nil && h.state.EventLog.Loading && p.Key == h.state.EventLog.Channel {
			h.state.EventLog.Progress = p.Count
		}
		h.redraw(hwnd)
		return 0
	case 0x8056:
		h.finishEventJob()
		h.redraw(hwnd)
		return 0
	case 0x8054:
		h.state.Inventory.Progress = int(h.inventoryProgress.Load())
		h.redraw(hwnd)
		return 0
	case 0x8053:
		h.finishDeviceInventory()
		h.redraw(hwnd)
		return 0
	case 0x8052:
		h.finishJumpList()
		h.redraw(hwnd)
		return 0
	case 0x8051:
		h.finishWorkspaces()
		h.redraw(hwnd)
		return 0
	case 0x8050:
		h.receiveContentProgress()
		h.redraw(hwnd)
		return 0
	case 0x803b:
		h.finishIndexQuery()
		h.redraw(hwnd)
		return 0
	case 0x803a:
		h.receiveIndexProgress()
		h.redraw(hwnd)
		return 0
	case 0x8039:
		h.receiveTypeIcons()
		h.redraw(hwnd)
		return 0
	case 0x8038:
		h.finishInstalledApps()
		h.redraw(hwnd)
		return 0
	case 0x8037:
		h.finishAppIcons()
		h.redraw(hwnd)
		return 0
	case 0x8036:
		h.finishWindowDiscovery()
		h.redraw(hwnd)
		return 0
	case 0x8035:
		h.updateLiveFileJob(uint64(wp))
		h.redraw(hwnd)
		return 0
	case 0x8034:
		h.finishAccessibility()
		h.redraw(hwnd)
		return 0
	case 0x8033:
		h.finishNotificationWatch()
		h.redraw(hwnd)
		return 0
	case 0x8032:
		h.notificationChanged(uint64(wp))
		return 0
	case 0x8031:
		h.finishNotifications()
		h.redraw(hwnd)
		return 0
	case 0x802f:
		h.finishRecycleRestore()
		h.redraw(hwnd)
		return 0
	case 0x802e:
		h.finishNamespace()
		h.redraw(hwnd)
		return 0
	case 0x802d:
		h.finishLiveFile()
		h.redraw(hwnd)
		return 0
	case 0x802c:
		h.finishMedia()
		h.redraw(hwnd)
		return 0
	case 0x802b:
		h.finishRadios()
		h.redraw(hwnd)
		return 0
	case 0x802a:
		h.finishVPN()
		h.redraw(hwnd)
		return 0
	case 0x8029:
		h.finishPowerMode()
		h.redraw(hwnd)
		return 0
	case 0x8028:
		h.finishAudioSwitch()
		h.redraw(hwnd)
		return 0
	case 0x8027:
		h.finishWiFiChange()
		h.redraw(hwnd)
		return 0
	case 0x8026:
		h.receiveThumbnails()
		h.redraw(hwnd)
		return 0
	case 0x8025:
		h.finishPack()
		h.redraw(hwnd)
		return 0
	case archiveDragMessage:
		h.finishArchiveExport()
		h.redraw(hwnd)
		return 0
	case 0x8024:
		h.archiveFinish()
		h.redraw(hwnd)
		return 0
	case 0x8047:
		if lp == 0x0a {
			h.beginTileDrag(wp)
		} else if lp == 0x0b {
			h.finishTileDrag(wp)
		}
		return 0
	case 0x8046:
		h.finishClipLoad()
		h.redraw(hwnd)
		return 0
	case 0x8045:
		h.finishPhotoThumb()
		h.redraw(hwnd)
		return 0
	case 0x8023:
		h.finishPhoto()
		h.redraw(hwnd)
		return 0
	case 0x8022:
		h.finishAudioDetails()
		h.redraw(hwnd)
		return 0
	case 0x8021:
		h.finishDrives()
		h.redraw(hwnd)
		return 0
	case 0x8020:
		h.finishShortcutIdentities()
		h.redraw(hwnd)
		return 0
	case 0x8019:
		h.finishDiskScan()
		h.redraw(hwnd)
		return 0
	case 0x8018:
		h.finishIndex()
		h.redraw(hwnd)
		return 0
	case 0x8017:
		h.applyTasks()
		h.redraw(hwnd)
		return 0
	case 0x8016:
		h.finishImport()
		h.redraw(hwnd)
		return 0
	case 0x8014:
		h.applyBluetooth()
		h.redraw(hwnd)
		return 0
	case 0x8015:
		h.applyBrightness()
		h.redraw(hwnd)
		return 0
	case 0x8072:
		h.finishEjectInventory()
		h.redraw(hwnd)
		return 0
	case 0x8099:
		h.finishLegacyTray()
		h.redraw(hwnd)
		return 0
	case 0x8076: // minimize start/end; coalesced caption settling scan
		h.hideMinimizedCaptionStubs()
		h.scheduleWindowRefresh(120)
		return 0
	case 0x8075:
		h.finishPhotoFolder()
		h.redraw(hwnd)
		return 0
	case 0x8074:
		h.finishPhotoCopy()
		h.redraw(hwnd)
		return 0
	case 0x8073:
		h.finishDeviceEject()
		h.redraw(hwnd)
		return 0
	case 0x8071:
		h.finishRunCompletion()
		h.redraw(hwnd)
		return 0
	case 0x8070: // actual foreground WinEvent; ignore stale delivery
		h.rememberSwitcherForeground(wp, false)
		h.scheduleWindowRefresh(120)
		return 0
	case 0x8013:
		h.scheduleWindowRefresh(120)
		return 0
	case 0x8043:
		h.finishDesktopShortcutRecycle()
		h.redraw(hwnd)
		return 0
	case 0x8042:
		h.finishDesktopFiles()
		h.redraw(hwnd)
		return 0
	case 0x8012:
		h.receiveListings()
		h.redraw(hwnd)
		return 0
	case 0x8011:
		h.applyWiFi()
		h.redraw(hwnd)
		return 0
	case 0x0113:
		if wp == minimizedCaptionTimer {
			h.tickMinimizedCaptionStubs()
			return 0
		}
		if wp == noteBodyWheelTimer {
			h.tickNoteBodyWheel()
			return 0
		}
		if wp == pixelScrollTimer {
			h.tickPixelScroll()
			return 0
		}
		if wp == noteFindTimer {
			h.noteFindTick()
			return 0
		}
		if wp == touchpadRuntimeTimer {
			h.tickDockTouchpad()
			return 0
		}
		if wp == 25 {
			h.tickPanelScrollIndicator()
			return 0
		}
		if wp == 23 {
			h.tickSwitchFocus()
			return 0
		}
		if wp == 24 {
			h.tickStatusToast()
			return 0
		}
		if wp == 22 {
			h.tickMediaIndicator()
			return 0
		}
		if wp == 21 {
			h.tickCaptureToast()
			return 0
		}
		if wp == 20 {
			h.tickDockAutoHide()
			return 0
		}
		if wp == 19 {
			h.noteLoadTick()
			return 0
		}
		if wp == 18 {
			h.tickGIF()
			return 0
		}
		if wp == 17 {
			h.tickTileDrag()
			return 0
		}
		if wp == 16 {
			h.verifyTiling()
			return 0
		}
		if wp == 14 {
			v := &h.state.Capture
			if v.Countdown > 1 {
				v.Countdown--
				h.redraw(hwnd)
			} else {
				h.captureCommit()
			}
			return 0
		}
		if wp == 13 {
			if h.state.Window == "Photo" && h.state.Photo.Slideshow {
				if h.state.Photo.Index+1 >= len(h.state.Photo.Album) {
					h.state.Photo.Slideshow = false
					pKillTimer.Call(hwnd, 13)
				} else {
					h.photoStep(1)
				}
				h.redraw(hwnd)
			} else {
				pKillTimer.Call(hwnd, 13)
			}
			return 0
		}
		if wp == 12 {
			h.librarySave()
			h.redraw(hwnd)
			return 0
		}
		if wp == 11 {
			if h.applyLiveVolume(false) {
				h.redraw(hwnd)
			}
			return 0
		}
		if wp == 10 {
			h.indexQueryTick()
			return 0
		}
		if wp == 9 {
			h.refreshChangedNotifications()
			return 0
		}
		if wp == 8 {
			h.pollNotificationConsent()
			h.redraw(hwnd)
			return 0
		}
		if wp == 7 {
			h.performCapture()
			return 0
		}
		if wp == 6 {
			if h.state.Panel == "Audio" {
				h.requestAudioDetails()
			} else {
				pKillTimer.Call(hwnd, 6)
			}
			return 0
		}
		if wp == 5 {
			if h.filesFull != nil {
				h.checkFilesFullscreen(false)
			}
			if h.state.IndependentDesktop() {
				if err := h.alignOverlayDesktop(); err != nil {
					pPostMessage.Call(hwnd, 0x0010, 0, 0)
					return 0
				}
				h.requestDesktopFiles(false)
			}
			h.brutalTick()
			h.syncQuickConnectivity(true)
			if h.state.OverlayBrutal && h.state.IndependentDock() && h.state.BrutalActive {
				h.requestBrightness(nil)
			}
			h.watchPreferences()
			h.watchLegacyTray()
			h.ensureDockAutoHide()
			h.recentTick()
			return 0
		}
		if wp == 4 {
			if h.state.Window == "Tasks" {
				h.requestTasks()
			} else {
				pKillTimer.Call(hwnd, 4)
			}
			return 0
		}
		if wp == 3 {
			h.motionTick = true
			h.advanceAnimation()
			h.redraw(hwnd)
			h.motionTick = false
			return 0
		}
		if wp == 2 {
			pKillTimer.Call(hwnd, 2)
			h.windowRefreshTimer = false
			h.refreshWindows()
			h.redraw(hwnd)
			return 0
		}
		if h.smoke != nil {
			h.smokeTick()
			return 0
		}
		h.state.UpdateNow(time.Now())
		h.verifyTrayRecovery(false)
		if (h.state.Panel == "Quick" || h.state.Panel == "Accessibility") && time.Since(h.accessLast) > 8*time.Second && !h.state.Devices.Accessibility.Busy {
			h.requestAccessibility("")
		}
		if h.state.Panel == "Quick" && time.Since(h.mediaLastRead) > 2*time.Second && !h.state.Devices.Media.Busy && !(h.slider.Active && h.slider.Prefix == "media:seek:") {
			h.requestMedia("")
		}
		if (h.state.Panel == "Quick" || h.state.Panel == "Wi-Fi" || h.state.Panel == "Bluetooth" || h.state.Window == "Studio") && time.Since(h.radioLastRead) > 8*time.Second && !h.state.Devices.Radios.Busy {
			h.requestRadios(0, false)
		}
		h.refreshDevice()
		h.refreshWindows()
		h.redraw(hwnd)
		return 0
	}
	r, _, _ := pDef.Call(hwnd, uintptr(msg), wp, lp)
	return r
}

type minMaxInfo struct{ Reserved, MaxSize, MaxPosition, MinTrackSize, MaxTrackSize point }

// Shared explicit click and keyboard-menu action path.
func (h *host) dispatchSurfaceAction(hwnd uintptr, a string) {
	if a == "" {
		h.state.SetDesktopSelection(nil)
		h.state.Panel = ""
		h.state.Focus = ""
	} else {
		if p, ok := strings.CutPrefix(a, "indexedfile:"); ok {
			h.openIndexedPath(p)
		} else if p, ok := strings.CutPrefix(a, "searchfile:"); ok {
			h.openPath(p)
		} else if a == "open-selected" {
			h.openSelected()
		} else if !h.systemAction(a) && !h.appAction(a) {
			h.state.Act(a)
			if a == "app:Registry Editor" {
				h.requestRegistry()
			}
			if a == "app:Event Viewer" {
				h.requestEvents()
			}
			if a == "app:Device Manager" {
				h.requestDeviceInventory()
			}
			if a == "app:Task Manager" {
				h.requestTasks()
				pSetTimer.Call(hwnd, 4, 2000, 0)
			}
			if a == "panel:Quick" || a == "panel:Accessibility" {
				h.requestAccessibility("")
			}
			if a == "panel:Quick" {
				h.requestMedia("")
				h.requestPowerMode("")
			}
			if a == "panel:Quick" || a == "panel:Wi-Fi" || a == "panel:Bluetooth" {
				h.requestRadios(0, false)
			}
			if a == "panel:Wi-Fi" && h.state.Panel == "Wi-Fi" {
				h.refreshWiFi()
			}
			if a == "panel:Bluetooth" && h.state.Panel == "Bluetooth" {
				h.requestBluetooth()
			}
			if a == "panel:VPN" && h.state.Panel == "VPN" {
				h.requestVPN("", "")
			}
			if a == "panel:Battery saver" && h.state.Panel == "Battery saver" {
				h.requestPowerMode("")
			}
			if a == "panel:Audio" && h.state.Panel == "Audio" {
				h.requestAudioDetails()
				pSetTimer.Call(hwnd, 6, 2000, 0)
			}
			if a == "panel:Quick" && h.state.Panel == "Quick" {
				h.requestBrightness(nil)
			}
			if a == "theme" || a == "motion" || a == "dock-autohide" || strings.HasPrefix(a, "tone:") || strings.HasPrefix(a, "accent:") || strings.HasPrefix(a, "pin:") || strings.HasPrefix(a, "dockpin:") || strings.HasPrefix(a, "quick-toggle:") || strings.HasPrefix(a, "quick-move:") || a == "sidebar:toggle" || a == "tabs:expand" || a == "tabs:collapse" {
				if a != "sidebar:toggle" && a != "tabs:expand" && a != "tabs:collapse" {
					h.refreshWindows()
				}
				h.savePreferences(a)
			}
		}
	}
	h.startAnimation(a)
	h.redraw(hwnd)
}
