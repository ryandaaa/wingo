package model

import (
	"path/filepath"
	"testing"
	"time"
)

func TestWindowsRecentPolicyPrecedence(t *testing.T) {
	zero, one := uint64(0), uint64(1)
	if !WindowsRecentAllowed(nil, nil, nil, nil) || !WindowsRecentAllowed(&one, &one, &zero, nil) {
		t.Fatal("allowed defaults")
	}
	for _, v := range []struct{ track, show, user, machine *uint64 }{
		{&zero, nil, nil, nil}, {nil, &zero, nil, nil}, {nil, nil, &one, nil}, {nil, nil, nil, &one},
	} {
		if WindowsRecentAllowed(v.track, v.show, v.user, v.machine) {
			t.Fatal("privacy switch ignored", v)
		}
	}
}
func TestRecentRowsNewestDeduplicatedAndScoped(t *testing.T) {
	root := t.TempDir()
	now := time.Now()
	a, b := filepath.Join(root, "a.txt"), filepath.Join(root, "b.txt")
	rows := []RecentFile{
		{a, now.Add(-time.Hour), 5, true},
		{b, now.Add(-time.Minute), 10, true},
		{a, now, 6, true},
		{filepath.Join(t.TempDir(), "secret.txt"), now.Add(time.Hour), 8, true},
	}
	got := RecentRows(root, rows, 8)
	if len(got) != 2 || got[0].Path != a || got[0].Size != 6 || got[1].Path != b {
		t.Fatal(got)
	}
}
func TestRecentPolicyClearsAndSuppressesRecording(t *testing.T) {
	s := New(t.TempDir())
	path := filepath.Join(s.Explorer.Root, "note.md")
	s.OpenRecent(path)
	if len(s.Recent) != 1 {
		t.Fatal("sandbox session recent")
	}
	s.ApplyWindowsRecent(false, nil, true)
	if len(s.Recent) != 0 || len(s.RecentMeta) != 0 {
		t.Fatal("privacy clear")
	}
	s.OpenRecent(path)
	if len(s.Recent) != 0 {
		t.Fatal("disabled history records")
	}
	s.ApplyWindowsRecent(true, []RecentFile{{path, time.Now(), 42, true}}, true)
	if len(s.Recent) != 1 || s.RecentMeta[path].Size != 42 {
		t.Fatal("local history result")
	}
}
func TestRecentOpeningRequiresCurrentObservation(t *testing.T) {
	s := New(t.TempDir())
	path := filepath.Join(s.Explorer.Root, "note.md")
	s.ApplyWindowsRecent(true, []RecentFile{{path, time.Now(), 42, true}}, true)
	if !s.CanOpenRecent(path) || s.RecentAction(path) != "recentfile:"+path {
		t.Fatal("observed file")
	}
	if s.CanOpenRecent(filepath.Join(s.Explorer.Root, "other.txt")) {
		t.Fatal("unobserved file")
	}
	s.Context("recentfile:"+path, 10, 10)
	if len(s.Menu.Items) != 1 || s.Menu.Items[0].Action != "recentfile:"+path {
		t.Fatal(s.Menu)
	}
	s.ApplyWindowsRecent(false, nil, true)
	if s.CanOpenRecent(path) {
		t.Fatal("revoked row remains actionable")
	}
}
