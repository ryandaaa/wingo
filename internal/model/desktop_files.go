package model

import (
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
	"sort"
	"strings"
)

const MaxDesktopFiles = 200

type DesktopFile struct {
	ID    string
	Entry Entry
}

func DesktopFileID(path string) string {
	sum := sha256.Sum256([]byte(strings.ToLower(filepath.Clean(path))))
	return "file-" + hex.EncodeToString(sum[:16])
}
func validDesktopFileID(id string) bool {
	v, ok := strings.CutPrefix(id, "file-")
	if !ok || len(v) != 32 {
		return false
	}
	_, err := hex.DecodeString(v)
	return err == nil && v == strings.ToLower(v)
}
func (d DesktopFile) Label() string {
	n := d.Entry.Name
	switch strings.ToLower(filepath.Ext(n)) {
	case ".lnk", ".url":
		return strings.TrimSuffix(n, filepath.Ext(n))
	}
	return n
}

// Entries are ephemeral, shallow items from explicitly known Desktop roots.
// Neither absolute paths, names nor content enter the persisted icon layout.
func (s *State) SetDesktopFiles(roots []string, entries []Entry, limited bool) {
	if !s.IndependentDesktop() {
		return
	}
	rootSet := map[string]bool{}
	for _, p := range roots {
		if filepath.IsAbs(p) {
			rootSet[strings.ToLower(filepath.Clean(p))] = true
		}
	}
	seen := map[string]bool{}
	names := map[string]bool{}
	items := make([]DesktopFile, 0, min(MaxDesktopFiles, len(entries)))
	for _, e := range entries {
		if len(items) >= MaxDesktopFiles {
			limited = true
			break
		}
		if !rootSet[strings.ToLower(filepath.Clean(filepath.Dir(e.Path)))] || filepath.Base(e.Path) != e.Name || e.Name == "" || strings.EqualFold(e.Name, "desktop.ini") {
			continue
		}
		id := DesktopFileID(e.Path)
		key := strings.ToLower(e.Name)
		if seen[id] || names[key] {
			continue
		}
		seen[id], names[key] = true, true
		items = append(items, DesktopFile{ID: id, Entry: e})
	}
	sort.SliceStable(items, func(i, j int) bool {
		a, b := items[i], items[j]
		return strings.ToLower(a.Label()) < strings.ToLower(b.Label())
	})
	s.DesktopFiles = items
	s.DesktopFilesLimited = limited
	if s.DesktopSelected != "" && !s.HasDesktopIcon(s.DesktopSelected) {
		s.DesktopSelected = ""
	}
}
func (s *State) DesktopFileAt(id string) (DesktopFile, bool) {
	if !s.IndependentDesktop() {
		return DesktopFile{}, false
	}
	for _, d := range s.DesktopFiles {
		if d.ID == id {
			return d, true
		}
	}
	return DesktopFile{}, false
}
func (s *State) HasDesktopIcon(id string) bool {
	for _, v := range desktopIDs {
		if v == id {
			return true
		}
	}
	_, ok := s.DesktopFileAt(id)
	return ok
}
func (s *State) desktopAllIDs() []string {
	ids := append([]string(nil), desktopIDs[:]...)
	if s.IndependentDesktop() {
		for _, v := range s.DesktopFiles {
			ids = append(ids, v.ID)
		}
	}
	return ids
}

// Only observed, regular shortcut files may be dragged to the bin.
// The native commit separately validates the personal Desktop and identity.
func (s *State) DesktopShortcutOverBin(id string, x, y, w, h float64) bool {
	d, ok := s.DesktopFileAt(id)
	if !ok || !s.NativeMode || d.Entry.Dir || d.Entry.Link || !d.Entry.InfoKnown {
		return false
	}
	ext := strings.ToLower(filepath.Ext(d.Entry.Name))
	if ext != ".lnk" && ext != ".url" {
		return false
	}
	for _, r := range s.DesktopRects(w, h) {
		if r.ID == "bin" {
			return r.Rect.Contains(x, y)
		}
	}
	return false
}
