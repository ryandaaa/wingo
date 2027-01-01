package model

import (
	"path/filepath"
	"strings"
)

// HomeItems filters only the places and actual recent records shown on Home.
// It does not broaden a read-only scope or claim to search the whole filesystem.
func (s *State) HomeItems() ([]Place, []string) {
	e := &s.Explorer
	places := s.Places
	if !e.ReadOnly {
		places = nil
		for _, v := range []struct{ name, icon string }{
			{"Desktop", "monitor"}, {"Downloads", "download"}, {"Documents", "file-text"},
			{"Pictures", "image"}, {"Music", "music"}, {"Videos", "video"},
		} {
			places = append(places, Place{Name: v.name, Icon: v.icon, Path: filepath.Join(e.Root, v.name)})
		}
	}
	if len(places) == 0 {
		places = []Place{{Name: "Selected folder", Icon: "folder-open", Path: e.Root}}
	}
	query := strings.ToLower(strings.TrimSpace(e.Tab().Query))
	match := func(v string) bool { return query == "" || strings.Contains(strings.ToLower(v), query) }
	outPlaces := make([]Place, 0, len(places))
	for _, v := range places {
		if match(v.Name) || match(filepath.Base(v.Path)) {
			outPlaces = append(outPlaces, v)
		}
	}
	var recent []string
	if !s.RecentManaged || s.RecentAllowed {
		for _, p := range s.Recent {
			if Inside(e.Root, p) && match(filepath.Base(p)) {
				recent = append(recent, p)
			}
		}
	}
	return outPlaces, recent
}
