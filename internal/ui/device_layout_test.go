package ui

import (
	"encoding/base64"
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
	"testing"
)

func TestDeviceListsAndStudioRemainReachable(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	s := model.New(t.TempDir())
	s.Surface = model.SurfaceDock
	s.Devices.AudioAvailable = true
	s.Devices.Volume = 50
	for i := 0; i < 15; i++ {
		name := fmt.Sprintf("Device %d", i)
		s.Devices.AudioDetails.Outputs = append(s.Devices.AudioDetails.Outputs, model.OutputDevice{Name: name, ID: name})
		s.Devices.AudioDetails.Sessions = append(s.Devices.AudioDetails.Sessions, model.AudioSession{Name: name, ID: name, Volume: 42})
		s.Devices.WiFiNetworks = append(s.Devices.WiFiNetworks, model.WiFiNetwork{Name: name, ID: name, Profile: name, Adapter: "adapter", RawSSID: name, BSS: 1, Connectable: true, Saved: true})
		s.Devices.BluetoothDevices = append(s.Devices.BluetoothDevices, model.BluetoothDevice{Name: name, Paired: true})
		s.Devices.VPN.Profiles = append(s.Devices.VPN.Profiles, model.VPNProfile{Name: name, ID: name, State: "Not connected", CanConnect: true})
	}
	s.Devices.Radios.WiFi = model.RadioState{Known: true, CanChange: true}
	s.Devices.Radios.Bluetooth = model.RadioState{Known: true, CanChange: true}
	for _, panel := range []string{"Audio", "Wi-Fi", "Bluetooth", "VPN"} {
		s.Panel = panel
		s.PanelScroll = 0
		first := e.Render(s, 1035, 660, 1.5)
		limit := -1
		for _, r := range first.Scrolls {
			if r.Path == "@panel" {
				limit = r.Limit
			}
		}
		if limit <= 0 {
			t.Fatalf("%s did not expose scrolling", panel)
		}
		found := false
		for pos := 0; pos <= limit; pos++ {
			s.PanelScroll = pos
			f := e.Render(s, 1035, 660, 1.5)
			var bounds model.Rect
			inside := false
			for _, h := range f.Hits {
				if h.Label == "Panel" {
					bounds = h.Rect
					inside = true
					continue
				}
				if inside && (h.Rect.X < bounds.X-1 || h.Rect.Right() > bounds.Right()+1 || h.Rect.Y < bounds.Y-1 || h.Rect.Bottom() > bounds.Bottom()+1) {
					t.Fatalf("%s scroll %d hit %+v outside %+v", panel, pos, h, bounds)
				}
				switch panel {
				case "Audio":
					if h.Action == "mix:"+base64.RawURLEncoding.EncodeToString([]byte("Device 14"))+":100" {
						found = true
					}
				case "Wi-Fi":
					if h.Action == "wifi:connect:Device 14" {
						found = true
					}
				case "Bluetooth":
					if h.Label == "Device 14" {
						found = true
					}
				case "VPN":
					if h.Action == "vpn:connect:Device 14" {
						found = true
					}
				}
			}
		}
		if !found {
			t.Fatal("last row unreachable", panel)
		}
	}
	s.Surface = model.SurfaceWindow
	s.Window = "Studio"
	s.Panel = ""
	f := e.Render(s, 1035, 660, 1.5)
	limit := -1
	for _, r := range f.Scrolls {
		if r.Path == "@studio" {
			limit = r.Limit
		}
	}
	if limit <= 0 {
		t.Fatal("Studio should scroll at compact size")
	}
	found := map[string]bool{}
	for pos := 0; pos <= limit; pos++ {
		s.StudioScroll = pos
		f = e.Render(s, 1035, 660, 1.5)
		for _, h := range f.Hits {
			if h.Rect.X < 0 || h.Rect.Y < 0 || h.Rect.Right() > 691 || h.Rect.Bottom() > 441 {
				t.Fatalf("Studio out of bounds: %+v", h)
			}
			found[h.Action] = true
		}
	}
	for _, a := range []string{"theme", "motion", "radio:wifi", "radio:bluetooth", "system-settings:nightlight", "panel:Inbox", "panel:Quick", "app:Files"} {
		if !found[a] {
			t.Fatal("unreachable Studio action", a)
		}
	}
}
func TestIconMaskCacheBoundedAndStable(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	a := e.iconMask("chevron-left", 24, 24)
	if a == nil || e.iconMask("chevron-left", 24, 24) != a {
		t.Fatal("mask not reused")
	}
	if e.icons["chevron-left"] == nil || e.icons["pause"] == nil {
		t.Fatal("missing reviewed icon asset")
	}
	for i := 1; i <= 160; i++ {
		for _, n := range []string{"file", "folder", "pause", "play"} {
			e.iconMask(n, i, i)
		}
	}
	if len(e.iconMasks) > 256 || e.iconMaskBytes > 8<<20 {
		t.Fatal("unbounded cache", len(e.iconMasks), e.iconMaskBytes)
	}
}
