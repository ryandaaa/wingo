//go:build windows

package native

import "testing"

func TestWindowsTrayCopySystemIconOwnsOnlyCopy(t *testing.T) {
	// A shared Windows application icon: LoadIconW's handle is not ours to
	// destroy. The adapter must copy and destroy only its own temporary icon.
	const idiApplication = 32512
	icon, _, _ := pLoadIcon.Call(0, idiApplication)
	if icon == 0 {
		t.Skip("system icon unavailable")
	}
	raw := uint32(icon)
	if trayWireHandle(raw) != icon {
		t.Skip("not a canonical 32-bit icon handle")
	}
	for i := 0; i < 2; i++ {
		im := copyWindowsTrayBitmap(raw)
		if im == nil || im.Bounds().Dx() != 48 || im.Bounds().Dy() != 48 {
			t.Fatal("local bitmap copy failed")
		}
	}
	if copyWindowsTrayBitmap(0) != nil {
		t.Fatal("zero icon not rejected")
	}
	if _, _, ok := probeWindowsTrayOwner(0); ok {
		t.Fatal("zero HWND not rejected")
	}
}
