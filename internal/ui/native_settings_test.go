package ui

import (
	"github.com/ryandaaa/wingo/internal/model"
	"testing"
)

func TestNativeSettingsVisibleInQuickAndBluetooth(t *testing.T) {
	s := model.New(t.TempDir())
	s.Surface = model.SurfaceDock
	s.NativeMode = true
	s.OverlayBrutal = true
	s.BrutalActive = true
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	s.Panel = "Quick"
	f := e.Render(s, 1366, 768, 1)
	if hitCount(f, "system-settings:home") != 1 {
		t.Fatal("missing native Settings shortcut")
	}
	s.Panel = "Bluetooth"
	s.Devices.BluetoothDevices = []model.BluetoothDevice{{Name: "Test headphones", Paired: true}}
	f = e.Render(s, 1366, 768, 1)
	if hitCount(f, "system-settings:bluetooth") < 2 {
		t.Fatal("missing native reconnect handoff")
	}
}
