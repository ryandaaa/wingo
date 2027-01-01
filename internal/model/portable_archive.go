package model

import (
	"path/filepath"
	"strings"
)

// This list routes an explicit Open in 7-Zip action. The independent 7-Zip
// application validates the actual archive. It is not a claim that WinGo's
// internal ZIP reader understands these formats.
func IsPortableArchive(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".001", ".7z", ".arj", ".bz2", ".bzip2", ".cab", ".cpio", ".deb", ".dmg", ".fat", ".gz", ".gzip", ".hfs", ".iso", ".lha", ".lzh", ".lzma", ".ntfs", ".rar", ".rpm", ".squashfs", ".swm", ".tar", ".taz", ".tbz", ".tbz2", ".tgz", ".tpz", ".txz", ".vhd", ".wim", ".xar", ".xz", ".z", ".zip":
		return true
	default:
		return false
	}
}

// Preserve existing user pin order, migrating only the former built-in app.
func migrateArchivePins(items []string) []string {
	out := append([]string(nil), items...)
	for i, n := range out {
		if n == "Archives" {
			out[i] = "7-Zip"
		}
	}
	return out
}
