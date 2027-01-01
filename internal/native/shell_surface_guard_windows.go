//go:build windows

package native

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unsafe"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
)

// The watchdog only retains query and synchronization rights. It cannot
// terminate any process, even one that it has verified as its own surface.
func openShellSurface(ref model.SurfaceProcessRef, parent uint32, parentStarted uint64) (windows.Handle, error) {
	exe, e := os.Executable()
	if e != nil {
		return 0, e
	}
	return openShellSurfacePath(ref, parent, parentStarted, exe)
}
func openShellSurfacePath(ref model.SurfaceProcessRef, parent uint32, parentStarted uint64, exe string) (windows.Handle, error) {
	if parent == 0 || parentStarted == 0 || ref.PID == 0 || ref.PID == parent || ref.PID == windows.GetCurrentProcessId() || ref.Started <= parentStarted || !sameSession(ref.PID) {
		return 0, errors.New("invalid shell surface identity")
	}
	h, e := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION|windows.SYNCHRONIZE, false, ref.PID)
	if e != nil {
		return 0, e
	}
	verified := false
	defer func() {
		if !verified {
			windows.CloseHandle(h)
		}
	}()
	var create, exit, k, u windows.Filetime
	if e = windows.GetProcessTimes(h, &create, &exit, &k, &u); e != nil || uint64(create.HighDateTime)<<32|uint64(create.LowDateTime) != ref.Started {
		return 0, errors.New("shell surface process was replaced")
	}
	buf := make([]uint16, 32768)
	n := uint32(len(buf))
	if e = windows.QueryFullProcessImageName(h, 0, &buf[0], &n); e != nil || n == 0 || !strings.EqualFold(filepath.Clean(exe), filepath.Clean(windows.UTF16ToString(buf[:n]))) {
		return 0, errors.New("shell surface executable did not match WinGo")
	}
	var token windows.Token
	if e = windows.OpenProcessToken(h, windows.TOKEN_QUERY, &token); e != nil {
		return 0, e
	}
	defer token.Close()
	owner, e := token.GetTokenUser()
	self, se := windows.GetCurrentProcessToken().GetTokenUser()
	if e != nil || se != nil || token.IsElevated() || !windows.EqualSid(owner.User.Sid, self.User.Sid) {
		return 0, errors.New("shell surface is not owned by the ordinary current user")
	}
	// The same exact child is still running while its direct parent is checked.
	snapshot, e := windows.CreateToolhelp32Snapshot(2, 0)
	if e != nil {
		return 0, e
	}
	defer windows.CloseHandle(snapshot)
	ent := windows.ProcessEntry32{Size: uint32(unsafe.Sizeof(windows.ProcessEntry32{}))}
	found := false
	if e = windows.Process32First(snapshot, &ent); e == nil {
		for i := 0; i < 8192; i++ {
			if ent.ProcessID == ref.PID {
				found = ent.ParentProcessID == parent
				break
			}
			if windows.Process32Next(snapshot, &ent) != nil {
				break
			}
		}
	}
	if !found || !shellSurfaceAlive(h) {
		return 0, errors.New("shell surface is not an active direct child of the supervisor")
	}
	verified = true
	return h, nil
}
func shellSurfaceAlive(h windows.Handle) bool {
	if h == 0 {
		return false
	}
	status, e := windows.WaitForSingleObject(h, 0)
	return e == nil && status == uint32(windows.WAIT_TIMEOUT)
}
func validShellSurfaceHandles(handles []windows.Handle) bool {
	if len(handles) < 2 || len(handles) > 8 || len(handles)%2 != 0 {
		return false
	}
	seen := map[windows.Handle]bool{}
	for _, h := range handles {
		if h == 0 || seen[h] {
			return false
		}
		seen[h] = true
	}
	return true
}
func allShellSurfacesAlive(handles []windows.Handle) bool {
	if !validShellSurfaceHandles(handles) {
		return false
	}
	for _, h := range handles {
		if !shellSurfaceAlive(h) {
			return false
		}
	}
	return true
}
func waitShellSurfacesGone(handles []windows.Handle, timeout uint32) error {
	if !validShellSurfaceHandles(handles) {
		return errors.New("shell surface exit barrier unavailable")
	}
	status, e := windows.WaitForMultipleObjects(handles, true, timeout)
	if e != nil {
		return e
	}
	if status != windows.WAIT_OBJECT_0 {
		return fmt.Errorf("WinGo surface exit was not confirmed (wait=%d)", status)
	}
	return nil
}
