package model

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"
	"unicode"
)

// Read-only observations of physical storage and the mounted volumes using
// it. No device is queried for removal or ejected by this model.
type RemovableNode struct {
	ID, Service       string
	Capabilities      uint32
	CapabilitiesKnown bool
}
type PhysicalDisk struct {
	Number      uint32
	NumberKnown bool
	Name        string
	Chain       []RemovableNode // disk itself followed by verified parent nodes
}
type MountedVolume struct {
	Drive, VolumeID string
	Disks           []uint32
}
type RemovableInventory struct {
	Complete        bool
	SystemDrive     string
	ProtectedDrives []string // e.g. current portable executable volume
	Disks           []PhysicalDisk
	Volumes         []MountedVolume
}
type EjectCandidate struct {
	Token, DeviceID, Name string
	Drives                []string
	DiskNumbers           []uint32
}

const (
	removableCap       = 0x00000004
	dockDeviceCap      = 0x00000010
	surpriseRemovalCap = 0x00000080
)

func busOf(id string) string {
	b, _, _ := strings.Cut(strings.ToUpper(id), "\\")
	return b
}
func RemovableBoundary(n RemovableNode) bool {
	id, svc := strings.ToUpper(n.ID), strings.ToLower(n.Service)
	switch busOf(id) {
	case "PCI", "ACPI", "ROOT", "HTREE":
		return true
	}
	return strings.HasPrefix(id, `USB\ROOT_HUB`) || strings.HasPrefix(svc, "usbhub") || svc == "usbccgp"
}
func removableNode(chain []RemovableNode) (RemovableNode, bool) {
	for i, n := range chain {
		if i >= 4 || RemovableBoundary(n) {
			return RemovableNode{}, false
		}
		if !n.CapabilitiesKnown || n.Capabilities&dockDeviceCap != 0 {
			return RemovableNode{}, false
		}
		// Do not walk through unknown/composite/controller services to eject
		// something larger than the storage device the person selected.
		svc := strings.ToLower(n.Service)
		switch svc {
		case "disk", "usbstor", "uaspstor", "sdstor":
		default:
			return RemovableNode{}, false
		}
		if n.Capabilities&removableCap != 0 && n.Capabilities&surpriseRemovalCap == 0 {
			return n, true
		}
	}
	return RemovableNode{}, false
}
func validDriveRoot(v string) bool {
	return len(v) == 3 && v[0] >= 'A' && v[0] <= 'Z' && v[1] == ':' && v[2] == '\\'
}
func cleanDeviceName(v string) string {
	v = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return -1
		}
		return r
	}, v)
	r := []rune(strings.TrimSpace(v))
	if len(r) > 80 {
		r = r[:80]
	}
	if len(r) == 0 {
		return "Removable device"
	}
	return string(r)
}
func diskUnder(d PhysicalDisk, id string) bool {
	for _, n := range d.Chain {
		if strings.EqualFold(n.ID, id) {
			return true
		}
	}
	return false
}

