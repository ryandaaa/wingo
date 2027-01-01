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
		s.Panel = "Run"
		s.Menu = model.ContextMenu{}
		s.SetFocus("run")
		s.SelectAll()
		s.RunCursor = -1
		s.RunStatus = ""
	case "run:clear":
		s.RunHistory = nil
		s.RunCursor = -1
	case "run:up":
		s.StepRun(1)
	case "run:down":
		s.StepRun(-1)
	case "run:complete":
		h.runComplete()
	case "run:execute", "run:admin":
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
func (h *host) runComplete() {
	s := h.state
	v := strings.TrimSpace(s.RunInput)
	quoted := strings.HasPrefix(v, "\"")
	v = strings.Trim(v, "\"")
	v = expandRunCommand(v)
	if !filepath.IsAbs(v) || strings.HasPrefix(v, `\\`) {
		s.RunStatus = "Enter a local folder path to complete"
		return
	}
	dir, prefix := filepath.Dir(v), filepath.Base(v)
	if strings.HasSuffix(v, `\`) {
		dir, prefix = v, ""
	}
	fs, _, e := openLocalIndexRoot(dir)
	if e != nil {
		s.RunStatus = "Folder unavailable"
		return
	}
	defer fs.Close()
	f, e := fs.Open(".")
	if e != nil {
		return
	}
	defer f.Close()
	for batch := 0; batch < 16; batch++ {
		entries, e := f.ReadDir(256)
		for _, entry := range entries {
			if !strings.HasPrefix(strings.ToLower(entry.Name()), strings.ToLower(prefix)) {
				continue
			}
			info, e := fs.Lstat(entry.Name())
			if e != nil || !model.IndexItemAllowed(info) {
				continue
			}
			path := filepath.Join(dir, entry.Name())
			if info.IsDir() {
				path += `\`
			}
			if quoted || strings.Contains(path, " ") {
				path = "\"" + path + "\""
			}
			s.RunInput = path
			s.SetFocus("run")
			s.RunStatus = ""
			return
		}
		if e != nil || len(entries) == 0 {
			s.RunStatus = "No matching local paths"
			return
		}
	}
	s.RunStatus = "Folder completion limit reached; type more characters"
}
