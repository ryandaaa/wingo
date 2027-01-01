package model

import "testing"

func TestWindowAttentionPrunesExactIdentityAndForeground(t *testing.T) {
	s := New(t.TempDir())
	a := WindowRef{ID: 1, Token: "aaaaaaaaaaaaaaaaaaaaaaaa", Title: "A"}
	b := WindowRef{ID: 2, Token: "bbbbbbbbbbbbbbbbbbbbbbbb", Title: "B"}
	s.WindowGroups = map[string][]WindowRef{"One": {a, b}}
	if !s.MarkWindowAttention(a) || !s.MarkWindowAttention(b) || s.MarkWindowAttention(a) {
		t.Fatal("attention mark")
	}
	if s.MarkWindowAttention(WindowRef{ID: 1, Token: "cccccccccccccccccccccccc"}) {
		t.Fatal("rebound window")
	}
	s.ReconcileWindowAttention(1)
	if s.WindowNeedsAttention(a) || !s.WindowNeedsAttention(b) {
		t.Fatal("focus clear")
	}
	b.Token = "dddddddddddddddddddddddd"
	s.WindowGroups["One"] = []WindowRef{a, b}
	s.ReconcileWindowAttention(0)
	if len(s.WindowAttention) != 0 {
		t.Fatal("stale attention")
	}
}
