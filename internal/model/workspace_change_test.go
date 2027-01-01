package model

import "testing"

func TestWorkspaceChangeCreate(t *testing.T) {
	before := WorkspaceRegistry{IDs: []string{"one", "two", "three"}, Current: "two"}
	p, s := PlanWorkspaceChange(before, "new")
	if s != WorkspaceStepWaiting || p.Observe(before) != WorkspaceStepWaiting {
		t.Fatal(p, s)
	}
	if p.Observe(WorkspaceRegistry{IDs: []string{"one", "two", "three", "four"}, Current: "two"}) != WorkspaceStepWaiting {
		t.Fatal("new list before focus incorrectly confirmed")
	}
	if p.Observe(WorkspaceRegistry{IDs: []string{"one", "two", "three", "four"}, Current: "four"}) != WorkspaceStepConfirmed {
		t.Fatal("new desktop not confirmed")
	}
	for _, r := range []WorkspaceRegistry{
		{IDs: []string{"one", "two", "three"}, Current: "three"},
		{IDs: []string{"one", "three", "two", "four"}, Current: "four"},
		{IDs: []string{"one", "two", "three", "four", "five"}, Current: "four"},
		{IDs: []string{"one", "two", "three", "four"}, Current: "three"},
	} {
		if p.Observe(r) != WorkspaceStepChanged {
			t.Fatal("unrelated desktop change accepted", r)
		}
	}
}
func TestWorkspaceChangeClose(t *testing.T) {
	r := WorkspaceRegistry{IDs: []string{"one", "two", "three"}, Current: "two"}
	p, s := PlanWorkspaceChange(r, "close")
	if s != WorkspaceStepWaiting || p.Neighbor != "one" {
		t.Fatal(p, s)
	}
	if p.Observe(WorkspaceRegistry{IDs: []string{"one", "three"}, Current: "one"}) != WorkspaceStepConfirmed {
		t.Fatal("exact removal not confirmed")
	}
	if p.Observe(WorkspaceRegistry{IDs: []string{"one", "three"}, Current: "three"}) != WorkspaceStepChanged {
		t.Fatal("unrelated focus falsely confirmed")
	}
	if p.Observe(WorkspaceRegistry{IDs: []string{"one", "two"}, Current: "two"}) != WorkspaceStepChanged {
		t.Fatal("different desktop removal accepted")
	}
	if _, s := PlanWorkspaceChange(WorkspaceRegistry{IDs: []string{"one"}, Current: "one"}, "close"); s != WorkspaceStepEdge {
		t.Fatal("only desktop may be closed")
	}
	p, s = PlanWorkspaceChange(WorkspaceRegistry{IDs: []string{"one", "two"}, Current: "one"}, "close")
	if s != WorkspaceStepWaiting || p.Neighbor != "two" {
		t.Fatal("first desktop neighbor", p, s)
	}
	if _, s = PlanWorkspaceChange(WorkspaceRegistry{IDs: []string{"a", "a"}, Current: "a"}, "new"); s != WorkspaceStepUnavailable {
		t.Fatal("duplicate desktop accepted")
	}
}
