//go:build windows && amd64

package native

import (
	"errors"
	"fmt"
	"io"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var wpdDefaultResource = propertyKey{wpdGUID("e81e79be-34f0-41bf-b53f-f1a06ae87842"), 0}

type portableStream uintptr

func (s portableStream) Read(buf []byte) (int, error) {
	if len(buf) == 0 {
		return 0, nil
	}
	var n uint32
	hr := com(uintptr(s), 3, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), uintptr(unsafe.Pointer(&n)))
	if failed(hr) || n > uint32(len(buf)) {
		return 0, fmt.Errorf("Device stream read failed (0x%08x)", uint32(hr))
	}
	if hr == 1 || n == 0 {
		return int(n), io.EOF
	}
	return int(n), nil
}

// Only an explicit copy action opens a read-only resource stream. Require
// persistent identity, unchanged parent, original filename, and exact size.
func copyPortableFile(r portableRoute, folder string, job *liveFileProgress) error {
	if !r.Copyable || r.Unique == "" || r.Parent == "" || !portableSafeName(r.Name) {
		return errors.New("Device file identity unavailable")
	}
	defer recycleQuietThread()()
	if hr, _, _ := pCoInitialize.Call(0, 2); failed(hr) {
		return errors.New("Portable device COM unavailable")
	}
	defer pCoUninitialize.Call()
	m, e := portableCOM(wpdManagerClass, wpdManagerIID)
	if e != nil {
		return e
	}
	defer com(m, 2)
	ids, e := portableManagerIDs(m)
	if e != nil {
		return e
	}
	found := false
	for _, id := range ids {
		if id == r.Device {
			found = true
			break
		}
	}
	if !found {
		return errors.New("Portable device disconnected")
	}
	client, e := portableCOM(wpdValuesClass, wpdValuesIID)
	if e != nil {
		return e
	}
	defer com(client, 2)
	if failed(com(client, 9, uintptr(unsafe.Pointer(&wpdClientAccess)), 0x80000000)) {
		return errors.New("Cannot request read-only device access")
	}
	app, _ := windows.UTF16PtrFromString("WinGo Files (read only)")
	if failed(com(client, 7, uintptr(unsafe.Pointer(&wpdClientName)), uintptr(unsafe.Pointer(app)))) {
		return errors.New("Cannot initialize device client")
	}
	dev, e := portableCOM(wpdDeviceClass, wpdDeviceIID)
	if e != nil {
		return e
	}
	defer com(dev, 2)
	id, e := windows.UTF16PtrFromString(r.Device)
	if e != nil {
		return e
	}
	if failed(com(dev, 3, uintptr(unsafe.Pointer(id)), client)) {
		return errors.New("Read-only device connection rejected")
	}
	defer com(dev, 8)
	var content, props uintptr
	if failed(com(dev, 5, uintptr(unsafe.Pointer(&content)))) || content == 0 {
		return errors.New("Device content unavailable")
	}
	defer com(content, 2)
	if failed(com(content, 4, uintptr(unsafe.Pointer(&props)))) || props == 0 {
		return errors.New("Device properties unavailable")
	}
	defer com(props, 2)
	keys, e := portableCOM(wpdKeysClass, wpdKeysIID)
	if e != nil {
		return e
	}
	defer com(keys, 2)
	for _, k := range []propertyKey{wpdObjectType, wpdObjectFileName, wpdObjectParent, wpdObjectUnique, wpdObjectSize} {
		if failed(com(keys, 5, uintptr(unsafe.Pointer(&k)))) {
			return errors.New("Cannot limit device metadata")
		}
	}
	obj, e := windows.UTF16PtrFromString(r.Object)
	if e != nil {
		return e
	}
	var v uintptr
	if failed(com(props, 5, uintptr(unsafe.Pointer(obj)), keys, uintptr(unsafe.Pointer(&v)))) || v == 0 {
		return errors.New("Device file changed; refresh")
	}
	defer com(v, 2)
	typ, ok := portableGetGUID(v, wpdObjectType)
	var size uint64
	if !ok || typ == wpdFolderType || typ == wpdFunctionalType || portableGetRawString(v, wpdObjectFileName) != r.Name || portableGetRawString(v, wpdObjectParent) != r.Parent || portableGetRawString(v, wpdObjectUnique) != r.Unique || failed(com(v, 14, uintptr(unsafe.Pointer(&wpdObjectSize)), uintptr(unsafe.Pointer(&size)))) || size != r.Size {
		return errors.New("Device file changed; refresh")
	}
	var resources, stream uintptr
	if failed(com(content, 5, uintptr(unsafe.Pointer(&resources)))) || resources == 0 {
		return errors.New("Device resources unavailable")
	}
	defer com(resources, 2)
	var optimal uint32
	// STGM_READ (0), WPD_RESOURCE_DEFAULT.
	if failed(com(resources, 5, uintptr(unsafe.Pointer(obj)), uintptr(unsafe.Pointer(&wpdDefaultResource)), 0, uintptr(unsafe.Pointer(&optimal)), uintptr(unsafe.Pointer(&stream)))) || stream == 0 {
		return errors.New("Device did not expose a readable file stream")
	}
	defer com(stream, 2)
	return publishPortableCopy(folder, r.Name, r.Size, portableStream(stream), job, time.Now().Add(30*time.Minute))
}
