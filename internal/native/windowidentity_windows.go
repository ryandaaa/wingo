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

var pGetClassName = user32.NewProc("GetClassNameW")
var pIsRealWindow = user32.NewProc("IsWindow")
var pIsZoomed = user32.NewProc("IsZoomed")
var pDwmCloaked = windows.NewLazySystemDLL("dwmapi.dll").NewProc("DwmGetWindowAttribute")

type windowProcessIdentity struct {
	Started uint64
	Path    string
}

func processWindowIdentity(pid uint32) windowProcessIdentity {
	if pid == 0 {
		return windowProcessIdentity{}
	}
	process, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return windowProcessIdentity{}
	}
	defer windows.CloseHandle(process)
	var creation, exit, kernel, user windows.Filetime
	if windows.GetProcessTimes(process, &creation, &exit, &kernel, &user) != nil {
		return windowProcessIdentity{}
	}
	buf := make([]uint16, 1024)
	n := uint32(len(buf))
	if err := windows.QueryFullProcessImageName(process, 0, &buf[0], &n); err != nil {
		if err != windows.ERROR_INSUFFICIENT_BUFFER {
			return windowProcessIdentity{}
		}
		buf = make([]uint16, 32768)
		n = uint32(len(buf))
		if windows.QueryFullProcessImageName(process, 0, &buf[0], &n) != nil {
			return windowProcessIdentity{}
		}
	}
	if n == 0 || int(n) > len(buf) {
		return windowProcessIdentity{}
	}
	return windowProcessIdentity{Started: uint64(creation.HighDateTime)<<32 | uint64(creation.LowDateTime), Path: windows.UTF16ToString(buf[:n])}
}
func windowClass(hwnd uintptr) string {
	var buf [256]uint16
	n, _, _ := pGetClassName.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if n == 0 || n >= uintptr(len(buf)) {
		return ""
	}
	return windows.UTF16ToString(buf[:n])
}
func windowTitle(hwnd uintptr) string {
	n, _, _ := pGetWindowTextLen.Call(hwnd)
	if n == 0 || n > 4096 {
		return ""
	}
	buf := make([]uint16, n+1)
	got, _, _ := pGetWindowText.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), n+1)
	if got == 0 || got > n {
		return ""
	}
	return windows.UTF16ToString(buf[:got])
}
func windowCloaked(hwnd uintptr) bool {
	if pDwmCloaked.Find() != nil {
		return false
	}
	var value uint32
	hr, _, _ := pDwmCloaked.Call(hwnd, 14, uintptr(unsafe.Pointer(&value)), 4)
	return !failed(hr) && value != 0
}
func windowCandidate(hwnd uintptr) bool {
	if hwnd == 0 {
		return false
	}
	exists, _, _ := pIsRealWindow.Call(hwnd)
	visible, _, _ := pVisible.Call(hwnd)
	if exists == 0 || visible == 0 || windowCloaked(hwnd) {
		return false
	}
	owner, _, _ := pGetWindow.Call(hwnd, 4)
	ex, _, _ := pGetWindowLong.Call(hwnd, ^uintptr(19))
	return owner == 0 && ex&0x80 == 0
}
func readWindowIdentity(hwnd uintptr, cache map[uint32]windowProcessIdentity) model.WindowIdentity {
	if !windowCandidate(hwnd) {
		return model.WindowIdentity{}
	}
	var pid uint32
	tid, _, _ := pWindowPID.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	if tid == 0 || pid == 0 {
		return model.WindowIdentity{}
	}
	proc, ok := cache[pid]
	if !ok {
		proc = processWindowIdentity(pid)
		if cache != nil {
			cache[pid] = proc
		}
	}
	return model.WindowIdentity{PID: pid, TID: uint32(tid), ProcessStarted: proc.Started, Class: windowClass(hwnd), Path: proc.Path}
}

