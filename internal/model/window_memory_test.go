package model

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWindowMemoryFit(t *testing.T) {
	work := Bounds{0, 40, 1920, 1080}
	normal := Bounds{100, 100, 1300, 900}
	s, ok := ObserveWindowMemory(normal, work, "DISPLAY1", 96, false)
	if !ok {
		t.Fatal("normal save rejected")
	}
	if b, ok := FitWindowMemory(s, work, "display1", 96, 690, 440); !ok || b != normal {
		t.Fatal("same monitor not preserved", b)
	}
	// Taskbar/work area change, not a screen/workspace-coordinate mixup.
	if b, ok := FitWindowMemory(s, Bounds{0, 60, 1920, 1080}, "DISPLAY1", 96, 690, 440); !ok || b != (Bounds{100, 120, 1300, 920}) {
		t.Fatal("work area drift", b)
	}
	// DPI increase, negative-coordinate monitor, old monitor unavailable.
	small := Bounds{-1280, 0, 0, 720}
	if b, ok := FitWindowMemory(s, small, "DISPLAY2", 144, 1035, 660); !ok || b != small {
		t.Fatal("oversized window not clamped", b)
	}
	large := Bounds{-2560, -100, 0, 1500}
	if b, ok := FitWindowMemory(s, large, "DISPLAY2", 144, 1035, 660); !ok || b != (Bounds{-2180, 100, -380, 1300}) {
		t.Fatal("different monitor not centered", b)
	}
	if b, ok := FitWindowMemory(s, large, "DISPLAY1", 144, 1035, 660); !ok || b != (Bounds{-2410, -10, -610, 1190}) {
		t.Fatal("DPI or negative monitor scaling wrong", b)
	}
	s.X = 32768
	s.Y = -32768
	s.W = 200
	s.H = 150
	if b, ok := FitWindowMemory(s, work, "DISPLAY1", 96, 690, 440); !ok || b != (Bounds{1230, 40, 1920, 480}) {
		t.Fatal("minimum/clamping wrong", b)
	}
}
func TestWindowMemoryStorage(t *testing.T) {
	path := filepath.Join(t.TempDir(), "windows", "files.json")
	s := WindowMemory{Version: 1, Monitor: "DISPLAY1", W: 1200, H: 800, DPI: 96, Maximized: true}
	if e := SaveWindowMemory(path, s); e != nil {
		t.Fatal(e)
	}
	if got, e := LoadWindowMemory(path); e != nil || got != s {
		t.Fatal(got, e)
	}
	s.Maximized = false
	s.X = 42
	if e := SaveWindowMemory(path, s); e != nil {
		t.Fatal(e)
	}
	if got, e := LoadWindowMemory(path); e != nil || got != s {
		t.Fatal("update", got, e)
	}
	s.DPI = 0
	if e := SaveWindowMemory(path, s); e == nil {
		t.Fatal("invalid save accepted")
	}
	if e := os.WriteFile(path, make([]byte, 4097), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e := LoadWindowMemory(path); e == nil {
		t.Fatal("oversized state accepted")
	}
	if _, ok := ObserveWindowMemory(Bounds{-32000, -32000, -31500, -31500}, Bounds{0, 0, 1920, 1080}, "DISPLAY1", 96, false); ok {
		t.Fatal("minimized sentinel saved")
	}
	for _, bad := range []string{"Capture", "Clipboard", "../../settings", "", "foo"} {
		if WindowMemoryKey(bad) != "" {
			t.Fatal("unapproved window key", bad)
		}
	}
}
