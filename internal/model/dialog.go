package model

import (
	"errors"
	"path/filepath"
	"strings"
)

// GetOpenFileNameW returns an absolute file, or an absolute directory
// followed by individual base names when OFN_ALLOWMULTISELECT is used.
func DialogFilePaths(parts []string) ([]string, error) {
	if len(parts) == 0 {
		return nil, nil
	}
	if len(parts) > 129 || !filepath.IsAbs(parts[0]) || strings.ContainsRune(parts[0], 0) {
		return nil, errors.New("invalid file selection")
	}
	if len(parts) == 1 {
		return []string{filepath.Clean(parts[0])}, nil
	}
	var out []string
	seen := map[string]bool{}
	for _, name := range parts[1:] {
		if name == "" || name == "." || name == ".." || filepath.Base(name) != name || strings.ContainsAny(name, "/\\") || strings.ContainsRune(name, 0) {
			return nil, errors.New("invalid file selection")
		}
		p := filepath.Join(parts[0], name)
		key := strings.ToLower(p)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, p)
	}
	return out, nil
}