// Lookup the exact token displayed by the clicked row and then re-read the
// current OS identity and title. This refuses stale handles, changed title,
// hidden/cloaked windows and other desktops rather than guessing.
func (h *host) validatedWindow(raw string) (windowApp, bool) {
	id, token, ok := model.ParseWindowActionTarget(raw)
	if !ok || uintptr(id) == h.hwnd {
		return windowApp{}, false
	}
	for _, w := range h.actionWindows() {
		if uint64(w.Handle) != id || w.Token != token {
			continue
		}
		live := readWindowIdentity(w.Handle, nil)
		if !w.Identity.Equal(live) || live.Token(id, windowTitle(w.Handle)) != token {
			return windowApp{}, false
		}
		return w, true
	}
	return windowApp{}, false
}
func (h *host) staleWindowStatus() {
	h.state.Status = "Window changed or closed; select it again"
	h.refreshWindows()
}
func (h *host) requestWindowChange(action, raw string) bool {
	w, ok := h.validatedWindow(raw)
	if !ok {
		h.staleWindowStatus()
		return true
	}
	style, _, _ := pGetWindowLong.Call(w.Handle, ^uintptr(15))
	switch action {
	case "minimize":
		if style&0x00020000 == 0 {
			h.state.Status = "This window cannot be minimized"
			return true
		}
		if v, _, _ := pShowAsync.Call(w.Handle, 6); v == 0 {
			h.state.Status = "Windows refused to minimize"
			return true
		}
	case "restore":
		if v, _, _ := pShowAsync.Call(w.Handle, 9); v == 0 {
			h.state.Status = "Windows refused to restore"
			return true
		}
	case "maximize":
		if style&0x00010000 == 0 {
			h.state.Status = "This window cannot be maximized"
			return true
		}
		if v, _, _ := pShowAsync.Call(w.Handle, 3); v == 0 {
			h.state.Status = "Windows refused to maximize"
			return true
		}
	case "pin-top", "unpin-top":
		if style&0x00C00000 == 0 || !sameCloseClass(w.Identity.Class) || !sameSession(w.Identity.PID) || !ordinaryCloseProcess(w.Identity) ||
			!w.Identity.Equal(readWindowIdentity(w.Handle, nil)) || applicationDialogOpen(w, 0) {
			h.state.Status = "Always on top unavailable for this window"
			return true
		}
		if !setWindowTopmost(w.Handle, action == "pin-top") {
			h.state.Status = "Windows refused to change always on top"
			return true
		}
		h.state.Status = "Always on top requested"
		h.state.Panel = ""
		h.state.Focus = ""
		h.scheduleWindowRefresh(120)
		return true
	case "close":
		// Only explicitly selected normal application windows; never kill
		// a process or send a close to a system shell surface.
		if style&0x00C00000 == 0 || !sameCloseClass(w.Identity.Class) || !sameSession(w.Identity.PID) || !ordinaryCloseProcess(w.Identity) {
			h.state.Status = "This window is not a normal application window"
			return true
		}
		title, _ := windows.UTF16PtrFromString("Close this window?")
		text, _ := windows.UTF16PtrFromString("Send a normal Windows close request to:\n\n" + w.Title + "\n\nThe application may ask you to save. WinGo never terminates the process.")
		v, _, _ := pNoteMessage.Call(h.hwnd, uintptr(unsafe.Pointer(text)), uintptr(unsafe.Pointer(title)), 0x134)
		runtime.KeepAlive(title)
		runtime.KeepAlive(text)
		if v != 6 {
			return true
		}
		w, ok = h.validatedWindow(raw)
		if !ok || !sameCloseClass(w.Identity.Class) || !sameSession(w.Identity.PID) || !ordinaryCloseProcess(w.Identity) {
			h.staleWindowStatus()
			return true
		}
		if v, _, _ := pPostMessage.Call(w.Handle, 0x0010, 0, 0); v == 0 {
			h.state.Status = "Windows refused the close request"
			return true
		}
	default:
		return false
	}
	h.state.Status = fmt.Sprintf("Window %s requested", action)
	h.state.Panel = ""
	h.state.Focus = ""
	// Actual subsequent observation updates the icon/state; no optimistic
	// mutation of grouped window snapshots.
	h.scheduleWindowRefresh(120)
	return true
}

// A keyboard close is routed only to the exact foreground window known to
// the current discovery snapshot, never to an arbitrary MRU or grouped app.
// The existing close confirmation revalidates that identity and never kills.
func foregroundCloseTarget(fg, own uintptr, windows []windowApp) (string, bool) {
	if fg == 0 || fg == own {
		return "", false
	}
	for _, w := range windows {
		if w.Handle != fg || !w.Identity.Valid() || w.Title == "" || !sameCloseClass(w.Identity.Class) || w.Minimized {
			continue
		}
		token := w.Identity.Token(uint64(w.Handle), w.Title)
		if token == "" || w.Token != token {
			return "", false
		}
		return model.WindowActionTarget(uint64(fg), token), true
	}
	return "", false
}
func sameCloseClass(class string) bool {
	switch strings.ToLower(class) {
	case "shell_traywnd", "shell_secondarytraywnd", "progman", "workerw", "#32768", "desktopwindowxamlsource":
		return false
	}
	return class != ""
}
func (h *host) requestForegroundClose() {
	if h.smoke != nil || !h.state.IndependentDock() {
		return
	}
	fg, _, _ := pForeground.Call()
	raw, ok := foregroundCloseTarget(fg, h.hwnd, h.actionWindows())
	if !ok {
		h.state.Status = "No verified foreground application window"
		h.refreshWindows()
		return
	}
	// Require the exact live window and same ordinary user before showing
	// the normal close confirmation. An inaccessible/elevated process is
	// intentionally left to Windows rather than a bypass.
	w, ok := h.validatedWindow(raw)
	if !ok || !sameSession(w.Identity.PID) || !sameCloseClass(w.Identity.Class) || !ordinaryCloseProcess(w.Identity) {
		h.staleWindowStatus()
		return
	}
	if now, _, _ := pForeground.Call(); now != fg {
		h.staleWindowStatus()
		return
	}
	h.requestWindowChange("close", raw)
}
func ordinaryCloseProcess(id model.WindowIdentity) bool {
	h, e := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, id.PID)
	if e != nil {
		return false
	}
	defer windows.CloseHandle(h)
	var token windows.Token
	if windows.OpenProcessToken(h, windows.TOKEN_QUERY, &token) != nil {
		return false
	}
	defer token.Close()
	owner, e := token.GetTokenUser()
	self, se := windows.GetCurrentProcessToken().GetTokenUser()
	var c, x, k, u windows.Filetime
	return e == nil && se == nil && !token.IsElevated() && windows.EqualSid(owner.User.Sid, self.User.Sid) && windows.GetProcessTimes(h, &c, &x, &k, &u) == nil && uint64(c.HighDateTime)<<32|uint64(c.LowDateTime) == id.ProcessStarted
}
