package model

import "testing"

func TestWorkspaceStep(t *testing.T) {
	r := WorkspaceRegistry{IDs: []string{"a", "b", "c"}, Current: "b"}
	p, s := PlanWorkspaceStep(r, 1)
	if s != WorkspaceStepWaiting || p.Target != "c" || p.Origin != "b" || p.Observe(r) != WorkspaceStepWaiting {
		t.Fatal(p, s)
	}
	r.Current = "c"
	if p.Observe(r) != WorkspaceStepConfirmed {
		t.Fatal("observed target not confirmed")
	}
	if _, s := PlanWorkspaceStep(r, 1); s != WorkspaceStepEdge {
		t.Fatal("wrapped across workspace edge")
	}
	r.Current = "a"
	if p.Observe(r) != WorkspaceStepChanged {
		t.Fatal("unrelated workspace falsely confirmed")
	}
	r.Current = "c"
	r.IDs[0] = "x"
	if p.Observe(r) != WorkspaceStepChanged {
		t.Fatal("order changed, but target falsely confirmed")
	}
	if p.IDs[0] != "a" {
		t.Fatal("plan retained mutable input")
	}
	p, s = PlanWorkspaceStep(WorkspaceRegistry{IDs: []string{"a", "b", "c"}, Current: "b"}, -1)
	if s != WorkspaceStepWaiting || p.Target != "a" {
		t.Fatal(p, s)
	}
}
func TestWorkspaceStepRefusesUnknownOrder(t *testing.T) {
	for _, r := range []WorkspaceRegistry{
		{},
		{IDs: []string{"a", "a"}, Current: "a"},
		{IDs: []string{"a", "b"}, Current: "missing"},
		{IDs: []string{"", "b"}, Current: "b"},
	} {
		if _, s := PlanWorkspaceStep(r, 1); s != WorkspaceStepUnavailable {
			t.Fatalf("unsafe order: %+v", r)
		}
	}
	if _, s := PlanWorkspaceStep(WorkspaceRegistry{IDs: []string{"a", "b"}, Current: "a"}, 2); s != WorkspaceStepUnavailable {
		t.Fatal("nonadjacent direction accepted")
	}
}
