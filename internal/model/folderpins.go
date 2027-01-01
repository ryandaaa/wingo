package model

import (
	"path/filepath"
	"runtime"
	"strings"
	"unicode"
)

const MaxFolderPins = 32

func folderPinPath(path string) (string, bool) {
	if path == "" || len(path) > 32767 || !filepath.IsAbs(path) || strings.IndexFunc(path, unicode.IsControl) >= 0 || strings.HasPrefix(path, `\\?\`) || strings.HasPrefix(path, `\\.\`) {
		return "", false
	}
	if runtime.GOOS == "windows" {
		vol := filepath.VolumeName(path)
		if len(vol) != 2 || vol[1] != ':' || !shellSafePath(path) {
			return "", false
		}
	}
	return filepath.Clean(path), true
}
func SameFolderPin(a, b string) bool {
	return strings.EqualFold(filepath.Clean(a), filepath.Clean(b))
}
func CleanFolderPins(paths []string) []string {
	out := make([]string, 0, min(len(paths), MaxFolderPins))
	for _, p := range paths {
		p, ok := folderPinPath(p)
		if !ok {
			continue
		}
		duplicate := false
		for _, existing := range out {
			if SameFolderPin(existing, p) {
				duplicate = true
				break
			}
		}
		if !duplicate {
			out = append(out, p)
		}
		if len(out) >= MaxFolderPins {
			break
		}
	}
	return out
}
func MergeFolderPin(paths []string, path string, add bool) []string {
	paths = CleanFolderPins(paths)
	p, ok := folderPinPath(path)
	if !ok {
		return paths
	}
	for i, old := range paths {
		if SameFolderPin(old, p) {
			if add {
				return paths
			}
			return append(paths[:i], paths[i+1:]...)
		}
	}
	if add && len(paths) < MaxFolderPins {
		paths = append(paths, p)
	}
	return paths
}
func (s *State) VisibleFolderPins() []string {
	if s.Explorer.ReadOnly {
		return s.FolderPins
	}
	// The preview has a disposable sample root; never reveal or write the
	// real user's persistent folder pins from that workspace.
	var out []string
	for _, p := range s.SessionFolderPins {
		if Inside(s.Explorer.Root, p) {
			out = append(out, p)
		}
	}
	return out
}
func (s *State) HasFolderPin(path string) bool {
	for _, p := range s.VisibleFolderPins() {
		if SameFolderPin(p, path) {
			return true
		}
	}
	return false
}
func (s *State) CanPinFolder(path string) bool {
	p, ok := folderPinPath(path)
	e := &s.Explorer
	if !ok || s.Window != "Files" || !Inside(e.Root, p) || SameFolderPin(e.Root, p) || e.NamespaceKey() != "" || e.Tab().Special == "Drives" || s.FolderFindActive() {
		return false
	}
	if strings.EqualFold(filepath.Base(p), "Recycle Bin") {
		return false
	}
	if SameFolderPin(e.Tab().Current.Path, p) && e.Tab().Special == "" {
		return true
	}
	v, ok := e.EntryAt(p)
	return ok && v.Dir && !v.Link
}
func (s *State) ChangeFolderPin(path string, add bool) bool {
	p, ok := folderPinPath(path)
	if !ok || s.Window != "Files" {
		return false
	}
	if add && !s.CanPinFolder(p) {
		return false
	}
	if !add && !s.HasFolderPin(p) {
		return false
	}
	if add && s.HasFolderPin(p) {
		return true
	}
	if s.Explorer.ReadOnly {
		if add && len(s.FolderPins) >= MaxFolderPins {
			return false
		}
		s.FolderPins = MergeFolderPin(s.FolderPins, p, add)
	} else {
		if add && len(s.SessionFolderPins) >= MaxFolderPins {
			return false
		}
		s.SessionFolderPins = MergeFolderPin(s.SessionFolderPins, p, add)
	}
	return true
}
func (s *State) FolderPinMenuItem(path string) (MenuItem, bool) {
	if s.HasFolderPin(path) {
		return MenuItem{"Unpin folder", "x", "folderpin:remove:" + path}, true
	}
	if !s.CanPinFolder(path) {
		return MenuItem{}, false
	}
	return MenuItem{"Pin folder", "pin", "folderpin:add:" + path}, true
}
