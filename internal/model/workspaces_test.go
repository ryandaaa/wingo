package model

import "testing"

func TestWorkspaceMoveRequiresCurrentAndObservedTarget(t *testing.T) {
	r1 := WindowRef{ID: 1, Token: "000000000000000000000001", Title: "One"}
	r2 := WindowRef{ID: 2, Token: "000000000000000000000002", Title: "Two"}
	groups := GroupWorkspaces([]WorkspaceWindow{{Ref: r2, Desktop: "B"}, {Ref: r1, Desktop: "A", Current: true}, {Ref: r1, Desktop: "A", Current: true}})
	if len(groups) != 2 || len(groups[0].Windows) != 1 || groups[0].Key != CurrentWorkspace || groups[1].Key != "b" {
		t.Fatal(groups)
	}
	s := WorkspaceSnapshot{Available: true, Groups: groups}
	if _, _, ok := s.ResolveMove(r1.ActionID(), "b"); !ok {
		t.Fatal("valid target denied")
	}
	for _, q := range []struct{ r, d string }{{r2.ActionID(), "b"}, {r1.ActionID(), "invalid"}, {r1.ActionID(), CurrentWorkspace}, {"stale", "b"}} {
		if _, _, ok := s.ResolveMove(q.r, q.d); ok {
			t.Fatal("invalid target accepted", q)
		}
	}
	state := New(t.TempDir())
	state.WorkspaceSelected = r1.ActionID()
	state.WorkspaceTarget = "b"
	state.SetWorkspaceSnapshot(WorkspaceSnapshot{Available: true, Groups: GroupWorkspaces(nil)})
	if state.WorkspaceSelected != "" || state.WorkspaceTarget != "" {
		t.Fatal("stale selection retained")
	}
}
