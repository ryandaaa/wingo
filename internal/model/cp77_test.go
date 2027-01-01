package model

import (
	"path/filepath"
	"testing"
)

func TestSwitcherHoldReverseReleaseCancelAndVolume(t *testing.T) {
	var c TemporaryShellChord
	mask := ShellChordSwitch | ShellChordStart | ShellChordVolumeMute | ShellChordVolumeDown | ShellChordVolumeUp
	check := func(v uint32, down, eat bool, a ShellChordAction) {
		t.Helper()
		x, y := c.ObserveActions(v, down, false, mask)
		if x != eat || y != a {
			t.Fatalf("%x %t: %t %v wants %t %v", v, down, x, y, eat, a)
		}
	}
	check(0x09, true, false, 0)
	check(0x09, false, false, 0)
	check(0xa4, true, false, 0)
	check(0x09, true, true, ShellChordSwitch)
	check(0x09, true, true, 0)
	check(0x09, false, true, 0)
	check(0xa0, true, false, 0)
	check(0x09, true, true, ShellChordSwitchBack)
	check(0x09, false, true, 0)
	check(0xa0, false, false, 0)
	check(0xa4, false, false, ShellChordSwitchCommit)
	check(0xa4, true, false, 0)
	check(0x09, true, true, ShellChordSwitch)
	check(0x09, false, true, 0)
	check(0x1b, true, true, ShellChordSwitchCancel)
	check(0x1b, false, true, 0)
	check(0xa4, false, false, 0)
	check(0xad, true, true, ShellChordVolumeMute)
	check(0xad, true, true, 0)
	check(0xad, false, true, 0)
	check(0xaf, true, true, ShellChordVolumeUp)
	check(0xaf, true, true, ShellChordVolumeUp)
	check(0xaf, false, true, 0)
	check(0xae, true, true, ShellChordVolumeDown)
	check(0xae, false, true, 0)
	check(0x5b, true, false, 0)
	check(0x09, true, false, 0)
	check(0x09, false, false, 0)
	check(0x5b, false, false, 0)
	check(0xa2, true, false, 0)
	check(0xa4, true, false, 0)
	check(0x09, true, false, 0)
	check(0x09, false, false, 0)
	check(0xa4, false, false, 0)
	check(0xa2, false, false, 0)
	if x, y := c.ObserveActions(0xaf, true, true, mask); x || y != 0 {
		t.Fatal("injected media key captured")
	}
}
func TestSwitcherSelection(t *testing.T) {
	if SwitchWindowIndex(2, 1, 3) != 0 || SwitchWindowIndex(0, -1, 3) != 2 || SwitchWindowIndex(-1, 1, 3) != 0 || SwitchWindowIndex(-1, -1, 3) != 2 || SwitchWindowIndex(0, 1, 0) != -1 {
		t.Fatal("wrap")
	}
}
func TestDesktopRecycleDropOnlyShortcut(t *testing.T) {
	root := t.TempDir()
	s := New(root)
	s.Surface = SurfaceDesktop
	s.NativeMode = true
	entries := []Entry{{Name: "App.lnk", Path: filepath.Join(root, "App.lnk"), InfoKnown: true}, {Name: "File.txt", Path: filepath.Join(root, "File.txt"), InfoKnown: true}, {Name: "Linked.lnk", Path: filepath.Join(root, "Linked.lnk"), InfoKnown: true, Link: true}}
	s.SetDesktopFiles([]string{root}, entries, false)
	var bin Rect
	for _, r := range s.DesktopRects(1366, 768) {
		if r.ID == "bin" {
			bin = r.Rect
		}
	}
	x, y := bin.X+4, bin.Y+4
	if !s.DesktopShortcutOverBin(DesktopFileID(entries[0].Path), x, y, 1366, 768) {
		t.Fatal("shortcut rejected")
	}
	for _, id := range []string{"pc", "bin", DesktopFileID(entries[1].Path), DesktopFileID(entries[2].Path)} {
		if s.DesktopShortcutOverBin(id, x, y, 1366, 768) {
			t.Fatal("ineligible", id)
		}
	}
	if s.DesktopShortcutOverBin(DesktopFileID(entries[0].Path), 1000, 700, 1366, 768) {
		t.Fatal("outside")
	}
}

func TestDesktopRecycleDropScaledTargets(t *testing.T) {
	root := t.TempDir()
	s := New(root)
	s.Surface = SurfaceDesktop
	s.NativeMode = true
	e := Entry{Name: "App.lnk", Path: filepath.Join(root, "App.lnk"), InfoKnown: true}
	s.SetDesktopFiles([]string{root}, []Entry{e}, false)
	for _, size := range []string{"small", "large"} {
		s.DesktopIconSize = size
		for _, r := range s.DesktopRects(1366, 768) {
			if r.ID == "bin" {
				if !s.DesktopShortcutOverBin(DesktopFileID(e.Path), r.Rect.Right()-1, r.Rect.Bottom()-1, 1366, 768) {
					t.Fatal("scaled target rejected", size)
				}
				if s.DesktopShortcutOverBin(DesktopFileID(e.Path), r.Rect.Right()+1, r.Rect.Bottom()+1, 1366, 768) {
					t.Fatal("outside scaled target accepted", size)
				}
			}
		}
	}
}
