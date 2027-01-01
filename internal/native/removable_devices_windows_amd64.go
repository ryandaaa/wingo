//go:build windows && amd64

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

var removableSetup = windows.NewLazySystemDLL("setupapi.dll")
var removableCM = windows.NewLazySystemDLL("cfgmgr32.dll")
var pEnumDiskInterface = removableSetup.NewProc("SetupDiEnumDeviceInterfaces")
var pDiskInterfaceDetail = removableSetup.NewProc("SetupDiGetDeviceInterfaceDetailW")
var pCMDeviceID = removableCM.NewProc("CM_Get_Device_IDW")
var pCMDeviceProperty = removableCM.NewProc("CM_Get_DevNode_Registry_PropertyW")
var pCMParent = removableCM.NewProc("CM_Get_Parent")

var diskInterfaceGUID = windows.GUID{Data1: 0x53f56307, Data2: 0xb6bf, Data3: 0x11d0, Data4: [8]byte{0x94, 0xf2, 0, 0xa0, 0xc9, 0x1e, 0xfb, 0x8b}}

type storageInterfaceData struct {
	Size     uint32
	Class    windows.GUID
	Flags    uint32
	Reserved uintptr
}
type storageDevInfoData struct {
	Size     uint32
	Class    windows.GUID
	DevInst  uint32
	Reserved uintptr
}

