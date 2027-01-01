package model

import "testing"

func TestDockDropExactVisibleSlots(t *testing.T) {
	s := New(t.TempDir())
	s.Surface = SurfacePreview
	for _, size := range [][2]float64{{1366, 768}, {900, 600}, {650, 500}, {420, 500}} {
		d, visible, _ := s.DockPresentation(size[0], size[1])
		for i, slot := range d.Slots {
			name, _, ok := s.DockDropAppAt(size[0], size[1], slot.X+slot.W/2, slot.Y+slot.H/2)
			j := i - 1
			if d.Search {
				j--
			}
			if j >= 0 && j < len(visible) && !(d.Overflow && i == len(d.Slots)-1) {
				if !ok || name != visible[j] {
					t.Fatal(size, i, name, visible)
				}
			} else if ok {
				t.Fatal("non-app accepted", size, i, name)
			}
		}
		if _, _, ok := s.DockDropAppAt(size[0], size[1], size[0]/2, 10); ok {
			t.Fatal("accepted outside dock")
		}
	}
}
func TestDockDropRejectCommandHosts(t *testing.T) {
	for _, v := range []string{"cmd.exe", "C:\\Windows\\System32\\rundll32.exe", "PowerShell.EXE", "mshta.exe", "bad.bat", "python.exe"} {
		if SafeDropAppExe(v) {
			t.Fatal(v)
		}
	}
	for _, v := range []string{"setup.msi", "run.cmd", "target.lnk", "thing.ps1", "x.exe"} {
		if SafeExternalDropFile(v) {
			t.Fatal(v)
		}
	}
	for _, v := range []string{"Notes.txt", "cover.png", "report.pdf", "project.md"} {
		if !SafeExternalDropFile(v) {
			t.Fatal(v)
		}
	}
}

func TestNoNativeDockDropTargets(t *testing.T) {
	s := New(t.TempDir())
	s.Surface = SurfaceDock
	d, _, _ := s.DockPresentation(1366, 768)
	for _, slot := range d.Slots {
		if _, _, ok := s.DockDropAppAt(1366, 768, slot.X+slot.W/2, slot.Y+slot.H/2); ok {
			t.Fatal("invisible native dock still accepts file drops", slot)
		}
	}
}
