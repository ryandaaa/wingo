package model

import (
	"crypto/sha256"
	"fmt"
	"sort"
	"strings"
)

type InventoryDevice struct {
	ID, Name, Class, Manufacturer, Location, Instance, Driver string
	Known, Started                                            bool
	Problem                                                   uint32
}
type InventorySnapshot struct {
	Devices []InventoryDevice
	Error   string
	Partial bool
}
type InventoryState struct {
	Snapshot                        InventorySnapshot
	Loading                         bool
	Query, Class, Selection, Status string
	Scroll, ClassScroll             int
	Progress                        int
}

func DeviceIdentifier(instance string) string {
	sum := sha256.Sum256([]byte(strings.ToUpper(instance)))
	return fmt.Sprintf("%x", sum[:12])
}
func (v InventoryDevice) StatusLabel() string {
	if !v.Known {
		return "Unknown"
	}
	if v.Problem == 22 {
		return "Disabled"
	}
	if v.Problem != 0 {
		return fmt.Sprintf("Problem %d", v.Problem)
	}
	if v.Started {
		return "Started"
	}
	return "Present"
}
func (s InventoryState) Filtered() []InventoryDevice {
	q := strings.Fields(strings.ToLower(s.Query))
	var out []InventoryDevice
	for _, d := range s.Snapshot.Devices {
		if s.Class != "" && s.Class != d.Class {
			continue
		}
		v := strings.ToLower(d.Name + " " + d.Class + " " + d.Manufacturer + " " + d.Instance)
		ok := true
		for _, term := range q {
			if !strings.Contains(v, term) {
				ok = false
				break
			}
		}
		if ok {
			out = append(out, d)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name) })
	return out
}
func (s InventoryState) Classes() []string {
	m := map[string]bool{}
	var out []string
	for _, v := range s.Snapshot.Devices {
		if !m[v.Class] {
			m[v.Class] = true
			out = append(out, v.Class)
		}
	}
	sort.Strings(out)
	return out
}
func (s InventoryState) Selected() (InventoryDevice, bool) {
	for _, v := range s.Snapshot.Devices {
		if v.ID != "" && v.ID == s.Selection {
			return v, true
		}
	}
	return InventoryDevice{}, false
}
func (s *InventoryState) Apply(v InventorySnapshot) {
	s.Snapshot = v
	s.Loading = false
	if _, ok := s.Selected(); !ok {
		s.Selection = ""
	}
	if s.Class != "" {
		found := false
		for _, c := range s.Classes() {
			if c == s.Class {
				found = true
			}
		}
		if !found {
			s.Class = ""
		}
	}
}
