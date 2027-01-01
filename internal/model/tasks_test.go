package model

import (
	"math"
	"testing"
	"time"
)

func TestProcessDeltas(t *testing.T) {
	a := ProcessSnapshot{TotalTicks: 1000, IdleTicks: 600, Processes: []Process{{PID: 1, Created: 9, CPUTicks: 100}, {PID: 2, Created: 10, CPUTicks: 50}}}
	b := ProcessSnapshot{TotalTicks: 1200, IdleTicks: 700, Processes: []Process{{PID: 1, Created: 9, CPUTicks: 140}, {PID: 2, Created: 11, CPUTicks: 90}}}
	c := CompareProcesses(a, b)
	if !c.CPUKnown || math.Abs(c.CPU-50) > 0.01 || !c.Processes[0].CPUKnown || math.Abs(c.Processes[0].CPU-20) > 0.01 || c.Processes[1].CPUKnown {
		t.Fatal(c)
	}
}

func TestTaskIOAndIdentity(t *testing.T) {
	now := time.Now()
	a := ProcessSnapshot{Time: now, TotalTicks: 100, Processes: []Process{{PID: 42, Created: 9, CPUTicks: 10, IOBytes: 1000, IOCounterKnown: true}}}
	b := ProcessSnapshot{Time: now.Add(2 * time.Second), TotalTicks: 200, Processes: []Process{{PID: 42, Created: 9, CPUTicks: 40, IOBytes: 3000, IOCounterKnown: true}}}
	result := CompareProcesses(a, b)
	if !result.IOKnown || result.IO != 1000 || !result.Processes[0].IOKnown {
		t.Fatal(result)
	}
	b.Processes[0].Created = 10
	result = CompareProcesses(a, b)
	if result.IOKnown || result.Processes[0].IOKnown {
		t.Fatal("reused pid attributed I/O")
	}
}

func TestTaskRolePreservesExecutableSearchAndIdentity(t *testing.T) {
	p := Process{Name: "WinGo.exe", PID: 42, Created: 9, InternalRole: "Notes"}
	if p.PresentationName() != "notes. (WinGo.exe)" {
		t.Fatal(p.PresentationName())
	}
	for _, q := range []string{"notes", "wingo", "42"} {
		if !p.MatchesTaskQuery(q) {
			t.Fatalf("query %q did not match", q)
		}
	}
	if p.MatchesTaskQuery("calculator") {
		t.Fatal("unrelated role matched")
	}
	p.InternalRole = "unknown"
	if p.PresentationName() != "WinGo.exe" {
		t.Fatal("unknown role shown")
	}
}

func TestTaskMenuBindsExactProcessLifetime(t *testing.T) {
	s := New(t.TempDir())
	s.Window = "Tasks"
	p := Process{Name: "editor.exe", PID: 42, Created: 98, App: true}
	s.Tasks.Processes = []Process{p}
	token := TaskProcessToken(p)
	if _, ok := s.ResolveTaskProcess(token); !ok {
		t.Fatal("current process refused")
	}
	s.Context("task:select:"+token, 10, 20)
	if len(s.Menu.Items) != 2 || s.Menu.Items[0].Action != "task:locate:"+token || s.Menu.Items[1].Action != "task:copy-exe:"+token {
		t.Fatalf("menu %+v", s.Menu)
	}
	// A process with the same PID but a new creation time must not inherit the menu.
	s.Tasks.Processes[0].Created++
	if _, ok := s.ResolveTaskProcess(token); ok {
		t.Fatal("recycled process accepted")
	}
	s.Context("task:select:"+token, 10, 20)
	if len(s.Menu.Items) != 0 {
		t.Fatal("stale menu opened")
	}
	s.Tasks.Processes = []Process{p, {Name: "other.exe", PID: 42, Created: 100}}
	if _, ok := s.ResolveTaskProcess(token); ok {
		t.Fatal("duplicate PID accepted")
	}
	p.Created = 0
	s.Tasks.Processes = []Process{p}
	s.Context("task:select:"+TaskProcessToken(p), 10, 20)
	if len(s.Menu.Items) != 0 {
		t.Fatal("unverified process menu opened")
	}
}

func TestTaskCanEndOnlyVerifiedApplicationRole(t *testing.T) {
	p := Process{PID: 42, Created: 10, App: true, Name: "editor.exe"}
	if !p.CanEndTask() {
		t.Fatal("ordinary app refused")
	}
	p.Self = true
	if p.CanEndTask() {
		t.Fatal("self termination exposed")
	}
	p.Self = false
	p.WinGoOwned = true
	if p.CanEndTask() {
		t.Fatal("shell or guardian termination exposed")
	}
	p.InternalRole = "Unknown"
	if p.CanEndTask() {
		t.Fatal("unknown role exposed")
	}
	p.InternalRole = "Notes"
	if !p.CanEndTask() {
		t.Fatal("verified first-party app refused")
	}
	p.Name = "explorer.exe"
	if p.CanEndTask() {
		t.Fatal("Explorer termination exposed")
	}
	p.Name = "editor.exe"
	p.Created = 0
	if p.CanEndTask() {
		t.Fatal("unverified process termination exposed")
	}
}
