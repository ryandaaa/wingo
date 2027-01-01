//go:build windows

package native

import (
	"image"
	"path/filepath"
	"runtime"
	"unsafe"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
)

var trayCopyIconProc = user32.NewProc("CopyIcon")

// New dormant protocol adapter. This is not a Shell_TrayWnd, does not accept
// WM_COPYDATA itself, and is not registered by any running host.
func newWindowsTrayAdapter() *trayAdapter {
	return &trayAdapter{probe: probeWindowsTrayOwner, copyIcon: copyWindowsTrayBitmap}
}

func trayTokenDWORD(token windows.Token, class uint32) (uint32, bool) {
	var v, n uint32
	err := windows.GetTokenInformation(token, class, (*byte)(unsafe.Pointer(&v)), 4, &n)
	return v, err == nil && n == 4
}

// Fail closed: medium integrity, non-elevated, no UIAccess; a standard
// interactive desktop process only. Never relax UIPI or adjust a token.
func ordinaryTrayToken(token windows.Token) bool {
	if v, ok := trayTokenDWORD(token, windows.TokenElevation); !ok || v != 0 {
		return false
	}
	if v, ok := trayTokenDWORD(token, windows.TokenUIAccess); !ok || v != 0 {
		return false
	}
	if v, ok := trayTokenDWORD(token, 29 /* TokenIsAppContainer */); !ok || v != 0 {
		return false
	}
	var n uint32
	err := windows.GetTokenInformation(token, windows.TokenIntegrityLevel, nil, 0, &n)
	if err != windows.ERROR_INSUFFICIENT_BUFFER || n < uint32(unsafe.Sizeof(windows.Tokenmandatorylabel{})) || n > 1024 {
		return false
	}
	buf := make([]byte, n)
	if windows.GetTokenInformation(token, windows.TokenIntegrityLevel, &buf[0], n, &n) != nil {
		return false
	}
	label := (*windows.Tokenmandatorylabel)(unsafe.Pointer(&buf[0]))
	// The OS fills the SID pointer in this buffer; compare its full integrity SID.
	sid := label.Label.Sid
	ok := sid != nil && sid.IsValid() && sid.String() == "S-1-16-8192"
	runtime.KeepAlive(buf)
	return ok
}

// This probes an OS-owned, live window identity. It does NOT authenticate
// the sender of a notification-icon request. Never use it alone to construct
// the authenticated argument for trayAdapter.apply.
func probeWindowsTrayOwner(raw uint32) (model.VerifiedTrayOwner, string, bool) {
	if raw == 0 {
		return model.VerifiedTrayOwner{}, "", false
	}
	hwnd := trayWireHandle(raw)
	if v, _, _ := pIsRealWindow.Call(hwnd); v == 0 {
		return model.VerifiedTrayOwner{}, "", false
	}
	var pid uint32
	tid, _, _ := pWindowPID.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	if tid == 0 || pid == 0 || pid == windows.GetCurrentProcessId() {
		return model.VerifiedTrayOwner{}, "", false
	}
	var ownSession, targetSession uint32
	if windows.ProcessIdToSessionId(windows.GetCurrentProcessId(), &ownSession) != nil || windows.ProcessIdToSessionId(pid, &targetSession) != nil || ownSession == 0 || ownSession != targetSession {
		return model.VerifiedTrayOwner{}, "", false
	}
	proc, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION|windows.SYNCHRONIZE, false, pid)
	if err != nil {
		return model.VerifiedTrayOwner{}, "", false
	}
	defer windows.CloseHandle(proc)
	var token windows.Token
	if windows.OpenProcessToken(proc, windows.TOKEN_QUERY, &token) != nil {
		return model.VerifiedTrayOwner{}, "", false
	}
	defer token.Close()
	self := windows.GetCurrentProcessToken()
	targetUser, e1 := token.GetTokenUser()
	ownUser, e2 := self.GetTokenUser()
	if e1 != nil || e2 != nil || targetUser.User.Sid == nil || ownUser.User.Sid == nil || !targetUser.User.Sid.Equals(ownUser.User.Sid) || !ordinaryTrayToken(token) || !ordinaryTrayToken(self) {
		return model.VerifiedTrayOwner{}, "", false
	}
	var creation, exit, kernel, user windows.Filetime
	if windows.GetProcessTimes(proc, &creation, &exit, &kernel, &user) != nil {
		return model.VerifiedTrayOwner{}, "", false
	}
	started := uint64(creation.HighDateTime)<<32 | uint64(creation.LowDateTime)
	if started == 0 {
		return model.VerifiedTrayOwner{}, "", false
	}
	var nameBuf [32768]uint16
	n := uint32(len(nameBuf))
	if windows.QueryFullProcessImageName(proc, 0, &nameBuf[0], &n) != nil || n == 0 || n >= uint32(len(nameBuf)) {
		return model.VerifiedTrayOwner{}, "", false
	}
	name := filepath.Base(windows.UTF16ToString(nameBuf[:n]))
	// Mitigate window/process replacement between initial lookup and response.
	var livePID uint32
	liveTID, _, _ := pWindowPID.Call(hwnd, uintptr(unsafe.Pointer(&livePID)))
	status, err := windows.WaitForSingleObject(proc, 0)
	if livePID != pid || liveTID != tid || err != nil || status != uint32(windows.WAIT_TIMEOUT) {
		return model.VerifiedTrayOwner{}, "", false
	}
	return model.VerifiedTrayOwner{Window: raw, Process: model.TrayProcessToken{PID: pid, Instance: started}}, name, true
}

func copyWindowsTrayBitmap(raw uint32) image.Image {
	if raw == 0 {
		return nil
	}
	icon, _, _ := trayCopyIconProc.Call(trayWireHandle(raw))
	if icon == 0 {
		return nil
	}
	defer pDestroyIcon.Call(icon) // only the owned copy, never the foreign icon
	return bitmapFromIconSized(icon, 48)
}
