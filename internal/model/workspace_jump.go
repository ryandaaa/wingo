package model

import "slices"

// PlanWorkspaceJump expands an explicit desktop-card click into a bounded
// chain of adjacent Windows transitions, each verified before the next.
func PlanWorkspaceJump(r WorkspaceRegistry, target string) ([]WorkspaceStep, bool) {
	origin := workspaceOrderIndex(r)
	dest := slices.Index(r.IDs, target)
	if origin < 0 || dest < 0 || origin == dest {
		return nil, false
	}
	direction := 1
	if dest < origin {
		direction = -1
	}
	if dest-origin > 16 || origin-dest > 16 {
		return nil, false
	}
	var out []WorkspaceStep
	for i := origin; i != dest; i += direction {
		out = append(out, WorkspaceStep{IDs: slices.Clone(r.IDs), Origin: r.IDs[i], Target: r.IDs[i+direction]})
	}
	return out, true
}
