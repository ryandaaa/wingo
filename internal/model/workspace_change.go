package model

import "slices"

// A new/close operation is one explicitly requested Windows shortcut, not a
// synthetic desktop. Confirm only the expected mutation to the observed
// registry ordering; no retries or inferred success after SendInput.
type WorkspaceChange struct {
	Before                   []string
	Origin, Action, Neighbor string
}

func workspaceOrderIndex(r WorkspaceRegistry) int {
	if len(r.IDs) == 0 || len(r.IDs) > MaxRegistryWorkspaces {
		return -1
	}
	seen := make(map[string]bool, len(r.IDs))
	for _, id := range r.IDs {
		if id == "" || id == CurrentWorkspace || seen[id] {
			return -1
		}
		seen[id] = true
	}
	return slices.Index(r.IDs, r.Current)
}
func PlanWorkspaceChange(r WorkspaceRegistry, action string) (WorkspaceChange, WorkspaceStepState) {
	cur := workspaceOrderIndex(r)
	if cur < 0 || (action != "new" && action != "close") {
		return WorkspaceChange{}, WorkspaceStepUnavailable
	}
	p := WorkspaceChange{Before: slices.Clone(r.IDs), Origin: r.Current, Action: action}
	if action == "new" {
		if len(r.IDs) >= MaxRegistryWorkspaces {
			return WorkspaceChange{}, WorkspaceStepEdge
		}
	} else {
		if len(r.IDs) < 2 {
			return WorkspaceChange{}, WorkspaceStepEdge
		}
		// Windows closes the current desktop and goes to its adjacent
		// desktop; do not report an unrelated foreground change as success.
		if cur > 0 {
			p.Neighbor = r.IDs[cur-1]
		} else {
			p.Neighbor = r.IDs[cur+1]
		}
	}
	return p, WorkspaceStepWaiting
}
func (p WorkspaceChange) Observe(r WorkspaceRegistry) WorkspaceStepState {
	if len(p.Before) == 0 || p.Origin == "" || workspaceOrderIndex(r) < 0 {
		return WorkspaceStepUnavailable
	}
	if slices.Equal(p.Before, r.IDs) {
		if r.Current == p.Origin {
			return WorkspaceStepWaiting
		}
		return WorkspaceStepChanged
	}
	switch p.Action {
	case "new":
		if len(r.IDs) != len(p.Before)+1 {
			return WorkspaceStepChanged
		}
		remaining := make([]string, 0, len(p.Before))
		added := ""
		for _, id := range r.IDs {
			if slices.Contains(p.Before, id) {
				remaining = append(remaining, id)
			} else if added == "" {
				added = id
			} else {
				return WorkspaceStepChanged
			}
		}
		if added == "" || !slices.Equal(remaining, p.Before) {
			return WorkspaceStepChanged
		}
		if r.Current == added {
			return WorkspaceStepConfirmed
		}
		if r.Current == p.Origin {
			return WorkspaceStepWaiting
		} // metadata can settle in two steps
	case "close":
		if len(r.IDs) != len(p.Before)-1 {
			return WorkspaceStepChanged
		}
		want := make([]string, 0, len(p.Before)-1)
		for _, id := range p.Before {
			if id != p.Origin {
				want = append(want, id)
			}
		}
		if slices.Equal(want, r.IDs) && r.Current == p.Neighbor {
			return WorkspaceStepConfirmed
		}
	}
	return WorkspaceStepChanged
}
