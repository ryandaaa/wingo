package model

import "slices"

// WorkspaceStep records the exact current and adjacent desktop in the
// observed Windows desktop ordering. A caller must recheck it immediately
// before requesting one native shortcut, and observe the result afterwards.
// Never assume that SendInput success means Windows changed desktops.
type WorkspaceStep struct {
	IDs            []string
	Origin, Target string
}

type WorkspaceStepState uint8

const (
	WorkspaceStepUnavailable WorkspaceStepState = iota
	WorkspaceStepEdge
	WorkspaceStepWaiting
	WorkspaceStepConfirmed
	WorkspaceStepChanged
)

func PlanWorkspaceStep(r WorkspaceRegistry, direction int) (WorkspaceStep, WorkspaceStepState) {
	if (direction != -1 && direction != 1) || len(r.IDs) == 0 || len(r.IDs) > MaxRegistryWorkspaces {
		return WorkspaceStep{}, WorkspaceStepUnavailable
	}
	seen := make(map[string]bool, len(r.IDs))
	for _, id := range r.IDs {
		if id == "" || id == CurrentWorkspace || seen[id] {
			return WorkspaceStep{}, WorkspaceStepUnavailable
		}
		seen[id] = true
	}
	cur := slices.Index(r.IDs, r.Current)
	if cur < 0 {
		return WorkspaceStep{}, WorkspaceStepUnavailable
	}
	next := cur + direction
	if next < 0 || next >= len(r.IDs) {
		return WorkspaceStep{}, WorkspaceStepEdge
	}
	return WorkspaceStep{IDs: slices.Clone(r.IDs), Origin: r.Current, Target: r.IDs[next]}, WorkspaceStepWaiting
}

func (p WorkspaceStep) Observe(r WorkspaceRegistry) WorkspaceStepState {
	if p.Origin == "" || p.Target == "" || p.Origin == p.Target || len(p.IDs) == 0 {
		return WorkspaceStepUnavailable
	}
	if !slices.Equal(p.IDs, r.IDs) {
		return WorkspaceStepChanged
	}
	switch r.Current {
	case p.Origin:
		return WorkspaceStepWaiting
	case p.Target:
		return WorkspaceStepConfirmed
	default:
		return WorkspaceStepChanged
	}
}