// PlanEjectCandidates is deliberately stricter than a generic device list:
// incomplete disk/volume coverage, missing system volume, reused/ambiguous
// disk numbers, overlapping eject groups or a spanned volume fail closed.
// All candidates exclude every physical disk containing the system volume.
func PlanEjectCandidates(inv RemovableInventory) ([]EjectCandidate, bool) {
	if !inv.Complete || !validDriveRoot(inv.SystemDrive) || len(inv.Disks) == 0 || len(inv.Disks) > 256 || len(inv.Volumes) > 26 {
		return nil, false
	}
	disks := make(map[uint32]PhysicalDisk, len(inv.Disks))
	leafIDs := map[string]bool{}
	for _, d := range inv.Disks {
		if !d.NumberKnown || len(d.Chain) == 0 || len(d.Chain) > 16 {
			return nil, false
		}
		if _, ok := disks[d.Number]; ok {
			return nil, false
		}
		seen := map[string]bool{}
		for _, n := range d.Chain {
			id := strings.ToUpper(n.ID)
			if id == "" || len(id) > 512 || strings.ContainsAny(id, "\x00\r\n") || seen[id] {
				return nil, false
			}
			seen[id] = true
		}
		id := strings.ToUpper(d.Chain[0].ID)
		if leafIDs[id] {
			return nil, false
		}
		leafIDs[id] = true
		disks[d.Number] = d
	}
	system := map[uint32]bool{}
	protected := map[string]bool{inv.SystemDrive: true}
	for _, root := range inv.ProtectedDrives {
		if !validDriveRoot(root) {
			return nil, false
		}
		protected[root] = true
	}
	driveSeen := map[string]bool{}
	for _, v := range inv.Volumes {
		if !validDriveRoot(v.Drive) || driveSeen[v.Drive] || v.VolumeID == "" || len(v.VolumeID) > 128 || strings.ContainsAny(v.VolumeID, "\x00\r\n") || len(v.Disks) == 0 || len(v.Disks) > 128 {
			return nil, false
		}
		driveSeen[v.Drive] = true
		for _, k := range v.Disks {
			if _, ok := disks[k]; !ok {
				return nil, false
			}
			if protected[v.Drive] {
				system[k] = true
			}
		}
	}
	for root := range protected {
		if !driveSeen[root] {
			return nil, false
		}
	}
	if len(system) == 0 {
		return nil, false
	}
	names := map[string]string{}
	for _, d := range inv.Disks {
		if n, ok := removableNode(d.Chain); ok {
			id := strings.ToUpper(n.ID)
			if _, exists := names[id]; !exists {
				names[id] = cleanDeviceName(d.Name)
			}
		}
	}
	groups := map[string]map[uint32]bool{}
	memberships := map[uint32]int{}
	for id := range names {
		g := map[uint32]bool{}
		for _, d := range inv.Disks {
			if diskUnder(d, id) {
				g[d.Number] = true
				memberships[d.Number]++
			}
		}
		groups[id] = g
	}
	var out []EjectCandidate
	for id, g := range groups {
		c := EjectCandidate{DeviceID: id, Name: names[id]}
		safe := true
		for n := range g {
			if system[n] || memberships[n] != 1 {
				safe = false
				break
			}
			c.DiskNumbers = append(c.DiskNumbers, n)
		}
		if !safe || len(c.DiskNumbers) == 0 {
			continue
		}
		sort.Slice(c.DiskNumbers, func(i, j int) bool { return c.DiskNumbers[i] < c.DiskNumbers[j] })
		var volumeKeys []string
		for _, v := range inv.Volumes {
			hit, other := false, false
			for _, n := range v.Disks {
				if g[n] {
					hit = true
				} else {
					other = true
				}
			}
			if hit && other {
				safe = false
				break
			}
			if hit {
				c.Drives = append(c.Drives, v.Drive)
				volumeKeys = append(volumeKeys, v.Drive+"\x00"+strings.ToUpper(v.VolumeID))
			}
		}
		if !safe || len(c.Drives) == 0 {
			continue
		}
		sort.Strings(c.Drives)
		sort.Strings(volumeKeys)
		hash := sha256.New()
		fmt.Fprintf(hash, "%s\x00", id)
		for _, n := range c.DiskNumbers {
			fmt.Fprintf(hash, "%d\x00%s\x00", n, strings.ToUpper(disks[n].Chain[0].ID))
		}
		for _, v := range volumeKeys {
			fmt.Fprintf(hash, "%s\x00", v)
		}
		c.Token = hex.EncodeToString(hash.Sum(nil)[:16])
		out = append(out, c)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Drives[0] < out[j].Drives[0] })
	return out, true
}

// Match only the full token from a newly complete inventory, never an old
// drive letter, device number, or caller-supplied PnP instance ID.
func RevalidateEjectCandidate(expected EjectCandidate, inv RemovableInventory) (EjectCandidate, bool) {
	if expected.Token == "" || expected.DeviceID == "" {
		return EjectCandidate{}, false
	}
	candidates, complete := PlanEjectCandidates(inv)
	if !complete {
		return EjectCandidate{}, false
	}
	for _, c := range candidates {
		if c.Token == expected.Token && c.DeviceID == expected.DeviceID {
			return c, true
		}
	}
	return EjectCandidate{}, false
}

func EjectNodeStillEligible(n RemovableNode) bool {
	if RemovableBoundary(n) || !n.CapabilitiesKnown || n.Capabilities&removableCap == 0 || n.Capabilities&(dockDeviceCap|surpriseRemovalCap) != 0 {
		return false
	}
	switch strings.ToLower(n.Service) {
	case "disk", "usbstor", "uaspstor", "sdstor":
		return true
	}
	return false
}
