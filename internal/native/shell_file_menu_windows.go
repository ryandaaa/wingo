//go:build windows

package native

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"unsafe"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
)

var pOpenWithDialog = shell32.NewProc("SHOpenWithDialog")
var pExecuteEx = shell32.NewProc("ShellExecuteExW")

type openAsInfo struct {
	File, Class *uint16
	Flags       uint32
}
type shellExecuteInfo struct {
	Size, Mask                        uint32
	HWND                              uintptr
	Verb, File, Parameters, Directory *uint16
	Show                              int32
	Instance, IDList                  uintptr
	Class                             *uint16
	ClassKey                          uintptr
	HotKey                            uint32
	Icon, Process                     uintptr
}

func verifiedShellFile(e model.Entry) error {
	vol := filepath.VolumeName(e.Path)
	if !filepath.IsAbs(e.Path) || len(vol) != 2 || vol[1] != ':' || e.Link || !e.InfoKnown {
		return errors.New("Choose an ordinary local file or folder")
	}
	p, err := windows.UTF16PtrFromString(vol + "\\")
	if err != nil {
		return err
	}
	if v := windows.GetDriveType(p); v != windows.DRIVE_FIXED && v != windows.DRIVE_REMOVABLE {
		return errors.New("Choose a local drive")
	}
	resolved, err := filepath.EvalSymlinks(e.Path)
	if err != nil || !model.SamePathSpelling(e.Path, resolved) {
		return errors.New("Linked or unavailable items cannot be handed off")
	}
	info, err := os.Lstat(e.Path)
	if err != nil || !model.IndexItemAllowed(info) || info.IsDir() != e.Dir || (!e.Dir && (info.Size() != e.Size || !info.ModTime().Equal(e.Modified))) {
		return errors.New("Item changed; refresh Files and select it again")
	}
	return nil
}
func (h *host) shellFileAction(a string) bool {
	if a == "folder-command:selected" || a == "folder-command:current" {
		return h.folderCommandAction(a == "folder-command:current")
	}
	if a != "shell-file:open-with" && a != "shell-file:properties" {
		return false
	}
	ent, ok := h.state.ShellFileEntry()
	if !ok || a == "shell-file:open-with" && !model.CanOpenWith(ent) {
		h.state.Status = "Select one local item first"
		return true
	}
	if e := verifiedShellFile(ent); e != nil {
		h.state.Status = e.Error()
		return true
	}
	path, err := windows.UTF16PtrFromString(ent.Path)
	if err != nil {
		h.state.Status = err.Error()
		return true
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hr, _, _ := pCoInitialize.Call(0, 2)
	if failed(hr) {
		h.state.Status = "Windows dialog unavailable"
		return true
	}
	defer pCoUninitialize.Call()
	h.state.Menu.Items = nil
	h.redraw(h.hwnd)
	if a == "shell-file:open-with" {
		if pOpenWithDialog.Find() != nil {
			h.state.Status = "Open with unavailable"
			return true
		}
		v := openAsInfo{File: path, Flags: 4} // OAIF_EXEC, no association flags
		hr, _, _ = pOpenWithDialog.Call(h.hwnd, uintptr(unsafe.Pointer(&v)))
		runtime.KeepAlive(v)
		if failed(hr) && uint32(hr) != 0x800704c7 && uint32(hr) != 0x80004004 {
			h.state.Status = fmt.Sprintf("Open with unavailable (%08x)", uint32(hr))
		}
	} else {
		verb, _ := windows.UTF16PtrFromString("properties")
		v := shellExecuteInfo{Mask: 0xC, HWND: h.hwnd, Verb: verb, File: path, Show: 1} // SEE_MASK_INVOKEIDLIST
		v.Size = uint32(unsafe.Sizeof(v))
		ok, _, err := pExecuteEx.Call(uintptr(unsafe.Pointer(&v)))
		runtime.KeepAlive(v)
		if ok == 0 {
			h.state.Status = fmt.Sprintf("Windows properties unavailable: %v", err)
		}
	}
	runtime.KeepAlive(path)
	return true
}
