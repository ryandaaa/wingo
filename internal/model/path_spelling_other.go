//go:build !windows

package model

import "path/filepath"

// On platforms without DOS aliases, distinct paths are not interchangeable.
func SamePathSpelling(a, b string) bool { return filepath.Clean(a) == filepath.Clean(b) }
