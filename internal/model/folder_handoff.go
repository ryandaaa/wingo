package model

import (
	"path/filepath"
	"strings"
)

// A folder handoff is only an explicit local Files context, never a virtual
// location, a search result, a symlink or a sample in the design preview.
func (s *State) CommandFolder(background bool) (Entry, bool) {
	e := &s.Explorer
	if !s.NativeMode || s.Window != "Files" || !e.ReadOnly || e.FindLocked || e.Tab().Special != "" || s.FileJob.Active {
		return Entry{}, false
	}
	if !background {
		ent, ok := s.ShellFileEntry()
		return ent, ok && ent.Dir && !strings.HasPrefix(ent.Path, `\\`) && !strings.HasPrefix(ent.Path, "//")
	}
	path := e.Tab().Current.Path
	if path == "" || strings.HasPrefix(path, `\\`) || strings.HasPrefix(path, "//") || !filepath.IsAbs(path) || !Inside(e.Root, path) {
		return Entry{}, false
	}
	return Entry{Path: path, Name: filepath.Base(path), Dir: true, InfoKnown: true}, true
}