func readCMDeviceID(node uint32) (string, bool) {
	var b [512]uint16
	if r, _, _ := pCMDeviceID.Call(uintptr(node), uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)), 0); r != 0 {
		return "", false
	}
	for i, u := range b {
		if u == 0 && i > 0 {
			return windows.UTF16ToString(b[:i]), true
		}
		if u == 0 {
			break
		}
	}
	return "", false
}
func readCMDeviceText(node, property uint32) string {
	var b [512]uint16
	n, kind := uint32(unsafe.Sizeof(b)), uint32(0)
	r, _, _ := pCMDeviceProperty.Call(uintptr(node), uintptr(property), uintptr(unsafe.Pointer(&kind)), uintptr(unsafe.Pointer(&b[0])), uintptr(unsafe.Pointer(&n)), 0)
	if r != 0 || kind != windows.REG_SZ || n < 2 || n > uint32(unsafe.Sizeof(b)) || n%2 != 0 || b[n/2-1] != 0 {
		return ""
	}
	return strings.TrimSpace(windows.UTF16ToString(b[:n/2]))
}
func readCMDeviceCapabilities(node uint32) (uint32, bool) {
	var v, kind uint32
	n := uint32(4)
	r, _, _ := pCMDeviceProperty.Call(uintptr(node), 0x10, uintptr(unsafe.Pointer(&kind)), uintptr(unsafe.Pointer(&v)), uintptr(unsafe.Pointer(&n)), 0) // CM_DRP_CAPABILITIES
	return v, r == 0 && kind == windows.REG_DWORD && n == 4
}
func observeDiskChain(node uint32) ([]model.RemovableNode, bool) {
	seen := map[uint32]bool{}
	var chain []model.RemovableNode
	for i := 0; i < 16; i++ {
		if seen[node] {
			return nil, false
		}
		seen[node] = true
		id, ok := readCMDeviceID(node)
		if !ok {
			return nil, false
		}
		caps, known := readCMDeviceCapabilities(node)
		n := model.RemovableNode{ID: id, Service: readCMDeviceText(node, 0x5), Capabilities: caps, CapabilitiesKnown: known} // CM_DRP_SERVICE
		chain = append(chain, n)
		if model.RemovableBoundary(n) {
			return chain, true
		}
		var parent uint32
		if r, _, _ := pCMParent.Call(uintptr(unsafe.Pointer(&parent)), uintptr(node), 0); r != 0 || parent == node {
			return nil, false
		}
		node = parent
	}
	return nil, false
}
func openStorageQuery(path string) (windows.Handle, error) {
	p, e := windows.UTF16PtrFromString(path)
	if e != nil {
		return 0, e
	}
	return windows.CreateFile(p, 0, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE, nil, windows.OPEN_EXISTING, 0, 0)
}
func readPhysicalDiskNumber(path string) (uint32, bool) {
	h, e := openStorageQuery(path)
	if e != nil {
		return 0, false
	}
	defer windows.CloseHandle(h)
	var b [12]byte
	var n uint32
	if e = windows.DeviceIoControl(h, 0x002d1080, nil, 0, &b[0], uint32(len(b)), &n, nil); e != nil || n > uint32(len(b)) {
		return 0, false
	}
	return decodeStorageDiskNumber(b[:n])
}
func observePhysicalDisks() ([]model.PhysicalDisk, error) {
	for _, p := range []*windows.LazyProc{pEnumDiskInterface, pDiskInterfaceDetail, pCMDeviceID, pCMDeviceProperty, pCMParent} {
		if p.Find() != nil {
			return nil, errors.New("storage device query unavailable")
		}
	}
	set, e := windows.SetupDiGetClassDevsEx(&diskInterfaceGUID, "", 0, windows.DIGCF_PRESENT|windows.DIGCF_DEVICEINTERFACE, 0, "")
	if e != nil {
		return nil, e
	}
	defer set.Close()
	var disks []model.PhysicalDisk
	for i := 0; i < 256; i++ {
		face := storageInterfaceData{Size: uint32(unsafe.Sizeof(storageInterfaceData{}))}
		r, _, err := pEnumDiskInterface.Call(uintptr(set), 0, uintptr(unsafe.Pointer(&diskInterfaceGUID)), uintptr(i), uintptr(unsafe.Pointer(&face)))
		if r == 0 {
			if errors.Is(err, windows.ERROR_NO_MORE_ITEMS) {
				return disks, nil
			}
			return nil, errors.New("disk interface enumeration incomplete")
		}
		var need uint32
		_, _, err = pDiskInterfaceDetail.Call(uintptr(set), uintptr(unsafe.Pointer(&face)), 0, 0, uintptr(unsafe.Pointer(&need)), 0)
		if !errors.Is(err, windows.ERROR_INSUFFICIENT_BUFFER) || need < 8 || need > 65536 {
			return nil, errors.New("disk interface detail unavailable")
		}
		buf := make([]uint64, (int(need)+7)/8)
		*(*uint32)(unsafe.Pointer(&buf[0])) = 8 // x64 SP_DEVICE_INTERFACE_DETAIL_DATA_W.cbSize
		info := storageDevInfoData{Size: uint32(unsafe.Sizeof(storageDevInfoData{}))}
		r, _, _ = pDiskInterfaceDetail.Call(uintptr(set), uintptr(unsafe.Pointer(&face)), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)*8), 0, uintptr(unsafe.Pointer(&info)))
		if r == 0 {
			return nil, errors.New("disk interface detail changed")
		}
		raw := unsafe.Slice((*uint16)(unsafe.Add(unsafe.Pointer(&buf[0]), 4)), int(need-4)/2)
		var path string
		for i, v := range raw {
			if v == 0 {
				path = windows.UTF16ToString(raw[:i])
				break
			}
		}
		if !strings.HasPrefix(path, `\\?\`) {
			return nil, errors.New("unverified disk interface path")
		}
		num, ok := readPhysicalDiskNumber(path)
		if !ok {
			return nil, errors.New("physical disk number unavailable")
		}
		chain, ok := observeDiskChain(info.DevInst)
		if !ok {
			return nil, errors.New("storage topology incomplete")
		}
		name := readCMDeviceText(info.DevInst, 0xd) // friendly name
		if name == "" {
			name = readCMDeviceText(info.DevInst, 0x2)
		}
		disks = append(disks, model.PhysicalDisk{Number: num, NumberKnown: true, Name: name, Chain: chain})
	}
	return nil, errors.New("physical disk enumeration limit reached")
}

func mountedVolumeID(root string) (string, error) {
	p, e := windows.UTF16PtrFromString(root)
	if e != nil {
		return "", e
	}
	var b [128]uint16
	if e = windows.GetVolumeNameForVolumeMountPoint(p, &b[0], uint32(len(b))); e != nil {
		return "", e
	}
	id := windows.UTF16ToString(b[:])
	if !strings.HasPrefix(strings.ToLower(id), `\\?\volume{`) || !strings.HasSuffix(id, `}\`) {
		return "", errors.New("unverified mounted volume ID")
	}
	return id, nil
}
func observeMountedVolume(root string) (model.MountedVolume, error) {
	id, e := mountedVolumeID(root)
	if e != nil {
		return model.MountedVolume{}, e
	}
	// Use the volume GUID rather than a potentially reassigned drive letter.
	h, e := openStorageQuery(strings.TrimSuffix(id, `\`))
	if e != nil {
		return model.MountedVolume{}, e
	}
	defer windows.CloseHandle(h)
	buf := make([]byte, 8+24*128)
	var n uint32
	if e = windows.DeviceIoControl(h, 0x00560000, nil, 0, &buf[0], uint32(len(buf)), &n, nil); e != nil || n > uint32(len(buf)) {
		return model.MountedVolume{}, errors.New("volume disk extents unavailable")
	}
	disks, ok := decodeVolumeDiskExtents(buf[:n])
	if !ok {
		return model.MountedVolume{}, errors.New("invalid volume disk extents")
	}
	if latest, e := mountedVolumeID(root); e != nil || !strings.EqualFold(id, latest) {
		return model.MountedVolume{}, errors.New("volume mount changed")
	}
	return model.MountedVolume{Drive: root, VolumeID: id, Disks: disks}, nil
}

// Read-only discovery. Incomplete observations are not passed to a removal
// API; callers may show no eject candidates instead of guessing.
func readRemovableInventory() (model.RemovableInventory, error) {
	defer recycleQuietThread()()
	var inv model.RemovableInventory
	windir, e := windows.GetWindowsDirectory()
	if e != nil {
		return inv, e
	}
	drive := strings.ToUpper(filepath.VolumeName(windir))
	if len(drive) != 2 || drive[1] != ':' {
		return inv, errors.New("system volume unavailable")
	}
	inv.SystemDrive = drive + `\`
	// A portable WinGo may itself be running from a removable drive. Its
	// executable and recovery code cannot be allowed to disappear mid-session.
	exe, e := os.Executable()
	if e != nil {
		return inv, errors.New("running executable location unavailable")
	}
	exeDrive := strings.ToUpper(filepath.VolumeName(exe))
	if len(exeDrive) != 2 || exeDrive[0] < 'A' || exeDrive[0] > 'Z' || exeDrive[1] != ':' {
		return inv, errors.New("running executable volume unavailable")
	}
	if exeDrive != drive {
		root := exeDrive + `\`
		p, _ := windows.UTF16PtrFromString(root)
		kind := windows.GetDriveType(p)
		if kind == windows.DRIVE_FIXED || kind == windows.DRIVE_REMOVABLE {
			inv.ProtectedDrives = append(inv.ProtectedDrives, root)
		} else if kind != windows.DRIVE_REMOTE {
			return inv, errors.New("running executable volume unavailable")
		}
	}

	inv.Disks, e = observePhysicalDisks()
	if e != nil {
		return inv, e
	}
	mask, e := windows.GetLogicalDrives()
	if e != nil {
		return inv, e
	}
	for i := 0; i < 26; i++ {
		if mask&(1<<i) == 0 {
			continue
		}
		root := fmt.Sprintf("%c:\\", 'A'+i)
		p, _ := windows.UTF16PtrFromString(root)
		kind := windows.GetDriveType(p)
		if kind != windows.DRIVE_FIXED && kind != windows.DRIVE_REMOVABLE {
			continue
		}
		v, e := observeMountedVolume(root)
		if e != nil {
			if kind == windows.DRIVE_REMOVABLE && (errors.Is(e, windows.ERROR_NOT_READY) || errors.Is(e, windows.ERROR_NO_MEDIA_IN_DRIVE)) {
				continue
			}
			return inv, errors.New("local volume mapping incomplete")
		}
		inv.Volumes = append(inv.Volumes, v)
	}
	// A hot plug during the scan may change the drive letter mask.
	if current, e := windows.GetLogicalDrives(); e != nil || current != mask {
		return inv, errors.New("drive list changed during observation")
	}
	inv.Complete = true
	return inv, nil
}
