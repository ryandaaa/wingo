//go:build windows

package model

import (
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"
)

// longPathSpelling expands existing DOS 8.3 name components without resolving
// symlinks/junctions. A failure is not evidence that two names are equivalent.
func longPathSpelling(path string) (string, bool) {
	if !filepath.IsAbs(path) {
		return "", false
	}
	p, err := windows.UTF16PtrFromString(filepath.Clean(path))
	if err != nil {
		return "", false
	}
	var b [32768]uint16
	n, err := windows.GetLongPathName(p, &b[0], uint32(len(b)))
	if err != nil || n == 0 || n >= uint32(len(b)) {
		return "", false
	}
	return filepath.Clean(windows.UTF16ToString(b[:n])), true
}

// SamePathSpelling recognizes an ordinary Windows long/short-name alias.
// It deliberately does not equate distinct hardlink names, junction targets
// or symlink targets. Confirm file identity as well when the spelling differs.
func SamePathSpelling(a, b string) bool {
	a, b = filepath.Clean(a), filepath.Clean(b)
	if a == b {
		return true
	}
	x, ok := longPathSpelling(a)
	y, ok2 := longPathSpelling(b)
	if !ok || !ok2 || !strings.EqualFold(x, y) {
		return false
	}
	ai, err := os.Lstat(a)
	bi, err2 := os.Lstat(b)
	return err == nil && err2 == nil && os.SameFile(ai, bi)
}
