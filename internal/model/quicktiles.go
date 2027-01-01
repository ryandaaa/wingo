package model

import "strings"

var DefaultQuickTiles = []string{"Wi-Fi", "Bluetooth", "Airplane mode", "Battery saver", "Dark mode", "Do not disturb"}
var AvailableQuickTiles = []string{"Wi-Fi", "Bluetooth", "Airplane mode", "Battery saver", "Dark mode", "Do not disturb", "Night light", "VPN", "Accessibility"}

func ValidQuickTile(name string) bool {
	for _, n := range AvailableQuickTiles {
		if n == name {
			return true
		}
	}
	return false
}
func CleanQuickTiles(items []string) []string {
	out := make([]string, 0, min(8, len(items)))
	seen := map[string]bool{}
	for _, n := range items {
		if len(out) < 8 && ValidQuickTile(n) && !seen[n] {
			out = append(out, n)
			seen[n] = true
		}
	}
	return out
}
func (s *State) ToggleQuickTile(name string) {
	if !ValidQuickTile(name) {
		return
	}
	for i, n := range s.QuickTiles {
		if n == name {
			s.QuickTiles = append(s.QuickTiles[:i], s.QuickTiles[i+1:]...)
			return
		}
	}
	if len(s.QuickTiles) >= 8 {
		s.Status = "Choose up to eight tiles"
		return
	}
	s.QuickTiles = append(s.QuickTiles, name)
}
func (s *State) MoveQuickTile(arg string) {
	dir, name, ok := strings.Cut(arg, ":")
	if !ok {
		return
	}
	delta := -1
	if dir == "down" {
		delta = 1
	} else if dir != "up" {
		return
	}
	for i, n := range s.QuickTiles {
		if n == name {
			j := i + delta
			if j >= 0 && j < len(s.QuickTiles) {
				s.QuickTiles[i], s.QuickTiles[j] = s.QuickTiles[j], s.QuickTiles[i]
			}
			return
		}
	}
}
