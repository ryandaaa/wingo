package main

import (
	"math"
	"testing"
)

func TestSummary(t *testing.T) {
	s, ok := summarize([]float64{4, math.NaN(), 2, 3, 1})
	if !ok || s.Median != 2.5 || s.P95 != 4 || s.Mean != 2.5 {
		t.Fatal(s, ok)
	}
	if _, ok := summarize([]float64{math.NaN()}); ok {
		t.Fatal("empty is unknown")
	}
}

func TestProcessDeltaAndCoverage(t *testing.T) {
	a := process{ID: identity{7, 10}, CPU: 1000000, CPUOK: true, MemoryOK: true}
	b := a
	b.CPU += 10000000
	b.Private = 10485760
	b.Working = 20971520
	old := group{Processes: []process{a}}
	now := group{Processes: []process{b}}
	m := summarizeGroup(old, now, 1, 4)
	if m.CPU != 25 || m.Private != 10 || m.Working != 20 {
		t.Fatal(m)
	}
	now.Processes[0].ID.Created++
	if m = summarizeGroup(old, now, 1, 4); !math.IsNaN(m.CPU) {
		t.Fatal("PID reuse", m)
	}
	now.Unverified = 1
	if m = summarizeGroup(old, now, 1, 4); !math.IsNaN(m.Private) {
		t.Fatal("partial coverage", m)
	}
	if m = summarizeGroup(group{}, group{}, 1, 4); m.CPU != 0 || m.Private != 0 {
		t.Fatal("absent group", m)
	}
}

func TestPrivateWorkingSetCoverage(t *testing.T) {
	a := process{ID: identity{1, 1}, MemoryOK: true, Working: 20 << 20, Private: 30 << 20, PrivateResident: 8 << 20, ResidentOK: true}
	b := process{ID: identity{2, 1}, MemoryOK: true, Working: 20 << 20, Private: 30 << 20, PrivateResident: 9 << 20, ResidentOK: true}
	now := group{Processes: []process{a, b}}
	m := summarizeGroup(group{}, now, 1, 4)
	if m.PrivateResident != 17 || m.Working != 40 || m.Private != 60 || m.ResidentKnown != 2 {
		t.Fatal(m)
	}
	now.Processes[1].ResidentOK = false
	m = summarizeGroup(group{}, now, 1, 4)
	if !math.IsNaN(m.PrivateResident) || m.ResidentKnown != 1 || m.Working != 40 {
		t.Fatal("incomplete resident coverage", m)
	}
	now.Processes[1].ResidentOK = true
	now.Unverified = 1
	if m = summarizeGroup(group{}, now, 1, 4); !math.IsNaN(m.PrivateResident) {
		t.Fatal("unverified process not omitted", m)
	}
	if m = summarizeGroup(group{}, group{}, 1, 4); m.PrivateResident != 0 {
		t.Fatal("absent group", m)
	}
}
