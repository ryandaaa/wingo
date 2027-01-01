//go:build windows && amd64

package native

import (
	"fmt"
	"runtime"
	"unsafe"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
)

// WinRust's native IFileOperation path, with Windows progress, conflict,
// cancel and permanent-delete warning dialogs intact. No elevation requests,
// wildcard parsing, automatic overwrite, or silent permanent delete.
var clsidFileOperation = windows.GUID{Data1: 0x3ad05575, Data2: 0x8857, Data3: 0x4850, Data4: [8]byte{0x92, 0x77, 0x11, 0xb8, 0x5b, 0xdb, 0x8e, 0x09}}
var iidFileOperation = windows.GUID{Data1: 0x947aab5f, Data2: 0x0a5c, Data3: 0x4c13, Data4: [8]byte{0xb4, 0xd6, 0x4b, 0xf7, 0x83, 0x6f, 0xc9, 0xf8}}
var iidShellItem = windows.GUID{Data1: 0x43826d1e, Data2: 0xe718, Data3: 0x42ee, Data4: [8]byte{0xbc, 0x55, 0xa1, 0xe2, 0x61, 0xc3, 0x7b, 0xfe}}
var pShellItem = shell32.NewProc("SHCreateItemFromParsingName")

const (
	foAllowUndo        = 0x0040
	foWantNukeWarning  = 0x4000
	foxRecycleOnDelete = 0x00080000
	foxAddUndoRecord   = 0x20000000
)

func shellFileItem(path string) (uintptr, error) {
	p, e := windows.UTF16PtrFromString(path)
	if e != nil {
		return 0, e
	}
	var item uintptr
	r, _, _ := pShellItem.Call(uintptr(unsafe.Pointer(p)), 0, uintptr(unsafe.Pointer(&iidShellItem)), uintptr(unsafe.Pointer(&item)))
	runtime.KeepAlive(p)
	if failed(r) || item == 0 {
		return 0, fmt.Errorf("Windows could not open item (%08x)", uint32(r))
	}
	return item, nil
}
func runLiveFileOperation(owner uintptr, plan model.LiveFilePlan, reports ...*liveFileProgress) error {
	var job *liveFileProgress
	if len(reports) > 0 {
		job = reports[0]
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	p, e := plan.Validate()
	if e != nil {
		return e
	}
	if e = ValidateEditableRoot(p.Root); e != nil {
		return e
	}
	if job != nil {
		job.prepare(p)
	}
	hr, _, _ := pCoInitialize.Call(0, 2) // Dedicated STA worker for Shell IFileOperation.
	if failed(hr) {
		return fmt.Errorf("Windows file operation unavailable")
	}
	defer pCoUninitialize.Call()
	var fo uintptr
	hr, _, _ = pCoCreate.Call(uintptr(unsafe.Pointer(&clsidFileOperation)), 0, 23, uintptr(unsafe.Pointer(&iidFileOperation)), uintptr(unsafe.Pointer(&fo)))
	if failed(hr) || fo == 0 {
		return fmt.Errorf("Windows file operation unavailable (%08x)", uint32(hr))
	}
	defer com(fo, 2)
	defer attachFileProgress(fo, job)()
	if job != nil && job.RecycleOnlyPath != "" && (!job.Tracker.Snapshot().Tracking || p.Op != "delete" || len(p.Sources) != 1) {
		return fmt.Errorf("Cannot guarantee recycle-only operation")
	}

	if failed(com(fo, 9, owner)) {
		return fmt.Errorf("Cannot attach Windows file dialog")
	}
	flags := uintptr(foAllowUndo | foxAddUndoRecord)
	if p.Op == "delete" {
		flags |= foxRecycleOnDelete | foWantNukeWarning
		if job != nil && job.RecycleOnlyPath != "" {
			flags |= 0x2000 | 0x1000
		}
	}
	if failed(com(fo, 5, flags)) {
		return fmt.Errorf("Windows refused operation flags")
	}
	var dest uintptr
	if p.Destination != "" {
		dest, e = shellFileItem(p.Destination)
		if e != nil {
			return e
		}
		defer com(dest, 2)
	}
	if p.Op == "newfolder" {
		name, _ := windows.UTF16PtrFromString(p.Name)
		hr = com(fo, 20, dest, 0x10, uintptr(unsafe.Pointer(name)), 0, 0)
		runtime.KeepAlive(name)
		if failed(hr) {
			return fmt.Errorf("Cannot create directory (%08x)", uint32(hr))
		}
	}
	var items []uintptr
	defer func() {
		for _, v := range items {
			com(v, 2)
		}
	}()
	for _, source := range p.Sources {
		item, err := shellFileItem(source)
		if err != nil {
			return err
		}
		items = append(items, item)
		switch p.Op {
		case "copy":
			hr = com(fo, 16, item, dest, 0, 0)
		case "move":
			hr = com(fo, 14, item, dest, 0, 0)
		case "delete":
			hr = com(fo, 18, item, 0)
		case "rename":
			name, _ := windows.UTF16PtrFromString(p.Name)
			hr = com(fo, 12, item, uintptr(unsafe.Pointer(name)), 0)
			runtime.KeepAlive(name)
		}
		if failed(hr) {
			return fmt.Errorf("Cannot queue file operation (%08x)", uint32(hr))
		}
	}
	if job != nil && job.Tracker.CancelRequested() {
		job.Tracker.MarkAborted()
		return fmt.Errorf("Cancellation requested before Windows started the operation")
	}
	hr = com(fo, 21)
	var aborted uint32
	status := com(fo, 22, uintptr(unsafe.Pointer(&aborted)))
	if job != nil && (aborted != 0 || uint32(hr) == 0x80004004) {
		job.Tracker.MarkAborted()
	}
	if failed(hr) {
		return fmt.Errorf("Windows returned an operation error (%08x)", uint32(hr))
	}
	if failed(status) || aborted != 0 {
		return fmt.Errorf("Operation cancelled or incomplete; inspect the folder")
	}
	return nil
}
