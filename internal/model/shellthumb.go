package model

import (
	"path/filepath"
	"strings"
)

// ShellCacheCandidate limits optional cached Windows previews to ordinary
// user-visible document/image/video formats. No executable, shortcut, or
// arbitrary shell handler is requested from directory scrolling. The native
// implementation must additionally reject network drives and revalidate the
// actual metadata before/after an INCACHEONLY lookup.
func ShellCacheCandidate(root string, v Entry) bool {
	if v.Dir || v.Link || !v.InfoKnown || v.Size < 1 || !Inside(root, v.Path) {
		return false
	}
	ext := strings.ToLower(filepath.Ext(v.Path))
	if ext != strings.ToLower(filepath.Ext(v.Name)) {
		return false
	}
	switch ext {
	case ".pdf", ".docx", ".pptx", ".xlsx", ".odt", ".odp", ".ods",
		".png", ".jpg", ".jpeg", ".gif", ".bmp", ".webp", ".heic", ".heif", ".tif", ".tiff", ".svg",
		".mp4", ".mkv", ".avi", ".mov", ".webm", ".m4v", ".wmv":
		return true
	}
	return false
}
