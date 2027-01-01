//go:build windows && amd64

package native

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"unsafe"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
)

var (
	pOleInitDrop       = ole32.NewProc("OleInitialize")
	pOleUninitDrop     = ole32.NewProc("OleUninitialize")
	pRegisterDrop      = ole32.NewProc("RegisterDragDrop")
	pRevokeDrop        = ole32.NewProc("RevokeDragDrop")
	pReleaseDropMedium = ole32.NewProc("ReleaseStgMedium")
	pDragPoint         = shell32.NewProc("DragQueryPoint")
	iidDockDrop        = windows.GUID{Data1: 0x00000122, Data4: [8]byte{0xc0, 0, 0, 0, 0, 0, 0, 0x46}}
	dockDropHosts      sync.Map
)

type dockDropObject struct {
	Vtable uintptr
	Refs   int32
	_      uint32
}
type dockDropBinding struct {
	Host      *host
	Supported bool
	Files     bool
}
type dropFormat struct {
	Format uint16
	_      [6]byte
	Target uintptr
	Aspect uint32
	Index  int32
	Tymed  uint32
	_      uint32
}
type dropMedium struct {
	Tymed           uint32
	_               uint32
	Handle, Release uintptr
}

func dropFormatHDROP() dropFormat { return dropFormat{Format: 15, Aspect: 1, Index: -1, Tymed: 1} }
func dockDropQuery(this, iid, out uintptr) uintptr {
	if out == 0 || iid == 0 {
		return 0x80004003
	}
	dst := (*uintptr)(unsafe.Pointer(out))
	*dst = 0
	v := *(*windows.GUID)(unsafe.Pointer(iid))
	if v != iidDockDrop && v != iidCallbackUnknown {
		return 0x80004002
	}
	dockDropAdd(this)
	*dst = this
	return 0
}
func dockDropAdd(this uintptr) uintptr {
	return uintptr(atomic.AddInt32(&(*dockDropObject)(unsafe.Pointer(this)).Refs, 1))
}
func dockDropRelease(this uintptr) uintptr {
	n := atomic.AddInt32(&(*dockDropObject)(unsafe.Pointer(this)).Refs, -1)
	if n == 0 {
		dockDropHosts.Delete(this)
		pCallbackFree.Call(this)
	}
	return uintptr(n)
}
func dockDropLookup(this uintptr) *dockDropBinding {
	v, ok := dockDropHosts.Load(this)
	if !ok {
		return nil
	}
	return v.(*dockDropBinding)
}
func (h *host) dockDropAt(px, py float64) string {
	if h.frame.Image == nil || h.frame.Scale <= 0 || !h.state.IndependentDock() {
		return ""
	}
	scale := h.frame.Scale
	b := h.frame.Image.Bounds()
	n, _, ok := h.state.DockDropAppAt(float64(b.Dx())/scale, float64(b.Dy())/scale, px/scale, py/scale)
	if !ok || h.frame.HitAt(px, py) != "app:"+n {
		return ""
	}
	switch n {
	case "Files", "Photos", "Notes", "Archives", "7-Zip":
		return n
	case "Studio", "Settings", "Windows Settings", "Calculator", "Task Manager", "Registry Editor", "Event Viewer", "Device Manager", "Disk usage", "Screenshot", "Clipboard":
		return ""
	}
	if model.SafeDropAppExe(h.jumpExe(n)) {
		return n
	}
	return ""
}
func (h *host) dropHover(name string) {
	if h.state.DockDropTarget == name {
		return
	}
	h.state.DockDropTarget = name
	h.redraw(h.hwnd)
}
func (h *host) dropScreenName(packed uintptr) string {
	p := point{X: int32(uint32(packed)), Y: int32(uint32(packed >> 32))}
	pScreenToClient.Call(h.hwnd, uintptr(unsafe.Pointer(&p)))
	return h.dockDropAt(float64(p.X), float64(p.Y))
}
func dockDropOverEffect(b *dockDropBinding, packed, effect uintptr) string {
	if effect == 0 {
		return ""
	}
	e := (*uint32)(unsafe.Pointer(effect))
	allowed := *e
	*e = 0
	name := ""
	if b != nil && b.Supported && allowed&1 != 0 {
		if b.Files {
			name = b.Host.filesDropScreenTarget(packed)
		} else {
			name = b.Host.dropScreenName(packed)
		}
	}
	if b != nil {
		if b.Files {
			b.Host.filesDropHover(name)
		} else {
			b.Host.dropHover(name)
		}
	}
	if name != "" {
		*e = 1
	} // Never report move: source file is not consumed.
	return name
}
func dockDropEnter(this, data, key, packed, effect uintptr) uintptr {
	b := dockDropLookup(this)
	if b == nil {
		return 0
	}
	f := dropFormatHDROP()
	b.Supported = data != 0 && !failed(com(data, 5, uintptr(unsafe.Pointer(&f))))
	dockDropOverEffect(b, packed, effect)
	return 0
}
func dockDropOver(this, key, packed, effect uintptr) uintptr {
	dockDropOverEffect(dockDropLookup(this), packed, effect)
	return 0
}
func dockDropLeave(this uintptr) uintptr {
	if b := dockDropLookup(this); b != nil {
		b.Supported = false
		if b.Files {
			b.Host.filesDropHover("")
		} else {
			b.Host.dropHover("")
		}
	}
	return 0
}
func dockDropDrop(this, data, key, packed, effect uintptr) uintptr {
	b := dockDropLookup(this)
	name := dockDropOverEffect(b, packed, effect)
	if effect != 0 {
		*(*uint32)(unsafe.Pointer(effect)) = 0
	}
	if b == nil {
		return 0
	}
	defer dockDropLeave(this)
	if name == "" || data == 0 {
		return 0
	}
	f := dropFormatHDROP()
	var medium dropMedium
	if failed(com(data, 3, uintptr(unsafe.Pointer(&f)), uintptr(unsafe.Pointer(&medium)))) {
		return 0
	}
	defer pReleaseDropMedium.Call(uintptr(unsafe.Pointer(&medium)))
	if medium.Tymed != 1 || medium.Handle == 0 {
		return 0
	}
	paths, e := readDrop(medium.Handle)
	if e == nil {
		if b.Files {
			if !b.Host.beginImportAt(paths, name, true) {
				return 0
			}
		} else {
			e = b.Host.launchDroppedPaths(name, paths)
		}
	}
	if e != nil {
		b.Host.state.Status = e.Error()
		b.Host.redraw(b.Host.hwnd)
		return 0
	}
	if effect != 0 {
		*(*uint32)(unsafe.Pointer(effect)) = 1
	}
	return 0
}

