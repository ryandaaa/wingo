//go:build windows

package native

import (
	"golang.org/x/sys/windows"
	"unsafe"
)

var (
	pNotifyIcon            = shell32.NewProc("Shell_NotifyIconW")
	pCreateMenu            = user32.NewProc("CreatePopupMenu")
	pAppendMenu            = user32.NewProc("AppendMenuW")
	pTrackMenu             = user32.NewProc("TrackPopupMenu")
	pDestroyMenu           = user32.NewProc("DestroyMenu")
	pCursorPoint           = user32.NewProc("GetCursorPos")
	pRegisterWindowMessage = user32.NewProc("RegisterWindowMessageW")
)

const trayCallback = 0x8030

type notifyIconData struct {
	Size                uint32
	Hwnd                uintptr
	ID, Flags, Callback uint32
	Icon                uintptr
	Tip                 [128]uint16
	State, StateMask    uint32
	Info                [256]uint16
	Version             uint32
	InfoTitle           [64]uint16
	InfoFlags           uint32
	GUID                windows.GUID
	BalloonIcon         uintptr
}

func (h *host) addTray() {
	if !h.state.IndependentDock() || h.hwnd == 0 || h.trayIcon == 0 {
		return
	}
	tip, _ := windows.UTF16FromString("WinGo Bloom")
	n := notifyIconData{Size: uint32(unsafe.Sizeof(notifyIconData{})), Hwnd: h.hwnd, ID: 1, Flags: 1 | 2 | 4, Callback: trayCallback, Icon: h.trayIcon}
	copy(n.Tip[:], tip)
	if r, _, _ := pNotifyIcon.Call(0, uintptr(unsafe.Pointer(&n))); r != 0 {
		h.trayRegistered = true
	}
}
func (h *host) removeTray() {
	if !h.trayRegistered {
		return
	}
	n := notifyIconData{Size: uint32(unsafe.Sizeof(notifyIconData{})), Hwnd: h.hwnd, ID: 1}
	pNotifyIcon.Call(2, uintptr(unsafe.Pointer(&n)))
	h.trayRegistered = false
}
func (h *host) initTray(icon uintptr) {
	h.trayIcon = icon
	name, _ := windows.UTF16PtrFromString("TaskbarCreated")
	if v, _, _ := pRegisterWindowMessage.Call(uintptr(unsafe.Pointer(name))); v != 0 {
		h.trayRestartMessage = uint32(v)
	}
	h.addTray()
}

// Left-click the real Explorer tray icon to open or dismiss Start. This
// callback never recreates a floating bar or overrides the stock taskbar.
func (h *host) toggleDock() {
	if h.state.OverlayBrutal {
		h.state.Status = "Temporary shell: use Start or Return to Windows"
		h.redraw(h.hwnd)
		return
	}
	h.openTrayPanel("panel:Start")
}

func (h *host) openTrayPanel(action string) {
	// TrackPopupMenu already runs in response to an explicit tray gesture.
	// Keep all native actions behind their established handlers and use the
	// same state/focus path as ordinary panel activation.
	h.state.Menu.Items = nil
	if !h.systemAction(action) && !h.appAction(action) {
		h.state.Act(action)
	}
	if action == "panel:Quick" && h.state.Panel == "Quick" && h.smoke == nil {
		h.requestAccessibility("")
		h.requestMedia("")
		h.requestPowerMode("")
		h.requestRadios(0, false)
		h.requestBrightness(nil)
	}
	h.startAnimation(action)
	h.redraw(h.hwnd)
	if h.state.IsSearchPanel() && h.smoke == nil {
		h.focusStartPopup()
	} else if h.state.Panel != "" && h.smoke == nil {
		pSetForeground.Call(h.hwnd)
	} else if action == "panel:Start" && h.smoke == nil {
		h.restoreStartPriorFocus()
	}
}

func (h *host) trayMenu() {
	menu, _, _ := pCreateMenu.Call()
	if menu == 0 {
		return
	}
	defer pDestroyMenu.Call(menu)
	appendItem := func(id uintptr, t string) {
		v, _ := windows.UTF16PtrFromString(t)
		pAppendMenu.Call(menu, 0, id, uintptr(unsafe.Pointer(v)))
	}
	appendItem(1, "Start")
	appendItem(2, "Open Studio")
	appendItem(3, "Open Files")
	pAppendMenu.Call(menu, 0x800, 0, 0)
	appendItem(5, "Quick settings")
	appendItem(6, "Notifications")
	appendItem(7, "Run command")
	appendItem(8, "Keyboard shortcuts")
	appendItem(9, "Automatic tiling")
	appendItem(10, "Workspaces")
	pAppendMenu.Call(menu, 0x800, 0, 0)
	appendItem(4, "Return to Windows")
	var p point
	if r, _, _ := pCursorPoint.Call(uintptr(unsafe.Pointer(&p))); r == 0 {
		return
	}
	pSetForeground.Call(h.hwnd)
	cmd, _, _ := pTrackMenu.Call(menu, 0x0100|0x0002, uintptr(int64(p.X)), uintptr(int64(p.Y)), 0, h.hwnd, 0)
	switch cmd {
	case 1:
		h.toggleDock()
	case 2:
		h.launchSurface("studio", "")
	case 3:
		h.launchSurface("files", "")
	case 4:
		h.systemAction("shell:return")
	case 5:
		h.openTrayPanel("panel:Quick")
	case 6:
		h.openTrayPanel("panel:Inbox")
	case 7:
		h.openTrayPanel("run:panel")
	case 8:
		h.openTrayPanel("shortcut:panel")
	case 9:
		h.openTrayPanel("tile:panel")
	case 10:
		h.openTrayPanel("workspace:panel")
	}
	pPostMessage.Call(h.hwnd, 0, 0, 0)
}

// Verify only our own Shell_NotifyIcon registration. Re-add it after
// Explorer restarts. The normal overlay closes its own surfaces if access
// cannot be re-established, rather than exposing a surprise fallback dock.
// The temporary Brutal shell retains its independent guardian recovery.
func (h *host) verifyTrayRecovery(restarted bool) {
	if !h.state.IndependentDock() || (h.state.OverlayMulti && !h.state.OverlayPrimary) || h.smoke != nil || h.hwnd == 0 {
		return
	}
	if restarted {
		h.trayRegistered = false
	}
	if h.trayRegistered {
		tip, _ := windows.UTF16FromString("WinGo Bloom")
		n := notifyIconData{Size: uint32(unsafe.Sizeof(notifyIconData{})), Hwnd: h.hwnd, ID: 1, Flags: 4}
		copy(n.Tip[:], tip)
		if r, _, _ := pNotifyIcon.Call(1, uintptr(unsafe.Pointer(&n))); r == 0 {
			h.trayRegistered = false
		}
	}
	if !h.trayRegistered {
		h.addTray()
	}
	if !h.trayRegistered && !h.state.OverlayBrutal {
		pPostMessage.Call(h.hwnd, 0x0010, 0, 0)
	}
}
