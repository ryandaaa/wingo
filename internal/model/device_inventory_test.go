package model

import "testing"

func TestDeviceInventorySelectionAndFiltering(t *testing.T) {
	a := InventoryDevice{ID: DeviceIdentifier("PCI\\A"), Name: "Wireless adapter", Class: "Net", Known: true, Started: true}
	b := InventoryDevice{ID: DeviceIdentifier("USB\\B"), Name: "Keyboard", Class: "Keyboard", Known: true, Problem: 22}
	s := InventoryState{Snapshot: InventorySnapshot{Devices: []InventoryDevice{a, b}}}
	if len(s.Classes()) != 2 || a.StatusLabel() != "Started" || b.StatusLabel() != "Disabled" {
		t.Fatal(s.Classes(), a.StatusLabel(), b.StatusLabel())
	}
	s.Query = "wireless"
	if len(s.Filtered()) != 1 || s.Filtered()[0].ID != a.ID {
		t.Fatal(s.Filtered())
	}
	s.Class = "Keyboard"
	if len(s.Filtered()) != 0 {
		t.Fatal("category ignored")
	}
	s.Selection = b.ID
	s.Apply(InventorySnapshot{Devices: []InventoryDevice{a}})
	if s.Selection != "" || s.Class != "" {
		t.Fatal("stale selection", s)
	}
	if (InventoryDevice{}).StatusLabel() != "Unknown" {
		t.Fatal("unknown not distinguished")
	}
}
