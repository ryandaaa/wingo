//go:build windows && amd64

package native

import (
	"fmt"
	"runtime"
	"strings"
	"time"
	"unicode"
	"unsafe"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
)

// Public Windows SDK PortableDeviceApi/PortableDeviceTypes COM interfaces.
// Only the documented read side is used; no device writes or mutation.
// Every request runs on a fresh worker apartment.
func wpdGUID(s string) windows.GUID {
	g, e := windows.GUIDFromString("{" + s + "}")
	if e != nil {
		panic(e)
	}
	return g
}

var (
	wpdManagerClass       = wpdGUID("0af10cec-2ecd-4b92-9581-34f6ae0637f3")
	wpdManagerIID         = wpdGUID("a1567595-4c2f-4574-a6fa-ecef917b9a40")
	wpdDeviceClass        = wpdGUID("f7c0039a-4762-488a-b4b3-760ef9a1ba9b")
	wpdDeviceIID          = wpdGUID("625e2df8-6392-4cf0-9ad1-3cfa5f17775c")
	wpdValuesClass        = wpdGUID("0c15d503-d017-47ce-9016-7b3f978721cc")
	wpdValuesIID          = wpdGUID("6848f6f2-3155-4f86-b6f5-263eeeab3143")
	wpdKeysClass          = wpdGUID("de2d022d-2480-43be-97f0-d1fa2cf98f4f")
	wpdKeysIID            = wpdGUID("dada2357-e0ad-492e-98db-dd61c53ba353")
	wpdClientAccess       = propertyKey{wpdGUID("204d9f0c-2292-4080-9f42-40664e70f859"), 9}
	wpdClientName         = propertyKey{wpdClientAccess.Fmtid, 2}
	wpdObjectType         = propertyKey{wpdGUID("ef6b490d-5cd8-437a-affc-da8b60ee4a3c"), 7}
	wpdObjectName         = propertyKey{wpdObjectType.Fmtid, 4}
	wpdObjectSize         = propertyKey{wpdObjectType.Fmtid, 11}
	wpdObjectParent       = propertyKey{wpdObjectType.Fmtid, 3}
	wpdObjectUnique       = propertyKey{wpdObjectType.Fmtid, 5}
	wpdObjectFileName     = propertyKey{wpdObjectType.Fmtid, 12}
	wpdFunctionalCategory = propertyKey{wpdGUID("8f052d93-abca-4fc5-a5ac-b01df4dbe598"), 2}
	wpdFolderType         = wpdGUID("27e2e392-a111-48e0-ab0c-e17705a05f85")
	wpdFunctionalType     = wpdGUID("99ed0160-17ff-4c44-9d98-1d7a6f941921")
	wpdStorageCategory    = wpdGUID("23f05bbc-15de-4c2a-a55b-a9af5ce412ef")
)

