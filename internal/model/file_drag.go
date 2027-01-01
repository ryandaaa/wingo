package model

import (
	"errors"
	"path/filepath"
	"strings"
)

// FileDragEntries selects only actual visible ordinary entries in the pressed
// directory. A pressed member of the selection keeps that selection; another
// item becomes a single-file drag. Never silently drop disallowed members.
func FileDragEntries(parent, pressed string, selected []string, entries []Entry) ([]Entry, error) {
	if parent == "" || pressed == "" || !strings.EqualFold(filepath.Clean(filepath.Dir(pressed)), filepath.Clean(parent)) {
		return nil, errors.New("Choose an item in the open folder")
	}
	paths := []string{pressed}
	for _, path := range selected {
		if strings.EqualFold(filepath.Clean(path), filepath.Clean(pressed)) {
			paths = selected
			break
		}
	}
	if len(paths) == 0 || len(paths) > 128 {
		return nil, errors.New("Drag at most 128 items at a time")
	}
	byPath := map[string]Entry{}
	for _, entry := range entries {
		byPath[strings.ToLower(filepath.Clean(entry.Path))] = entry
	}
	seen := map[string]bool{}
	result := make([]Entry, 0, len(paths))
	for _, path := range paths {
		key := strings.ToLower(filepath.Clean(path))
		e, ok := byPath[key]
		if !ok || e.Link || !strings.EqualFold(filepath.Clean(filepath.Dir(e.Path)), filepath.Clean(parent)) || seen[key] {
			return nil, errors.New("Selection changed or contains an unsupported item")
		}
		seen[key] = true
		result = append(result, e)
	}
	return result, nil
}
