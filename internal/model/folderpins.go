package model

import (
	"path/filepath"
	"runtime"
	"strings"
	"unicode"
)

const MaxFolderPins = 32

// Only ordinary named UNC share roots, not a server, device/mapped path,
// administrative or hidden share, or arbitrary nested path. This validator
// is purely lexical: listing/cleaning pins never connects to a server.
func NetworkFolderPin(path string) (string, bool) {
	if len(path) > 1024 || strings.IndexFunc(path, unicode.IsControl) >= 0 || strings.Contains(path, "/") {
		return "", false
	}
	server, share, ok := UNCShare(path)
	if !ok || strings.HasSuffix(share, "$") {
		return "", false
	}
	return server + `\` + share, true
}
func FolderPinLabel(path string) string {
	if p, ok := NetworkFolderPin(path); ok {
		server, share, _ := UNCShare(p)
		return share + " (" + strings.TrimPrefix(server, `\\`) + ")"
	}
	name := filepath.Base(path)
	if name == "" || name == "." {
		return path
	}
	return name
}

func folderPinPath(path string) (string, bool) {
	if p, ok := NetworkFolderPin(path); ok {
		return p, true
	}
	if strings.HasPrefix(path, `\\`) {
		return "", false
	}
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
	if x, ok := NetworkFolderPin(a); ok {
		y, other := NetworkFolderPin(b)
		return other && strings.EqualFold(x, y)
	}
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
	if share, isNetwork := NetworkFolderPin(p); ok && isNetwork {
		if !s.NativeMode || !e.ReadOnly || s.Window != "Files" || s.FolderFindActive() {
			return false
		}
		key := e.NamespaceKey()
		if server, ok := strings.CutPrefix(key, NetworkServerPrefix); ok {
			host, _, _ := UNCShare(share)
			listing := e.NamespaceListing()
			if !strings.EqualFold(host, server) || !listing.Loaded || listing.Loading || listing.Error != "" {
				return false
			}
			// Only the explicitly observed share row, not a synthesized path.
			row, exists := e.NamespaceEntry(e.Tab().Current.Selected)
			return exists && row.Dir && SameFolderPin(row.Path, share)
		}
		// The root of an explicitly opened read-only share can be pinned too.
		return key == "" && e.Tab().Special == "" && SameFolderPin(e.Root, share) && SameFolderPin(e.Tab().Current.Path, share)
	}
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
