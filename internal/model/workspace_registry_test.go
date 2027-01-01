package model

import (
	"bytes"
	"testing"
)

func TestParseWorkspaceRegistry(t *testing.T) {
	a := []byte{0x78, 0x56, 0x34, 0x12, 0x34, 0x12, 0x78, 0x56, 0x11, 0x22, 0x33, 0x44, 0x55, 0x66, 0x77, 0x88}
	b := bytes.Repeat([]byte{2}, 16)
	ids := append(append([]byte{}, a...), b...)
	r, ok := ParseWorkspaceRegistry(ids, nil, a)
	if !ok || r.Current != "{12345678-1234-5678-1122-334455667788}" || len(r.IDs) != 2 {
		t.Fatal(r, ok)
	}
	if _, ok := ParseWorkspaceRegistry(ids, a, nil); !ok {
		t.Fatal("root current denied")
	}
	if _, ok := ParseWorkspaceRegistry(ids, a, a); !ok {
		t.Fatal("matching current denied")
	}
	tests := []struct{ ids, root, session []byte }{
		{ids, a, b}, {ids, nil, nil}, {ids, []byte{}, a}, {ids, a, []byte{0}},
		{ids, bytes.Repeat([]byte{3}, 16), nil},
		{append(append([]byte{}, a...), a...), a, nil},
		{append(append([]byte{}, a...), 0), a, nil},
		{append(append([]byte{}, a...), make([]byte, 16)...), a, nil},
		{bytes.Repeat([]byte{2}, 16*(MaxRegistryWorkspaces+1)), b, nil},
	}
	for i, v := range tests {
		if _, ok := ParseWorkspaceRegistry(v.ids, v.root, v.session); ok {
			t.Fatalf("accepted invalid %d", i)
		}
	}
}

func TestRegistryWorkspaceMergeAndMove(t *testing.T) {
	a := bytes.Repeat([]byte{1}, 16)
	b := bytes.Repeat([]byte{2}, 16)
	c := bytes.Repeat([]byte{3}, 16)
	raw := append(append(append([]byte{}, a...), b...), c...)
	r, ok := ParseWorkspaceRegistry(raw, b, nil)
	if !ok {
		t.Fatal(r)
	}
	one := WindowRef{ID: 1, Token: "000000000000000000000001", Title: "current"}
	rows := []WorkspaceWindow{{Ref: one, Desktop: r.IDs[1], Current: true}}
	groups, ok := MergeWorkspaceRegistry(rows, r, map[string]string{r.IDs[1]: "Work"})
	if !ok || len(groups) != 3 || groups[0].Ordinal != 1 || groups[1].Key != CurrentWorkspace || groups[1].Label() != "Work" || groups[2].Label() != "Desktop 3" || len(groups[2].Windows) != 0 {
		t.Fatal(groups)
	}
	s := WorkspaceSnapshot{Available: true, RegistryOrdered: true, CurrentDesktop: r.Current, Groups: groups}
	if _, dest, ok := s.ResolveMove(one.ActionID(), r.IDs[2]); !ok || dest.DesktopID != r.IDs[2] {
		t.Fatal("validated empty desktop unavailable")
	}
	s.RegistryOrdered = false
	if _, _, ok = s.ResolveMove(one.ActionID(), r.IDs[2]); ok {
		t.Fatal("unverified empty desktop allowed")
	}
	s.RegistryOrdered = true
	s.CurrentDesktop = r.IDs[0]
	if _, _, ok = s.ResolveMove(one.ActionID(), r.IDs[2]); ok {
		t.Fatal("stale current allowed")
	}
	// No app windows on any desktop: ordered empty rows, but no move source.
	empty, ok := MergeWorkspaceRegistry(nil, r, nil)
	if !ok || len(empty) != 3 || !empty[1].Current {
		t.Fatal(empty)
	}
	// Cross-session current or observed IDs that conflict must fall back.
	for _, w := range []WorkspaceWindow{{Ref: one, Desktop: r.IDs[0], Current: true}, {Ref: one, Desktop: "unknown", Current: false}, {Ref: one, Desktop: r.IDs[1], Current: false}} {
		got, ok := MergeWorkspaceRegistry([]WorkspaceWindow{w}, r, nil)
		if ok || got[0].Key != CurrentWorkspace || got[0].Ordinal != 0 {
			t.Fatal("conflict accepted", got)
		}
	}
}
