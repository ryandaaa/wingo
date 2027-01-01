package model

import (
	"fmt"
	"sort"
	"strings"
)

type WorkspaceWindow struct {
	Ref     WindowRef
	Desktop string
	Current bool
	// Coordinates are real screen bounds when available; used solely as a compact
	// visual layout map, not as a simulated screenshot.
	Bounds Bounds
}
type WorkspaceGroup struct {
	Key     string
	Current bool
	Windows []WorkspaceWindow
	// Registry-backed metadata is only set if the ordered IDs and current ID
	// agree with all observed public COM window identities.
	DesktopID string
	Ordinal   int
	Name      string
}
type WorkspaceSnapshot struct {
	Available, Partial bool
	Groups             []WorkspaceGroup
	Status             string
	RegistryOrdered    bool
	CurrentDesktop     string
}

const CurrentWorkspace = "current"

func (g WorkspaceGroup) Label() string {
	if g.Name != "" {
		return g.Name
	}
	if g.Ordinal > 0 {
		return fmt.Sprintf("Desktop %d", g.Ordinal)
	}
	return "Desktop"
}

func GroupWorkspaces(rows []WorkspaceWindow) []WorkspaceGroup {
	groups := []WorkspaceGroup{{Key: CurrentWorkspace, Current: true}}
	seen := map[string]bool{}
	byID := map[string]int{CurrentWorkspace: 0}
	for _, w := range rows {
		token := w.Ref.ActionID()
		if w.Ref.ID == 0 || w.Ref.Token == "" || seen[token] {
			continue
		}
		seen[token] = true
		key := strings.ToLower(w.Desktop)
		if w.Current {
			key = CurrentWorkspace
		} else if key == "" || key == CurrentWorkspace {
			continue
		}
		n, ok := byID[key]
		if !ok {
			n = len(groups)
			byID[key] = n
			groups = append(groups, WorkspaceGroup{Key: key})
		}
		groups[n].Windows = append(groups[n].Windows, w)
	}
	sort.SliceStable(groups[1:], func(a, b int) bool { return groups[a+1].Key < groups[b+1].Key })
	for i := range groups {
		sort.SliceStable(groups[i].Windows, func(a, b int) bool {
			l, r := groups[i].Windows[a].Ref, groups[i].Windows[b].Ref
			if strings.EqualFold(l.Title, r.Title) {
				return l.ID < r.ID
			}
			return strings.ToLower(l.Title) < strings.ToLower(r.Title)
		})
	}
	return groups
}
func (s WorkspaceSnapshot) ResolveMove(window, target string) (WorkspaceWindow, WorkspaceGroup, bool) {
	if !s.Available || target == CurrentWorkspace || window == "" || target == "" {
		return WorkspaceWindow{}, WorkspaceGroup{}, false
	}
	var found WorkspaceWindow
	var dest WorkspaceGroup
	for _, g := range s.Groups {
		if g.Current {
			for _, w := range g.Windows {
				if w.Ref.ActionID() == window && w.Current {
					found = w
				}
			}
		} else if g.Key == target {
			dest = g
		}
	}
	return found, dest, found.Ref.ID != 0 && (len(dest.Windows) > 0 || (s.RegistryOrdered && dest.Key != "" && dest.DesktopID == dest.Key && dest.Ordinal > 0 && s.CurrentDesktop != "" && strings.EqualFold(found.Desktop, s.CurrentDesktop)))
}
func (s *State) SetWorkspaceSnapshot(p WorkspaceSnapshot) {
	s.Workspaces = p
	if s.WorkspaceSelected != "" {
		exists := false
		for _, g := range p.Groups {
			if g.Current {
				for _, w := range g.Windows {
					if w.Ref.ActionID() == s.WorkspaceSelected {
						exists = true
					}
				}
			}
		}
		if !exists {
			s.WorkspaceSelected = ""
		}
	}
	if s.WorkspaceTarget != "" {
		exists := false
		for _, g := range p.Groups {
			if !g.Current && g.Key == s.WorkspaceTarget {
				exists = true
			}
		}
		if !exists {
			s.WorkspaceTarget = ""
		}
	}
}
