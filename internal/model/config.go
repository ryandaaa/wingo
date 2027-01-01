package model

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

type Preferences struct {
	FilesSidebarWidth  float64
	FilesSidebarHidden bool
	FilesTabRailMode   string
	Dark               bool
	ReducedMotion      bool
	DockAlwaysVisible  bool
	Accent             string
	Tone               string
	Pinned             []string
	DockPinned         []string
	QuickTiles         []string
	FolderPins         []string
	PhotoFavorites     []string
	ShortcutOverrides  map[string]ShortcutChord
	EmojiRecent        []string
	DesktopPositions   map[string]DesktopCell
	DesktopIconsHidden bool
	WallpaperPath      string
}

func (s *State) Preferences() Preferences {
	return Preferences{WallpaperPath: CleanWallpaperPath(s.WallpaperPath), EmojiRecent: CleanEmojiRecent(s.Emoji.Recent), ShortcutOverrides: CleanShortcutChords(s.ShortcutOverrides), PhotoFavorites: CleanPhotoPaths(s.Photo.Favorites, 128), DesktopPositions: CleanDesktopCells(s.DesktopPositions), DesktopIconsHidden: s.DesktopIconsHidden, FolderPins: append([]string{}, s.FolderPins...), FilesSidebarWidth: s.FilesSidebarWidth, FilesSidebarHidden: s.FilesSidebarHidden, FilesTabRailMode: CleanFilesTabRailMode(s.FilesTabRailMode), QuickTiles: append([]string{}, s.QuickTiles...), Dark: s.Dark, ReducedMotion: s.ReducedMotion, DockAlwaysVisible: s.DockAlwaysVisible, Accent: s.Accent, Tone: s.Tone, Pinned: append([]string(nil), s.Pinned...), DockPinned: append([]string(nil), s.DockPinned...)}
}
func (s *State) ApplyPreferences(p Preferences) {
	if p.DesktopPositions != nil {
		s.DesktopPositions = CleanDesktopCells(p.DesktopPositions)
	}
	s.DesktopIconsHidden = p.DesktopIconsHidden
	s.WallpaperPath = CleanWallpaperPath(p.WallpaperPath)
	if p.FolderPins != nil {
		s.FolderPins = CleanFolderPins(p.FolderPins)
	}
	s.FilesSidebarHidden = p.FilesSidebarHidden
	s.FilesTabRailMode = CleanFilesTabRailMode(p.FilesTabRailMode)
	s.FilesSidebarWidth = 0
	if p.FilesSidebarWidth > 0 {
		s.ResizeFilesSidebar(p.FilesSidebarWidth, 1000)
	}
	if p.QuickTiles != nil {
		s.QuickTiles = CleanQuickTiles(p.QuickTiles)
	}
	if p.DockPinned != nil {
		s.DockPinned = cleanPins(migrateArchivePins(p.DockPinned))
	}
	s.Photo.Favorites = CleanPhotoPaths(p.PhotoFavorites, 128)
	s.ShortcutOverrides = CleanShortcutChords(p.ShortcutOverrides)
	s.Emoji.Recent = CleanEmojiRecent(p.EmojiRecent)
	s.Dark = p.Dark
	s.ReducedMotion = p.ReducedMotion
	s.DockAlwaysVisible = p.DockAlwaysVisible
	if validColor(p.Accent) {
		s.Accent = p.Accent
	}
	switch p.Tone {
	case "Tray", "Mist", "Pine", "Stone", "Original":
		s.Tone = p.Tone
	}
	if p.Pinned != nil {
		seen := map[string]bool{}
		s.Pinned = nil
		for _, n := range p.Pinned {
			if n == "Archives" {
				n = "7-Zip"
			}
			if n != "" && !seen[n] && len(s.Pinned) < 128 {
				seen[n] = true
				s.Pinned = append(s.Pinned, n)
			}
		}
	}
}
func validColor(c string) bool {
	if len(c) != 7 || c[0] != '#' {
		return false
	}
	for _, r := range strings.ToLower(c[1:]) {
		if !(r >= '0' && r <= '9' || r >= 'a' && r <= 'f') {
			return false
		}
	}
	return true
}
func LoadPreferences(path string) (Preferences, error) {
	var p Preferences
	b, err := os.ReadFile(path)
	if err != nil {
		return p, err
	}
	if len(b) > 64*1024 {
		return p, os.ErrInvalid
	}
	err = json.Unmarshal(b, &p)
	return p, err
}
func SavePreferences(path string, p Preferences) error {
	b, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err = os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".settings-")
	if err != nil {
		return err
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	if _, err = f.Write(b); err != nil {
		f.Close()
		return err
	}
	if err = f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// MergePreferences keeps independent windows from overwriting unrelated
// settings when the user changes one control.
func MergePreferences(base, desired Preferences, action string) Preferences {
	switch {
	case strings.HasPrefix(action, "quick-toggle:") || strings.HasPrefix(action, "quick-move:"):
		base.QuickTiles = append([]string{}, desired.QuickTiles...)
	case action == "tabs:expand" || action == "tabs:collapse":
		base.FilesTabRailMode = CleanFilesTabRailMode(desired.FilesTabRailMode)
	case action == "sidebar:toggle":
		base.FilesSidebarHidden = desired.FilesSidebarHidden
	case action == "sidebar:resize":
		base.FilesSidebarWidth = desired.FilesSidebarWidth
	case strings.HasPrefix(action, "shortcut:set:"):
		name := strings.TrimPrefix(action, "shortcut:set:")
		base.ShortcutOverrides = CleanShortcutChords(base.ShortcutOverrides)
		if v, ok := desired.ShortcutOverrides[name]; ok && v.Valid() {
			base.ShortcutOverrides[name] = v
		} else {
			delete(base.ShortcutOverrides, name)
		}
	case action == "emoji:recent":
		base.EmojiRecent = CleanEmojiRecent(append(append([]string{}, desired.EmojiRecent...), base.EmojiRecent...))
	case action == "emoji:clear-recent":
		base.EmojiRecent = nil
	case strings.HasPrefix(action, "photo:favorite:"):
		base.PhotoFavorites = CleanPhotoPaths(mergePin(base.PhotoFavorites, desired.PhotoFavorites, strings.TrimPrefix(action, "photo:favorite:")), 128)
	case action == "wallpaper:set":
		base.WallpaperPath = CleanWallpaperPath(desired.WallpaperPath)
	case action == "theme":
		base.Dark = desired.Dark
	case action == "motion":
		base.ReducedMotion = desired.ReducedMotion
	case action == "dock-autohide":
		base.DockAlwaysVisible = desired.DockAlwaysVisible
	case strings.HasPrefix(action, "tone:"):
		base.Tone = desired.Tone
	case strings.HasPrefix(action, "accent:"):
		base.Accent = desired.Accent
	case strings.HasPrefix(action, "pin:"):
		base.Pinned = mergePin(base.Pinned, desired.Pinned, strings.TrimPrefix(action, "pin:"))
	case strings.HasPrefix(action, "dockpin:"):
		base.DockPinned = mergePin(base.DockPinned, desired.DockPinned, strings.TrimPrefix(action, "dockpin:"))
	case strings.HasPrefix(action, "folderpin:add:"):
		base.FolderPins = MergeFolderPin(base.FolderPins, strings.TrimPrefix(action, "folderpin:add:"), true)
	case strings.HasPrefix(action, "folderpin:remove:"):
		base.FolderPins = MergeFolderPin(base.FolderPins, strings.TrimPrefix(action, "folderpin:remove:"), false)
	case strings.HasPrefix(action, "desktop:move:"):
		id := strings.TrimPrefix(action, "desktop:move:")
		base.DesktopPositions = CleanDesktopCells(base.DesktopPositions)
		if p, ok := desired.DesktopPositions[id]; ok && IsDesktopIcon(id) {
			base.DesktopPositions[id] = p
		}
	case strings.HasPrefix(action, "desktop:move-group:"):
		base.DesktopPositions = CleanDesktopCells(base.DesktopPositions)
		for _, id := range strings.Split(strings.TrimPrefix(action, "desktop:move-group:"), ",") {
			if p, ok := desired.DesktopPositions[id]; ok && IsDesktopIcon(id) {
				base.DesktopPositions[id] = p
			}
		}
	case action == "desktop:reset":
		base.DesktopPositions = map[string]DesktopCell{}
	case action == "desktop:toggle-icons":
		base.DesktopIconsHidden = desired.DesktopIconsHidden
	case action == "dock:reorder":
		base.DockPinned = append([]string(nil), desired.DockPinned...)
	default:
		return desired
	}
	return base
}
func mergePin(base, desired []string, name string) []string {
	want := false
	for _, v := range desired {
		if v == name {
			want = true
			break
		}
	}
	out := make([]string, 0, len(base)+1)
	seen := false
	for _, v := range base {
		if v == name {
			if want && !seen {
				out = append(out, v)
				seen = true
			}
			continue
		}
		out = append(out, v)
	}
	if want && !seen {
		out = append(out, name)
	}
	return cleanPins(out)
}
func cleanPins(items []string) []string {
	out := make([]string, 0, min(128, len(items)))
	seen := map[string]bool{}
	for _, n := range items {
		if n != "" && !seen[n] && len(out) < 128 {
			seen[n] = true
			out = append(out, n)
		}
	}
	return out
}
