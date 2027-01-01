//go:build windows

package native

import (
	"errors"
	"path/filepath"
	"strings"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
)

// The supported query needs neither administrative escalation nor access to
// process memory. Restrict it to the selected same-user, same-session lifetime.
func selectedTaskExecutable(p model.Process) (string, error) {
	if p.Created == 0 || p.PID == 0 {
		return "", errors.New("Process identity unavailable")
	}
	ph, e := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION|windows.SYNCHRONIZE, false, p.PID)
	if e != nil {
		return "", errors.New("Process executable unavailable")
	}
	defer windows.CloseHandle(ph)
	var create, exit, k, u windows.Filetime
	if windows.GetProcessTimes(ph, &create, &exit, &k, &u) != nil || ticks(create) != p.Created {
		return "", errors.New("Process identity changed")
	}
	var ownSession, session uint32
	if windows.ProcessIdToSessionId(windows.GetCurrentProcessId(), &ownSession) != nil || windows.ProcessIdToSessionId(p.PID, &session) != nil || ownSession != session {
		return "", errors.New("Process belongs to another session")
	}
	var token windows.Token
	if windows.OpenProcessToken(ph, windows.TOKEN_QUERY, &token) != nil {
		return "", errors.New("Process owner unavailable")
	}
	defer token.Close()
	owner, e1 := token.GetTokenUser()
	self, e2 := windows.GetCurrentProcessToken().GetTokenUser()
	if e1 != nil || e2 != nil || owner.User.Sid == nil || self.User.Sid == nil || !owner.User.Sid.Equals(self.User.Sid) {
		return "", errors.New("Process belongs to another user")
	}
	path := taskImagePath(ph)
	if !filepath.IsAbs(path) || !strings.EqualFold(filepath.Base(path), p.Name) || !strings.EqualFold(filepath.Ext(path), ".exe") {
		return "", errors.New("Process executable unavailable")
	}
	root, _, e := openLocalIndexRoot(filepath.Dir(path))
	if e != nil {
		return "", errors.New("Only an ordinary local executable can be opened")
	}
	defer root.Close()
	info, e := root.Lstat(filepath.Base(path))
	if e != nil || !info.Mode().IsRegular() || !model.IndexItemAllowed(info) {
		return "", errors.New("Executable no longer available")
	}
	status, e := windows.WaitForSingleObject(ph, 0)
	if e != nil || status != uint32(windows.WAIT_TIMEOUT) {
		return "", errors.New("Process exited")
	}
	return path, nil
}
func (h *host) taskExecutableAction(token string, copyPath bool) bool {
	s := h.state
	s.Menu = model.ContextMenu{}
	p, ok := s.ResolveTaskProcess(token)
	if s.Window != "Tasks" || !ok || p.Created == 0 {
		s.Status = "Process changed; choose it again"
		return true
	}
	path, e := selectedTaskExecutable(p)
	if e != nil {
		s.Status = e.Error()
		return true
	}
	if copyPath {
		if e = writeClipboard(h.hwnd, path); e != nil {
			s.Status = "Could not copy path"
		} else {
			s.Status = "Executable path copied"
		}
		return true
	}
	// Explicit browse target opens WinGo Files read-only, not the executable.
	return h.launchSurface("files", filepath.Dir(path))
}