var dockDropVtable = [7]uintptr{syscall.NewCallback(dockDropQuery), syscall.NewCallback(dockDropAdd), syscall.NewCallback(dockDropRelease), syscall.NewCallback(dockDropEnter), syscall.NewCallback(dockDropOver), syscall.NewCallback(dockDropLeave), syscall.NewCallback(dockDropDrop)}

func (h *host) installDockDrop() bool {
	if pOleInitDrop.Find() != nil || pRegisterDrop.Find() != nil || pRevokeDrop.Find() != nil || pReleaseDropMedium.Find() != nil {
		return false
	}
	hr, _, _ := pOleInitDrop.Call(0)
	if failed(hr) {
		return false
	}
	addr, _, _ := pCallbackAlloc.Call(unsafe.Sizeof(dockDropObject{}))
	if addr == 0 {
		pOleUninitDrop.Call()
		return false
	}
	*(*dockDropObject)(unsafe.Pointer(addr)) = dockDropObject{Vtable: uintptr(unsafe.Pointer(&dockDropVtable[0])), Refs: 1}
	dockDropHosts.Store(addr, &dockDropBinding{Host: h, Files: h.state.Window == "Files" && h.state.IndependentWindow()})
	hr, _, _ = pRegisterDrop.Call(h.hwnd, addr)
	if failed(hr) {
		dockDropRelease(addr)
		pOleUninitDrop.Call()
		return false
	}
	h.dockDropObject = addr
	return true
}
func (h *host) closeDockDrop() {
	if h.dockDropObject == 0 {
		return
	}
	addr := h.dockDropObject
	h.dockDropObject = 0
	pRevokeDrop.Call(h.hwnd)
	dockDropHosts.Delete(addr)
	dockDropRelease(addr)
	pOleUninitDrop.Call()
}
func (h *host) legacyDockDrop(handle uintptr, paths []string) error {
	var p point
	ok, _, _ := pDragPoint.Call(handle, uintptr(unsafe.Pointer(&p)))
	if ok == 0 {
		return errors.New("Drop onto an application button")
	}
	name := h.dockDropAt(float64(p.X), float64(p.Y))
	if name == "" {
		return errors.New("Drop onto an application that opens files")
	}
	return h.launchDroppedPaths(name, paths)
}
func (h *host) verifiedDropExe(name string) string {
	for _, w := range h.state.WindowGroups[name] {
		if v, ok := h.validatedWindow(w.ActionID()); ok && tileSameUser(v.Identity.PID) && model.SafeDropAppExe(v.Path) {
			return v.Path
		}
	}
	for _, v := range h.shortcuts {
		if v.Name == name && model.SafeDropAppExe(v.Target) {
			return v.Target
		}
	}
	a := h.state.App(name)
	if model.SafeDropAppExe(a.Path) {
		return a.Path
	}
	return ""
}
func localDroppedPath(p string) (os.FileInfo, error) {
	if !filepath.IsAbs(p) || len(filepath.VolumeName(p)) != 2 || strings.ContainsAny(strings.TrimPrefix(p, filepath.VolumeName(p)), ":\x00\r\n") {
		return nil, errors.New("Only ordinary local drive paths can be dropped")
	}
	drive, e := windows.UTF16PtrFromString(filepath.VolumeName(p) + "\\")
	if e != nil {
		return nil, e
	}
	kind := windows.GetDriveType(drive)
	if kind != 2 && kind != 3 {
		return nil, errors.New("Only local removable or fixed drives are supported")
	}
	st, e := os.Lstat(p)
	if e != nil {
		return nil, e
	}
	if !model.IndexItemAllowed(st) || !st.IsDir() && !st.Mode().IsRegular() {
		return nil, errors.New("File link or special item not supported")
	}
	return st, nil
}
func (h *host) launchDroppedPaths(name string, paths []string) error {
	if len(paths) == 0 || len(paths) > 16 {
		return errors.New("Drop up to 16 files")
	}
	var stats []os.FileInfo
	for _, p := range paths {
		st, e := localDroppedPath(p)
		if e != nil {
			return e
		}
		stats = append(stats, st)
	}
	switch name {
	case "Files":
		if len(paths) != 1 {
			return errors.New("Drop one folder or file on Files")
		}
		p := paths[0]
		if !stats[0].IsDir() {
			p = filepath.Dir(p)
		}
		h.launchSurface("files", p)
		if h.state.Status != "" {
			return errors.New(h.state.Status)
		}
		return nil
	case "Archives", "7-Zip":
		if len(paths) != 1 || stats[0].IsDir() || !model.IsPortableArchive(paths[0]) {
			return errors.New("Drop one supported archive")
		}
		h.launchBundledSevenZip(paths[0])
		if h.state.Status != "" {
			return errors.New(h.state.Status)
		}
		return nil
	case "Photos":
		if len(paths) != 1 || stats[0].IsDir() || !model.IsPhoto(paths[0]) {
			return errors.New("Drop one supported image")
		}
		h.launchSurface("photo", paths[0])
		if h.state.Status != "" {
			return errors.New(h.state.Status)
		}
		return nil
	case "Notes":
		if len(paths) != 1 || stats[0].IsDir() || stats[0].Size() > model.MaxNoteBytes {
			return errors.New("Drop one text file up to 1 MiB")
		}
		h.launchSurface("note", paths[0])
		if h.state.Status != "" {
			return errors.New(h.state.Status)
		}
		return nil
	}
	for i, p := range paths {
		if stats[i].IsDir() || !model.SafeExternalDropFile(p) {
			return errors.New("Drop ordinary documents or media, not executable items")
		}
	}
	target := h.verifiedDropExe(name)
	if target == "" {
		return errors.New("No verified file-opening application")
	}
	st, e := localDroppedPath(target)
	if e != nil || !st.Mode().IsRegular() {
		return errors.New("Application executable unavailable")
	}
	cmd := exec.Command(target, paths...)
	if e = cmd.Start(); e != nil {
		return fmt.Errorf("Could not open with %s: %w", name, e)
	}
	_ = cmd.Process.Release()
	if len(paths) == 1 {
		h.state.Status = "Opened file with " + name
	} else {
		h.state.Status = fmt.Sprintf("Opened %d files with %s", len(paths), name)
	}
	h.state.Panel = ""
	h.state.Focus = ""
	return nil
}
