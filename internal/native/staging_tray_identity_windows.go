//go:build windows

package native

import (
	"path/filepath"
	"strings"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

// The experimental tray host is a single immutable direct child of the
// pinned staging supervisor. An HWND is excluded only after this separately
// verified process identity and actual window ownership are checked.
var pinnedStageTray struct {
	sync.Mutex
	session  *stagingSession
	ref      trayHostRef
	identity windowProcessIdentity
}

func setStageTraySession(s stagingSession) {
	if !s.TrayCompat {
		return
	}
	pinnedStageTray.Lock()
	defer pinnedStageTray.Unlock()
	if pinnedStageTray.session == nil {
		copy := s
		pinnedStageTray.session = &copy
	}
}
func stageTraySessionActive() bool {
	pinnedStageTray.Lock()
	defer pinnedStageTray.Unlock()
	return pinnedStageTray.session != nil
}
func expectedStageTrayHost() *stockTrayHostIdentity {
	pinnedStageTray.Lock()
	defer pinnedStageTray.Unlock()
	s := pinnedStageTray.session
	if s == nil {
		return nil
	}
	if pinnedStageTray.ref.Ref.PID == 0 {
		var ref trayHostRef
		if stageRead(stageTrayHostFile(*s), &ref) != nil || ref.Ref.Role != "tray" || ref.Ref.PID == 0 || ref.Ref.Started == 0 {
			return nil
		}
		// The host is always the pinned base executable, never a later
		// staged GUI candidate. The host process itself knows its exact
		// own creation identity; all peers verify a direct child handle.
		live := processWindowIdentity(ref.Ref.PID)
		if live.Started != ref.Ref.Started || !stageSamePath(live.Path, s.BaseExe) || !sameSession(ref.Ref.PID) {
			return nil
		}
		if ref.Ref.PID != windows.GetCurrentProcessId() {
			h, e := openShellSurfacePath(ref.Ref, s.Parent, s.Started, s.BaseExe)
			if e != nil {
				return nil
			}
			windows.CloseHandle(h)
		}
		pinnedStageTray.ref = ref
		pinnedStageTray.identity = live
	}
	pid := pinnedStageTray.ref.Ref.PID
	identity := pinnedStageTray.identity
	// No claim from WM_COPYDATA or from a caller is used as shell proof.
	// Locate exactly one actual class window belonging to our pinned child.
	class, _ := windows.UTF16PtrFromString("Shell_TrayWnd")
	var found, previous uintptr
	for i := 0; i < 16; i++ {
		hwnd, _, _ := overlayFindChild.Call(0, previous, uintptr(unsafe.Pointer(class)), 0)
		if hwnd == 0 {
			break
		}
		previous = hwnd
		var p uint32
		pWindowPID.Call(hwnd, uintptr(unsafe.Pointer(&p)))
		if p == pid {
			if found != 0 {
				return nil
			}
			found = hwnd
		}
	}
	if found == 0 {
		return nil
	}
	live := processWindowIdentity(pid)
	if live.Started != identity.Started || !strings.EqualFold(filepath.Clean(live.Path), filepath.Clean(identity.Path)) {
		return nil
	}
	return &stockTrayHostIdentity{HWND: found, PID: pid, Identity: identity}
}
func stageAwareStockTray() stockTrayIdentitySnapshot {
	return inspectStockTray(expectedStageTrayHost())
}
func recoveryShellAbsent() bool {
	if stageTraySessionActive() {
		s := stageAwareStockTray()
		return s.State == stockTrayIdentityAbsent && !s.HostSeen
	}
	return stockShellAbsent()
}
