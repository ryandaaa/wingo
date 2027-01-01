//go:build windows

package native

import (
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
	"os"
	"path/filepath"
	"strings"
	"unsafe"
)

var pExpandRun = kernel32.NewProc("ExpandEnvironmentStringsW")

func expandRunCommand(v string) string {
	p, e := windows.UTF16PtrFromString(v)
	if e != nil {
		return v
	}
	var b [8192]uint16
	size, _, _ := pExpandRun.Call(uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)))
	if size == 0 || size > uintptr(len(b)) {
		return v
	}
	return windows.UTF16ToString(b[:])
}
func (h *host) runAction(a string) bool {
	s := h.state
	if !strings.HasPrefix(a, "run:") {
		return false
	}
	switch a {
	case "run:panel":
		h.resetRunCompletion()
		s.Panel = "Run"
		s.Menu = model.ContextMenu{}
		s.SetFocus("run")
		s.SelectAll()
		s.RunCursor = -1
		s.RunStatus = ""
	case "run:clear":
		h.resetRunCompletion()
		s.RunHistory = nil
		s.RunCursor = -1
	case "run:up":
		h.resetRunCompletion()
		s.StepRun(1)
	case "run:down":
		h.resetRunCompletion()
		s.StepRun(-1)
	case "run:complete":
		h.runComplete(1)
	case "run:complete-back":
		h.runComplete(-1)
	case "run:execute", "run:admin":
		h.resetRunCompletion()
		command := strings.TrimSpace(s.RunInput)
		// Expand the environment only for an explicitly requested command.
		expanded := expandRunCommand(command)
		file, args, e := model.ParseRunCommand(expanded)
		if e != nil {
			s.RunStatus = e.Error()
			return true
		}
		// An unquoted existing local file/folder containing spaces can be opened
		// as a single path (not misinterpreted as a program with arguments).
		if !strings.HasPrefix(expanded, "\"") && filepath.IsAbs(expanded) && !strings.HasPrefix(expanded, `\\`) {
			if _, e := os.Stat(expanded); e == nil {
				file, args = expanded, ""
			}
		}
		if s.OverlayBrutal && a == "run:execute" && isExplorerRestoreCommand(file, args) {
			if e := brutalSignalStop(s); e != nil {
				s.RunStatus = e.Error()
			}
			return true
		}
		verb := "open"
		if a == "run:admin" {
			verb = "runas"
		}
		p, e := windows.UTF16PtrFromString(file)
		if e != nil {
			s.RunStatus = e.Error()
			return true
		}
		arg, e := windows.UTF16PtrFromString(args)
		if e != nil {
			s.RunStatus = e.Error()
			return true
		}
		op, _ := windows.UTF16PtrFromString(verb)
		rv, _, _ := pShellExecute.Call(h.hwnd, uintptr(unsafe.Pointer(op)), uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(arg)), 0, 1)
		if rv <= 32 {
			s.RunStatus = fmt.Sprintf("Windows could not open the command (%d)", rv)
			return true
		}
		s.RememberRun(command)
		s.Panel = ""
		s.Focus = ""
		s.RunStatus = ""
		s.Status = "Run request accepted"
	default:
		if v, ok := strings.CutPrefix(a, "run:history:"); ok {
			for _, x := range s.RunHistory {
				if v == x {
					h.resetRunCompletion()
					s.RunInput = x
					s.SetFocus("run")
					break
				}
			}
			return true
		}
		return false
	}
	return true
}
