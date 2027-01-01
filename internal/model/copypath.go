package model

import (
	"path/filepath"
	"strings"
	"unicode"
)

// Copy path is text, not CF_HDROP. Use exact rooted paths, quoted so that
// spaces stay intact when pasted into a terminal or document.
func CopyPathText(root string, paths []string) (string, bool) {
	if len(paths) == 0 || len(paths) > 128 {
		return "", false
	}
	var out strings.Builder
	for i, p := range paths {
		if !filepath.IsAbs(p) || !Inside(root, p) || strings.ContainsRune(p, '"') || strings.IndexFunc(p, unicode.IsControl) >= 0 || len(p) > 32767 {
			return "", false
		}
		if i > 0 {
			out.WriteString("\r\n")
		}
		out.WriteByte('"')
		out.WriteString(p)
		out.WriteByte('"')
		if out.Len() > 65536 {
			return "", false
		}
	}
	return out.String(), true
}
func (s *State) SelectedCopyPathText() (string, bool) {
	if s.Window != "Files" || s.Explorer.NamespaceKey() != "" {
		return "", false
	}
	if s.FolderFindActive() {
		if p, ok := s.SelectedFolderFind(); ok {
			return CopyPathText(s.Explorer.Root, []string{p})
		}
		return "", false
	}
	return CopyPathText(s.Explorer.Root, s.Explorer.SelectedPaths())
}
