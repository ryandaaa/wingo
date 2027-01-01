package model

import "testing"

func TestWorkspaceJumpVerifiedAdjacentOnly(t *testing.T) {
	ids := []string{"{01010101-0101-0101-0101-010101010101}", "{02020202-0202-0202-0202-020202020202}", "{03030303-0303-0303-0303-030303030303}"}
	r := WorkspaceRegistry{IDs: ids, Current: ids[0]}
	p, ok := PlanWorkspaceJump(r, ids[2])
	if !ok || len(p) != 2 || p[0].Target != ids[1] || p[1].Origin != ids[1] || p[1].Target != ids[2] {
		t.Fatal(p, ok)
	}
	if p[0].Observe(WorkspaceRegistry{IDs: ids, Current: ids[2]}) != WorkspaceStepChanged {
		t.Fatal("skipped verification")
	}
	if _, ok := PlanWorkspaceJump(r, "missing"); ok {
		t.Fatal("unverified desktop")
	}
}
