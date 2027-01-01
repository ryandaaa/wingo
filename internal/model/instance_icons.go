package model

import (
	"path/filepath"
	"strings"
)

func IconInstanceExt(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".lnk", ".url", ".exe", ".ico":
		return true
	}
	return false
}
func IconResourceExt(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".exe", ".dll", ".ico", ".icl", ".cpl":
		return true
	}
	return false
}

// Retain desktop identity (not display names, which can collide) for app
// shortcuts. Ordinary documents still use bounded class icon providers.
func (s *State) DesktopIconApps() []App {
	var out []App
	if !s.IndependentDesktop() {
		return out
	}
	for _, d := range s.DesktopFiles {
		if !d.Entry.Dir && !d.Entry.Link && d.Entry.InfoKnown && IconInstanceExt(d.Entry.Name) {
			out = append(out, App{Name: d.ID, Path: d.Entry.Path})
		}
	}
	return out
}

// Visible Start/search app rows are prioritized along with actual dock
// buttons. File search results must never become app-icon path probes.
func (s *State) AppIconOrder(actions []string) []string {
	order := append(append(append([]string(nil), s.DockApps...), s.Pinned...), s.DockPinned...)
	if s.UsesTopBar() && s.Foreground != "" {
		order = append([]string{s.Foreground}, order...)
	}
	for _, a := range actions {
		if name, ok := strings.CutPrefix(a, "app:"); ok && name != "" {
			order = append(order, name)
		} else if strings.HasPrefix(a, "search-result:") {
			if row, ok := s.ResolveSearchRow(a); ok && !row.File {
				order = append(order, row.App.Name)
			}
		}
	}
	return order
}
