package model

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
)

type WindowRef struct {
	ID                                                                     uint64
	Title, Name, Path, AppID                                               string
	Token                                                                  string
	Minimized, Maximized, CanMinimize, CanMaximize, CanResize, AlwaysOnTop bool
}
type ShortcutIdentity struct{ Name, Target, AppID string }
type WindowGroup struct {
	Key, Name, Path string
	Windows         []WindowRef
}

func normalizedIdentity(s string) string {
	return strings.ToLower(strings.ReplaceAll(strings.TrimSpace(s), "/", "\\"))
}
func groupKey(w WindowRef) string {
	if w.AppID != "" {
		return "aumid:" + normalizedIdentity(w.AppID)
	}
	if w.Path != "" {
		return "exe:" + normalizedIdentity(w.Path)
	}
	return fmt.Sprintf("window:%d", w.ID)
}

// GroupWindows merges windows only when their stable identity matches. Display
// labels from resolved shortcuts are preferred, not used as identity keys.
func GroupWindows(windows []WindowRef, shortcuts []ShortcutIdentity) []WindowGroup {
	byAUMID := map[string]string{}
	byTarget := map[string]string{}
	for _, s := range shortcuts {
		if s.AppID != "" && byAUMID[normalizedIdentity(s.AppID)] == "" {
			byAUMID[normalizedIdentity(s.AppID)] = s.Name
		}
		if s.Target != "" && byTarget[normalizedIdentity(s.Target)] == "" {
			byTarget[normalizedIdentity(s.Target)] = s.Name
		}
	}
	var groups []WindowGroup
	indices := map[string]int{}
	for _, w := range windows {
		key := groupKey(w)
		if i, ok := indices[key]; ok {
			groups[i].Windows = append(groups[i].Windows, w)
			continue
		}
		name := w.Name
		if v := byAUMID[normalizedIdentity(w.AppID)]; v != "" {
			name = v
		} else if v := byTarget[normalizedIdentity(w.Path)]; v != "" && w.AppID == "" {
			name = v
		} else if w.AppID != "" && !strings.HasPrefix(w.AppID, "WinGo.Internal.") {
			if v := byTarget[normalizedIdentity(w.Path)]; v != "" {
				name = v
			}
		}
		if name == "" {
			name = "Application"
		}
		indices[key] = len(groups)
		groups = append(groups, WindowGroup{Key: key, Name: name, Path: w.Path, Windows: []WindowRef{w}})
	}
	// Resolve display-name collisions in stable identity order, not
	// enumeration/Z order. Focusing another app must not swap names.
	order := make([]int, len(groups))
	for i := range groups {
		order[i] = i
	}
	sort.Slice(order, func(a, b int) bool {
		x, y := groups[order[a]], groups[order[b]]
		if strings.EqualFold(x.Name, y.Name) {
			return x.Key < y.Key
		}
		return strings.ToLower(x.Name) < strings.ToLower(y.Name)
	})
	names := map[string]string{}
	for _, i := range order {
		g := &groups[i]
		base, name := g.Name, g.Name
		for n := 2; ; n++ {
			k := strings.ToLower(name)
			if _, ok := names[k]; !ok {
				names[k] = g.Key
				break
			}
			suffix := filepath.Base(filepath.Dir(g.Path))
			if n == 2 && suffix != "." && suffix != "" {
				name = base + " (" + suffix + ")"
			} else {
				name = fmt.Sprintf("%s (%d)", base, n)
			}
		}
		g.Name = name
	}
	return groups
}

func (w WindowRef) ActionID() string { return WindowActionTarget(w.ID, w.Token) }
func (s *State) SelectedGroupWindow() (WindowRef, bool) {
	group := s.WindowGroups[s.GroupName]
	for _, w := range group {
		if w.ActionID() == s.GroupSelection {
			return w, true
		}
	}
	if s.GroupSelection == "" && len(group) > 0 {
		return group[0], true
	}
	return WindowRef{}, false
}
func (s *State) StepGroupWindow(delta, visible int) {
	group := s.WindowGroups[s.GroupName]
	if len(group) == 0 {
		s.GroupSelection = ""
		s.PanelScroll = 0
		return
	}
	index := 0
	for i, w := range group {
		if w.ActionID() == s.GroupSelection {
			index = i
			break
		}
	}
	index = max(0, min(len(group)-1, index+delta))
	s.GroupSelection = group[index].ActionID()
	visible = max(1, min(len(group), visible))
	if index < s.PanelScroll {
		s.PanelScroll = index
	}
	if index >= s.PanelScroll+visible {
		s.PanelScroll = index - visible + 1
	}
	s.PanelScroll = max(0, min(len(group)-visible, s.PanelScroll))
}

// Anchor the window-list panel to the selected dock app, or the overflow
// button when that app is not visible, while keeping it inside the display.
func (s *State) WindowGroupPanelX(w, h, panelWidth float64) float64 {
	if s.UsesTopBar() {
		return 12
	}
	if !s.UsesBottomDock() {
		return max(12, (w-panelWidth)/2)
	}
	d, visible, _ := s.DockPresentation(w, h)
	center := w / 2
	offset := 1
	if d.Search {
		offset++
	}
	found := false
	for i, name := range visible {
		if name == s.GroupName && i+offset < len(d.Slots) {
			slot := d.Slots[i+offset]
			center = slot.X + slot.W/2
			found = true
			break
		}
	}
	if !found && d.Overflow && len(d.Slots) > 0 {
		slot := d.Slots[len(d.Slots)-1]
		center = slot.X + slot.W/2
	}
	return max(12, min(w-panelWidth-12, center-panelWidth/2))
}
