//go:build windows && amd64

package native

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"unsafe"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
)

var pDragPIDL = shell32.NewProc("ILCreateFromPathW")
var pDragPIDLFree = shell32.NewProc("ILFree")
var pDragChildPIDL = shell32.NewProc("ILFindLastID")
var pCreateShellData = shell32.NewProc("SHCreateDataObject")
var pShellDrag = shell32.NewProc("SHDoDragDrop")
var iidFileDataObject = windows.GUID{Data1: 0x0000010e, Data4: [8]byte{0xc0, 0, 0, 0, 0, 0, 0, 0x46}}

func localFileDragRoot(parent string) (*os.Root, error) {
	vol := filepath.VolumeName(parent)
	if !filepath.IsAbs(parent) || len(vol) != 2 || vol[1] != ':' {
		return nil, errors.New("Drag requires a local folder")
	}
	drive, e := windows.UTF16PtrFromString(vol + "\\")
	if e != nil {
		return nil, e
	}
	kind := windows.GetDriveType(drive)
	if kind != windows.DRIVE_FIXED && kind != windows.DRIVE_REMOVABLE {
		return nil, errors.New("Only local drives support this drag")
	}
	info, e := os.Lstat(parent)
	if e != nil || !info.IsDir() || !model.IndexItemAllowed(info) || !os.SameFile(info, info) {
		return nil, errors.New("Folder identity unavailable")
	}
	root, e := os.OpenRoot(parent)
	if e != nil {
		return nil, e
	}
	live, e := root.Lstat(".")
	if e != nil || !model.IndexItemAllowed(live) || !os.SameFile(info, live) {
		root.Close()
		return nil, errors.New("Open folder changed")
	}
	return root, nil
}

// The OS constructs the actual IDataObject, including CF_HDROP. All PIDLs
// are for the same explicitly chosen, local parent. Copy-only drag never
// authorizes deleting or moving original files, even if a target asks for it.
func createFileDragData(parent string, entries []model.Entry) (uintptr, func(), error) {
	if len(entries) == 0 || len(entries) > 128 {
		return 0, nil, errors.New("No eligible selection")
	}
	root, e := localFileDragRoot(parent)
	if e != nil {
		return 0, nil, e
	}
	var pidls []uintptr
	var data uintptr
	cleanup := func() {
		if data != 0 {
			com(data, 2)
		}
		for _, pidl := range pidls {
			pDragPIDLFree.Call(pidl)
		}
		root.Close()
	}
	fail := func(e error) (uintptr, func(), error) { cleanup(); return 0, nil, e }
	create := func(path string) uintptr {
		p, e := windows.UTF16PtrFromString(path)
		if e != nil {
			return 0
		}
		pidl, _, _ := pDragPIDL.Call(uintptr(unsafe.Pointer(p)))
		if pidl != 0 {
			pidls = append(pidls, pidl)
		}
		return pidl
	}
	parentID := create(parent)
	if parentID == 0 {
		return fail(errors.New("Windows could not resolve the folder"))
	}
	children := make([]uintptr, 0, len(entries))
	seen := map[string]bool{}
	for _, entry := range entries {
		if entry.Link || !strings.EqualFold(filepath.Clean(filepath.Dir(entry.Path)), filepath.Clean(parent)) {
			return fail(errors.New("File selection changed"))
		}
		key := strings.ToLower(filepath.Clean(entry.Path))
		if seen[key] {
			return fail(errors.New("Duplicate file selection"))
		}
		seen[key] = true
		st, e := root.Lstat(filepath.Base(entry.Path))
		if e != nil || !model.IndexItemAllowed(st) || st.IsDir() != entry.Dir || (entry.InfoKnown && !st.IsDir() && (st.Size() != entry.Size || !st.ModTime().Equal(entry.Modified))) {
			return fail(errors.New("A selected item changed or is unavailable"))
		}
		id := create(entry.Path)
		if id == 0 {
			return fail(errors.New("Windows could not resolve a selected item"))
		}
		child, _, _ := pDragChildPIDL.Call(id)
		if child == 0 {
			return fail(errors.New("File identity unavailable"))
		}
		children = append(children, child)
	}
	hr, _, _ := pCreateShellData.Call(parentID, uintptr(len(children)), uintptr(unsafe.Pointer(&children[0])), 0, uintptr(unsafe.Pointer(&iidFileDataObject)), uintptr(unsafe.Pointer(&data)))
	runtime.KeepAlive(children)
	if failed(hr) || data == 0 {
		return fail(fmt.Errorf("Windows drag data unavailable (0x%08x)", uint32(hr)))
	}
	f := dropFormatHDROP()
	if failed(com(data, 5, uintptr(unsafe.Pointer(&f)))) {
		return fail(errors.New("Windows did not expose file-drop data for this selection"))
	}
	return data, cleanup, nil
}
func nativeFileDrag(hwnd uintptr, parent string, entries []model.Entry) (bool, error) {
	if pShellDrag.Find() != nil || pCreateShellData.Find() != nil || pDragPIDL.Find() != nil || pDragPIDLFree.Find() != nil || pDragChildPIDL.Find() != nil {
		return false, errors.New("Native file drag unavailable")
	}
	hr, _, _ := pOleInitDrop.Call(0)
	if failed(hr) {
		return false, errors.New("OLE drag is unavailable")
	}
	defer pOleUninitDrop.Call()
	data, done, e := createFileDragData(parent, entries)
	if e != nil {
		return false, e
	}
	defer done()
	var effect uint32
	// Shell supplies default IDropSource; exactly COPY is permitted.
	hr, _, _ = pShellDrag.Call(hwnd, data, 0, 1, uintptr(unsafe.Pointer(&effect)))
	if uint32(hr) == 0x00040101 {
		return false, nil
	} // DRAGDROP_S_CANCEL
	if failed(hr) {
		return false, fmt.Errorf("Windows drag failed (0x%08x)", uint32(hr))
	}
	return effect&1 != 0, nil
}