func portableCOM(cls, iid windows.GUID) (uintptr, error) {
	var out uintptr
	hr, _, _ := pCoCreate.Call(uintptr(unsafe.Pointer(&cls)), 0, 1, uintptr(unsafe.Pointer(&iid)), uintptr(unsafe.Pointer(&out)))
	if failed(hr) || out == 0 {
		if out != 0 {
			com(out, 2)
		}
		return 0, fmt.Errorf("Windows portable device API unavailable (0x%08x)", uint32(hr))
	}
	return out, nil
}
func portableString(p *uint16, n int) string {
	if p == nil || n <= 0 {
		return ""
	}
	var units []uint16
	for i := 0; i < n; i++ {
		v := *(*uint16)(unsafe.Add(unsafe.Pointer(p), i*2))
		if v == 0 {
			return windows.UTF16ToString(units)
		}
		units = append(units, v)
	}
	return ""
}
func portableLabel(s string) string {
	s = strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, s))
	v := []rune(s)
	if len(v) > 160 {
		s = string(v[:160])
	}
	return s
}
func portableManagerIDs(m uintptr) ([]string, error) {
	var n uint32
	if hr := com(m, 3, 0, uintptr(unsafe.Pointer(&n))); failed(hr) {
		return nil, fmt.Errorf("Portable devices unavailable (0x%08x)", uint32(hr))
	}
	if n == 0 {
		return nil, nil
	}
	if n > 64 {
		return nil, fmt.Errorf("Too many portable devices")
	}
	raw := make([]*uint16, n)
	count := n
	hr := com(m, 3, uintptr(unsafe.Pointer(&raw[0])), uintptr(unsafe.Pointer(&count)))
	defer func() {
		for _, p := range raw {
			if p != nil {
				pCoTaskMemFree.Call(uintptr(unsafe.Pointer(p)))
			}
		}
	}()
	if failed(hr) || count > n {
		return nil, fmt.Errorf("Portable device list changed; refresh")
	}
	var ids []string
	for _, p := range raw[:count] {
		if id := portableString(p, 4096); id != "" {
			ids = append(ids, id)
		}
	}
	return ids, nil
}
func portableFriendlyName(m uintptr, id string) string {
	p, e := windows.UTF16PtrFromString(id)
	if e != nil {
		return ""
	}
	var n uint32
	if hr := com(m, 5, uintptr(unsafe.Pointer(p)), 0, uintptr(unsafe.Pointer(&n))); failed(hr) || n == 0 || n > 1024 {
		return ""
	}
	buf := make([]uint16, n)
	if hr := com(m, 5, uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&n))); failed(hr) {
		return ""
	}
	return portableLabel(windows.UTF16ToString(buf))
}
func portableGetRawString(v uintptr, key propertyKey) string {
	var p *uint16
	hr := com(v, 8, uintptr(unsafe.Pointer(&key)), uintptr(unsafe.Pointer(&p)))
	if p != nil {
		defer pCoTaskMemFree.Call(uintptr(unsafe.Pointer(p)))
	}
	if failed(hr) {
		return ""
	}
	return portableString(p, 4096)
}
func portableGetString(v uintptr, key propertyKey) string {
	return portableLabel(portableGetRawString(v, key))
}
func portableGetGUID(v uintptr, key propertyKey) (windows.GUID, bool) {
	var out windows.GUID
	hr := com(v, 28, uintptr(unsafe.Pointer(&key)), uintptr(unsafe.Pointer(&out)))
	return out, !failed(hr)
}
func enumeratePortableNamespace(key string, route portableRoute) (model.NamespaceListing, map[string]portableRoute) {
	fail := func(err error) (model.NamespaceListing, map[string]portableRoute) {
		return model.NamespaceListing{Error: err.Error(), Title: route.Name, ParentKey: route.ParentKey}, nil
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if hr, _, _ := pCoInitialize.Call(0, 2); failed(hr) {
		return fail(fmt.Errorf("Portable device COM unavailable"))
	}
	defer pCoUninitialize.Call()
	m, e := portableCOM(wpdManagerClass, wpdManagerIID)
	if e != nil {
		return fail(e)
	}
	defer com(m, 2)
	ids, e := portableManagerIDs(m)
	if e != nil {
		return fail(e)
	}
	list := model.NamespaceListing{Title: route.Name, ParentKey: route.ParentKey}
	children := map[string]portableRoute{}
	seen := map[string]bool{}
	if key == model.PortableNamespace {
		for _, id := range ids {
			rowID := model.NamespaceID(key, id)
			if seen[rowID] {
				continue
			}
			seen[rowID] = true
			name := portableFriendlyName(m, id)
			if name == "" {
				name = "Portable device"
			}
			list.Rows = append(list.Rows, model.NamespaceItem{ID: rowID, Name: name, Kind: "Portable device", Dir: true})
			children[model.PortableFolderPrefix+rowID] = portableRoute{Device: id, Object: "DEVICE", Name: name, ParentKey: key}
		}
		return list, children
	}
	if route.Device == "" || route.Object == "" {
		return fail(fmt.Errorf("Device route unavailable; select it again"))
	}
	found := false
	for _, id := range ids {
		if id == route.Device {
			found = true
			break
		}
	}
	if !found {
		return fail(fmt.Errorf("Portable device disconnected; refresh devices"))
	}
	client, e := portableCOM(wpdValuesClass, wpdValuesIID)
	if e != nil {
		return fail(e)
	}
	defer com(client, 2)
	// Strict read-only access: never retry with default read/write access.
	if hr := com(client, 9, uintptr(unsafe.Pointer(&wpdClientAccess)), 0x80000000); failed(hr) {
		return fail(fmt.Errorf("Cannot request read-only device access"))
	}
	app, _ := windows.UTF16PtrFromString("WinGo Files (read only)")
	if hr := com(client, 7, uintptr(unsafe.Pointer(&wpdClientName)), uintptr(unsafe.Pointer(app))); failed(hr) {
		return fail(fmt.Errorf("Cannot initialize read-only device client"))
	}
	device, e := portableCOM(wpdDeviceClass, wpdDeviceIID)
	if e != nil {
		return fail(e)
	}
	defer com(device, 2)
	id, e := windows.UTF16PtrFromString(route.Device)
	if e != nil {
		return fail(e)
	}
	if hr := com(device, 3, uintptr(unsafe.Pointer(id)), client); failed(hr) {
		return fail(fmt.Errorf("Read-only device connection rejected; unlock device or enable file transfer"))
	}
	defer com(device, 8)
	var content uintptr
	if hr := com(device, 5, uintptr(unsafe.Pointer(&content))); failed(hr) || content == 0 {
		return fail(fmt.Errorf("Portable device content unavailable"))
	}
	defer com(content, 2)
	var props uintptr
	if hr := com(content, 4, uintptr(unsafe.Pointer(&props))); failed(hr) || props == 0 {
		return fail(fmt.Errorf("Portable object properties unavailable"))
	}
	defer com(props, 2)
	keys, e := portableCOM(wpdKeysClass, wpdKeysIID)
	if e != nil {
		return fail(e)
	}
	defer com(keys, 2)
	for _, k := range []propertyKey{wpdObjectType, wpdObjectName, wpdObjectFileName, wpdFunctionalCategory, wpdObjectParent, wpdObjectUnique, wpdObjectSize} {
		if hr := com(keys, 5, uintptr(unsafe.Pointer(&k))); failed(hr) {
			return fail(fmt.Errorf("Cannot limit portable metadata request"))
		}
	}
	parent, e := windows.UTF16PtrFromString(route.Object)
	if e != nil {
		return fail(e)
	}
	// Re-check a clicked object's type, parent, and persistent identity when
	// available. Object IDs can change after a device reconnects.
	if route.Object != "DEVICE" {
		var metadata uintptr
		hr := com(props, 5, uintptr(unsafe.Pointer(parent)), keys, uintptr(unsafe.Pointer(&metadata)))
		if failed(hr) || metadata == 0 {
			if metadata != 0 {
				com(metadata, 2)
			}
			return fail(fmt.Errorf("Device folder changed; refresh"))
		}
		kind, kOK := portableGetGUID(metadata, wpdObjectType)
		cat, cOK := portableGetGUID(metadata, wpdFunctionalCategory)
		actualParent := portableGetRawString(metadata, wpdObjectParent)
		actualUnique := portableGetRawString(metadata, wpdObjectUnique)
		com(metadata, 2)
		if !kOK || actualParent != route.Parent || (route.Unique != "" && actualUnique != route.Unique) || !(kind == wpdFolderType || kind == wpdFunctionalType && cOK && cat == wpdStorageCategory) {
			return fail(fmt.Errorf("Device folder identity changed; refresh"))
		}
	}
	var en uintptr
	if hr := com(content, 3, 0, uintptr(unsafe.Pointer(parent)), 0, uintptr(unsafe.Pointer(&en))); failed(hr) || en == 0 {
		return fail(fmt.Errorf("Portable folder unavailable"))
	}
	defer com(en, 2)
	deadline := time.Now().Add(5 * time.Second)
	// Immediate children only, never recursive or media transfer. At the
	// device root expose storage objects, not contacts/services.
	for reads := 0; reads < 256; reads++ {
		if time.Now().After(deadline) {
			list.Partial = true
			break
		}
		var p *uint16
		var n uint32
		hr := com(en, 3, 1, uintptr(unsafe.Pointer(&p)), uintptr(unsafe.Pointer(&n)))
		obj := portableString(p, 4096)
		if p != nil {
			pCoTaskMemFree.Call(uintptr(unsafe.Pointer(p)))
		}
		if failed(hr) {
			list.Partial = true
			break
		}
		if n == 0 {
			break
		}
		if n != 1 || obj == "" || obj == route.Object {
			list.Partial = true
			continue
		}
		rowID := model.NamespaceID(key, obj)
		if seen[rowID] {
			continue
		}
		seen[rowID] = true
		oid, _ := windows.UTF16PtrFromString(obj)
		var val uintptr
		if hr := com(props, 5, uintptr(unsafe.Pointer(oid)), keys, uintptr(unsafe.Pointer(&val))); failed(hr) || val == 0 {
			if val != 0 {
				com(val, 2)
			}
			list.Partial = true
			continue
		}
		kind, ok := portableGetGUID(val, wpdObjectType)
		name := portableGetString(val, wpdObjectName)
		rawFileName := portableGetRawString(val, wpdObjectFileName)
		fileName := portableLabel(rawFileName)
		cat, catOK := portableGetGUID(val, wpdFunctionalCategory)
		actualParent := portableGetRawString(val, wpdObjectParent)
		unique := portableGetRawString(val, wpdObjectUnique)
		var size uint64
		sizeKnown := !failed(com(val, 14, uintptr(unsafe.Pointer(&wpdObjectSize)), uintptr(unsafe.Pointer(&size))))
		com(val, 2)
		if !ok || actualParent != route.Object {
			list.Partial = true
			continue
		}
		storage := kind == wpdFunctionalType && catOK && cat == wpdStorageCategory
		dir := storage || kind == wpdFolderType
		if route.Object == "DEVICE" && !storage {
			continue
		}
		if kind == wpdFunctionalType && !storage {
			continue
		}
		if !dir && fileName != "" {
			name = fileName
		}
		if name == "" {
			list.Partial = true
			continue
		}
		label := "File metadata"
		if dir {
			label = "Folder"
		}
		if storage {
			label = "Storage"
		}
		copyable := !dir && unique != "" && rawFileName == fileName && fileName != "" && sizeKnown && size <= model.PortableCopyLimit && portableSafeName(fileName)
		list.Rows = append(list.Rows, model.NamespaceItem{ID: rowID, Name: name, Kind: label, Dir: dir, Size: size, SizeKnown: !dir && sizeKnown, PortableCopyable: copyable})
		if copyable {
			children[model.PortableFilePrefix+rowID] = portableRoute{Device: route.Device, Object: obj, Name: fileName, Parent: actualParent, Unique: unique, ParentKey: key, Size: size, Copyable: true}
		}
		if dir {
			children[model.PortableFolderPrefix+rowID] = portableRoute{Device: route.Device, Object: obj, Name: name, Parent: actualParent, Unique: unique, ParentKey: key}
		}
		if reads == 255 {
			list.Partial = true
		}
	}
	return list, children
}
