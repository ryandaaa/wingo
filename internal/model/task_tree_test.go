package model

import "testing"

func TestProcessTreeUsesVerifiedLifetimeAndStableCollapse(t *testing.T) {
	s := New(t.TempDir())
	s.TaskTree = true
	s.TaskSort = "CPU"
	s.Tasks.Processes = []Process{
		{Name: "browser", PID: 1, Created: 10, CPU: 20},
		{Name: "renderer", PID: 2, ParentPID: 1, Created: 11, CPU: 9},
		{Name: "worker", PID: 3, ParentPID: 2, Created: 12, CPU: 3},
		{Name: "reused parent", PID: 4, Created: 30, CPU: 2},
		{Name: "old child", PID: 5, ParentPID: 4, Created: 20, CPU: 1},
		{Name: "unknown", PID: 6, Created: 0, ParentPID: 1, CPU: 0},
		{Name: "duplicate", PID: 7, Created: 4}, {Name: "duplicate again", PID: 7, Created: 5},
		{Name: "ambiguous child", PID: 8, ParentPID: 7, Created: 9},
	}
	rows := s.ProcessTreeRows()
	if len(rows) != 9 {
		t.Fatalf("lost rows: %v", rows)
	}
	if rows[0].Process.PID != 1 || rows[1].Process.PID != 2 || rows[1].Depth != 1 || rows[2].Depth != 2 {
		t.Fatalf("wrong hierarchy: %+v", rows[:3])
	}
	for _, r := range rows {
		if r.Process.PID >= 4 && r.Depth != 0 {
			t.Fatal("unverified ancestry", r)
		}
	}
	s.Act("task:tree-node:1:10")
	rows = s.ProcessTreeRows()
	if len(rows) != 7 || !rows[0].Collapsed {
		t.Fatal("collapse failed")
	}
	s.TaskQuery = "worker"
	rows = s.ProcessTreeRows()
	if len(rows) != 1 || rows[0].Depth != 0 {
		t.Fatal("search should expose match", rows)
	}
	s.TaskQuery = ""
	s.Tasks.Processes[0].Created = 9
	rows = s.ProcessTreeRows()
	if rows[0].Collapsed || len(rows) != 9 {
		t.Fatal("stale collapse on reused PID")
	}
}
