package model

import (
	"path/filepath"
	"strings"
)

// Resolve a drop only against an ordinary visible sibling folder; a blank
// content hit means the open folder. Toolbar or non-folder row hits are not
// implicit file-copy destinations.
func FileDropFolder(current, action string, blank bool, entries []Entry) (string, bool) {
	if current == "" {
		return "", false
	}
	if blank && action == "noop" {
		return current, true
	}
	path, ok := strings.CutPrefix(action, "go:")
	if !ok {
		path, ok = strings.CutPrefix(action, "select:")
	}
	if !ok || !strings.EqualFold(filepath.Clean(filepath.Dir(path)), filepath.Clean(current)) {
		return "", false
	}
	for _, v := range entries {
		if v.Dir && !v.Link && strings.EqualFold(filepath.Clean(v.Path), filepath.Clean(path)) {
			return v.Path, true
		}
	}
	return "", false
}
