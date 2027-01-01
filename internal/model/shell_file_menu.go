package model

import (
	"path/filepath"
	"strings"
)

// Shell handoff is a single explicit ordinary item, never a virtual
// namespace, sandbox sample, duplicate selection, or unverified link.
func (s *State) ShellFileEntry() (Entry, bool) {
	e := &s.Explorer
	if !s.NativeMode || s.Window != "Files" || !e.ReadOnly || e.FindLocked || e.NamespaceKey() != "" || e.Tab().Special != "" || s.FileJob.Active {
		return Entry{}, false
	}
	paths := e.SelectedPaths()
	if len(paths) != 1 {
		return Entry{}, false
	}
	item, ok := e.EntryAt(paths[0])
	return item, ok && item.InfoKnown && !item.Link
}
func CanOpenWith(item Entry) bool {
	if item.Dir || item.Link || !item.InfoKnown {
		return false
	}
	switch strings.ToLower(filepath.Ext(item.Path)) {
	case "", ".exe", ".com", ".bat", ".cmd", ".ps1", ".msi", ".msp", ".scr", ".lnk", ".url", ".reg", ".vbs", ".js", ".jse", ".wsf", ".wsh", ".hta", ".cpl", ".dll", ".sys":
		return false
	}
	return true
}
