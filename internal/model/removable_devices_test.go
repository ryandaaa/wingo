package model

import "testing"

func ejectFixture() RemovableInventory {
	system := PhysicalDisk{Number: 0, NumberKnown: true, Name: "System", Chain: []RemovableNode{{ID: `SCSI\SYSTEM`, Service: "disk", CapabilitiesKnown: true}, {ID: `PCI\SYSTEM`, Service: "stornvme", CapabilitiesKnown: true}}}
	usb := PhysicalDisk{Number: 1, NumberKnown: true, Name: "External storage", Chain: []RemovableNode{{ID: `USBSTOR\DISK1`, Service: "disk", CapabilitiesKnown: true}, {ID: `USB\VID_1234&PID_5678\SERIAL`, Service: "USBSTOR", Capabilities: removableCap, CapabilitiesKnown: true}, {ID: `USB\ROOT_HUB`, Service: "USBHUB3", CapabilitiesKnown: true}}}
	return RemovableInventory{Complete: true, SystemDrive: `C:\`, Disks: []PhysicalDisk{system, usb}, Volumes: []MountedVolume{{Drive: `C:\`, VolumeID: "volume-system", Disks: []uint32{0}}, {Drive: `E:\`, VolumeID: "volume-usb", Disks: []uint32{1}}}}
}
func TestEjectCandidateExactStorageGroup(t *testing.T) {
	i := ejectFixture()
	i.Volumes = append(i.Volumes, MountedVolume{Drive: `F:\`, VolumeID: "volume-usb2", Disks: []uint32{1}})
	c, complete := PlanEjectCandidates(i)
	if !complete || len(c) != 1 || len(c[0].Drives) != 2 || c[0].Drives[0] != `E:\` || c[0].Token == "" {
		t.Fatal(c, complete)
	}
	token := c[0].Token
	i.Volumes[2].VolumeID = "replacement-volume"
	c, complete = PlanEjectCandidates(i)
	if !complete || len(c) != 1 || c[0].Token == token {
		t.Fatal("changed volume inherited approval")
	}
	// System disk must remain protected even if its device reports removable.
	i.Disks[0].Chain[0].Capabilities = removableCap
	c, complete = PlanEjectCandidates(i)
	if !complete || len(c) != 1 || c[0].DiskNumbers[0] != 1 {
		t.Fatal("system device offered", c)
	}
}
func TestEjectCandidateRefusesAmbiguity(t *testing.T) {
	for _, modify := range []func(*RemovableInventory){
		func(i *RemovableInventory) { i.Complete = false },
		func(i *RemovableInventory) { i.Volumes = i.Volumes[1:] },
		func(i *RemovableInventory) { i.Disks[0].NumberKnown = false },
		func(i *RemovableInventory) { i.Disks[1].Number = 0 },
		func(i *RemovableInventory) { i.Volumes[1].Disks = []uint32{9} },
	} {
		i := ejectFixture()
		modify(&i)
		if c, ok := PlanEjectCandidates(i); ok || len(c) != 0 {
			t.Fatal("incomplete mapping used", c, ok)
		}
	}
	for _, modify := range []func(*RemovableInventory){
		func(i *RemovableInventory) { i.Volumes[1].Disks = []uint32{0, 1} },
		func(i *RemovableInventory) { i.Disks[1].Chain[1].Service = "USBHUB3" },
		func(i *RemovableInventory) { i.Disks[1].Chain[1].Service = "usbccgp" },
		func(i *RemovableInventory) { i.Disks[1].Chain[1].Capabilities |= dockDeviceCap },
		func(i *RemovableInventory) { i.Disks[1].Chain[1].Capabilities |= surpriseRemovalCap },
		func(i *RemovableInventory) { i.Disks[1].Chain[1].CapabilitiesKnown = false },
		func(i *RemovableInventory) { i.Disks[0].Chain = append(i.Disks[0].Chain[:1], i.Disks[1].Chain[1:]...) },
	} {
		i := ejectFixture()
		modify(&i)
		if c, _ := PlanEjectCandidates(i); len(c) != 0 {
			t.Fatal("unsafe candidate selected", c)
		}
	}
}
