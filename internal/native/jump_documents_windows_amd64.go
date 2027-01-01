//go:build windows && amd64

package native

import (
	"path/filepath"
	"runtime"
	"strings"
	"unsafe"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
)

var clsidJumpDocumentLists = windows.GUID{Data1: 0x86bec222, Data2: 0x30f2, Data3: 0x47e0, Data4: [8]byte{0x9f, 0x25, 0x60, 0xd1, 0x1c, 0xd7, 0x5c, 0x28}}
var iidJumpDocumentLists = windows.GUID{Data1: 0x3c594f9f, Data2: 0x9f30, Data3: 0x47a1, Data4: [8]byte{0x97, 0x9a, 0xc9, 0xe8, 0x3d, 0x3d, 0x0a, 0x06}}
var iidJumpObjectArray = windows.GUID{Data1: 0x92ca9dcd, Data2: 0x5622, Data3: 0x4bba, Data4: [8]byte{0xa8, 0x05, 0x5e, 0x9f, 0x54, 0x1b, 0xd8, 0xc9}}

func (h *host) jumpAppID(name, exe string) string {
	var identities []model.ShortcutIdentity
	for _, w := range h.state.WindowGroups[name] {
		identities = append(identities, model.ShortcutIdentity{Target: w.Path, AppID: w.AppID})
	}
	for _, a := range h.shortcuts {
		if a.Name == name {
			identities = append(identities, a)
		}
	}
	a := h.state.App(name)
	identities = append(identities, model.ShortcutIdentity{Target: a.Path, AppID: a.AUMID})
	return model.JumpDocumentAppID(exe, identities)
}
func validJumpDocument(path string) bool {
	vol := filepath.VolumeName(path)
	base := filepath.Base(path)
	if strings.ContainsAny(base, ":*?<>|") || strings.TrimRight(base, " .") != base {
		return false
	}
	if !filepath.IsAbs(path) || filepath.Clean(path) != path || len(vol) != 2 || vol[1] != ':' || len(path) > 8192 || strings.ContainsAny(path, "\"\x00\r\n") || !model.JumpDocumentExtension(filepath.Ext(path)) {
		return false
	}
	drive, e := windows.UTF16PtrFromString(vol + `\`)
	if e != nil || windows.GetDriveType(drive) != windows.DRIVE_FIXED {
		return false
	}
	root, _, e := openLocalIndexRoot(filepath.Dir(path))
	if e != nil {
		return false
	}
	defer root.Close()
	info, e := root.Lstat(filepath.Base(path))
	return e == nil && info.Mode().IsRegular() && model.IndexItemAllowed(info)
}

// The documented API provides actual Recent/Frequent lists for an explicit
// AUMID. Pinned membership cannot be distinguished; never label it as such.
// Only filesystem shell items (not executable links or URLs) are supported.
func readJumpDocuments(exe, appID string) []model.JumpGroup {
	if appID == "" || exe == "" {
		return nil
	}
	id, e := windows.UTF16PtrFromString(appID)
	if e != nil {
		return nil
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hr, _, _ := pCoInitialize.Call(0, 2)
	if failed(hr) {
		return nil
	}
	defer pCoUninitialize.Call()
	var lists uintptr
	hr, _, _ = pCoCreate.Call(uintptr(unsafe.Pointer(&clsidJumpDocumentLists)), 0, 1, uintptr(unsafe.Pointer(&iidJumpDocumentLists)), uintptr(unsafe.Pointer(&lists)))
	if failed(hr) || lists == 0 {
		return nil
	}
	defer com(lists, 2)
	if failed(com(lists, 3, uintptr(unsafe.Pointer(id)))) {
		return nil
	}
	var out []model.JumpGroup
	seen := map[string]bool{}
	for kind, title := range []string{"Recent", "Frequent"} {
		var arr uintptr
		if failed(com(lists, 4, uintptr(kind), 12, uintptr(unsafe.Pointer(&iidJumpObjectArray)), uintptr(unsafe.Pointer(&arr)))) || arr == 0 {
			continue
		}
		group := model.JumpGroup{Title: title}
		var count uint32
		if !failed(com(arr, 3, uintptr(unsafe.Pointer(&count)))) {
			for i := uint32(0); i < min(count, 12); i++ {
				var item uintptr
				if failed(com(arr, 4, uintptr(i), uintptr(unsafe.Pointer(&iidShellItem)), uintptr(unsafe.Pointer(&item)))) || item == 0 {
					continue
				}
				path := sinkShellPath(item)
				com(item, 2)
				if !validJumpDocument(path) {
					continue
				}
				a, ok := model.NewJumpDocument(exe, appID, path)
				if !ok || seen[a.ID] {
					continue
				}
				seen[a.ID] = true
				group.Items = append(group.Items, a)
			}
		}
		com(arr, 2)
		if len(group.Items) > 0 {
			out = append(out, group)
		}
	}
	return out
}
