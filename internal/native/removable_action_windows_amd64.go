//go:build windows && amd64

package native

import (
	"strings"
	"time"
	"unsafe"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
)

var pCMLocateDevice = removableCM.NewProc("CM_Locate_DevNodeW")
var pCMRequestEject = removableCM.NewProc("CM_Request_Device_EjectW")

// Called only from the explicitly confirmed native UI action. A fresh full
// inventory must still match the same device, disk identities and lettered
// volume GUIDs. Never force, dismount, remove a hub, or retry a veto.
func performVerifiedEject(expected model.EjectCandidate) string {
	if windows.GetCurrentProcessToken().IsElevated() {
		return "Use a normal Windows session to eject a drive"
	}
	if pCMLocateDevice.Find() != nil || pCMRequestEject.Find() != nil {
		return "Windows safe removal is unavailable"
	}
	inv, e := readRemovableInventory()
	if e != nil {
		return "Could not verify storage devices; refresh and try again"
	}
	c, ok := model.RevalidateEjectCandidate(expected, inv)
	if !ok {
		return "Device or mounted volumes changed; refresh and try again"
	}
	id, e := windows.UTF16PtrFromString(c.DeviceID)
	if e != nil {
		return "Device identity unavailable"
	}
	var node uint32
	if r, _, _ := pCMLocateDevice.Call(uintptr(unsafe.Pointer(&node)), uintptr(unsafe.Pointer(id)), 0); r != 0 {
		return "Device is no longer available"
	}
	freshID, ok := readCMDeviceID(node)
	if !ok || !strings.EqualFold(freshID, c.DeviceID) {
		return "Device identity changed; try again"
	}
	caps, known := readCMDeviceCapabilities(node)
	if !model.EjectNodeStillEligible(model.RemovableNode{ID: freshID, Service: readCMDeviceText(node, 0x5), Capabilities: caps, CapabilitiesKnown: known}) {
		return "Device is no longer eligible for safe removal"
	}
	var veto uint32
	var name [512]uint16
	r, _, _ := pCMRequestEject.Call(uintptr(node), uintptr(unsafe.Pointer(&veto)), uintptr(unsafe.Pointer(&name[0])), uintptr(len(name)), 0)
	// VetoName may contain a process or path; never include it in a message
	// or diagnostic. The user can close programs and try again explicitly.
	if r != 0 || veto != 0 {
		return "Windows refused safe eject. Close open files and try again."
	}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if mask, e := windows.GetLogicalDrives(); e == nil {
			present := false
			for _, drive := range c.Drives {
				if mask&(1<<uint(drive[0]-'A')) != 0 {
					present = true
					break
				}
			}
			if !present {
				return "Safe to remove " + c.Name
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	return "Windows accepted safe eject; wait until the drive disappears"
}
