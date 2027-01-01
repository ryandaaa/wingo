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
