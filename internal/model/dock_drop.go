package model

import (
	"path/filepath"
	"strings"
)

// DockDropAppAt shares the exact visible dock layout, excluding Start,
// Search, overflow and tray. Coordinates are logical pixels.
func (s *State) DockDropAppAt(w, h, x, y float64) (string, Rect, bool) {
	if !s.UsesBottomDock() {
		return "", Rect{}, false
	}
	d, visible, _ := s.DockPresentation(w, h)
	first := 1
	if d.Search {
		first++
	}
	for i, name := range visible {
		slot := first + i
		if slot >= len(d.Slots) {
			break
		}
		if d.Overflow && slot == len(d.Slots)-1 {
			break
		}
		q := d.Slots[slot]
		if q.Contains(x, y) {
			return name, q, true
		}
	}
	return "", Rect{}, false
}

func SafeExternalDropFile(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".exe", ".com", ".msi", ".msp", ".scr", ".dll", ".cpl", ".lnk", ".url", ".cmd", ".bat", ".ps1", ".psm1", ".vbs", ".vbe", ".jse", ".wsf", ".wsh", ".hta", ".reg", ".inf", ".appref-ms":
		return false
	}
	return true
}
func SafeDropAppExe(name string) bool {
	if !strings.EqualFold(filepath.Ext(name), ".exe") {
		return false
	}
	base := strings.ToLower(filepath.Base(strings.ReplaceAll(name, "\\", "/")))
	switch base {
	case "cmd.exe", "powershell.exe", "pwsh.exe", "wscript.exe", "cscript.exe", "mshta.exe", "rundll32.exe", "regsvr32.exe", "reg.exe", "msiexec.exe", "control.exe", "mmc.exe", "schtasks.exe", "rundll.exe", "explorer.exe", "runas.exe", "wmic.exe", "certutil.exe", "installutil.exe", "msbuild.exe", "winget.exe", "bash.exe", "wsl.exe", "python.exe", "pythonw.exe", "node.exe", "java.exe", "javaw.exe", "perl.exe", "ruby.exe", "php.exe", "regedit.exe":
		return false
	}
	return true
}
