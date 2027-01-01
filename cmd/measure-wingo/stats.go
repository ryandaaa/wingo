package main

import (
	"math"
	"sort"
)

type stats struct{ Median, P95, Mean float64 }

func summarize(values []float64) (stats, bool) {
	clean := make([]float64, 0, len(values))
	var sum float64
	for _, v := range values {
		if !math.IsNaN(v) && !math.IsInf(v, 0) {
			clean = append(clean, v)
			sum += v
		}
	}
	if len(clean) == 0 {
		return stats{}, false
	}
	sort.Float64s(clean)
	n := len(clean)
	median := clean[n/2]
	if n%2 == 0 {
		median = (clean[n/2-1] + clean[n/2]) / 2
	}
	return stats{median, clean[int(math.Ceil(.95*float64(n)))-1], sum / float64(n)}, true
}

type identity struct {
	PID     uint32
	Created uint64
}
type process struct {
	ID                                     identity
	CPU, Private, Working, PrivateResident uint64
	CPUOK, MemoryOK, ResidentOK            bool
}
type group struct {
	Processes []process
	// Unverified includes basename matches for which the actual executable path could
	// not be queried. They cannot safely be attributed to this group.
	Unverified int
}
type measurement struct {
	Count, Unknown, MemoryKnown, CPUKnown, ResidentKnown int
	CPU, Private, Working, PrivateResident               float64
}

func summarizeGroup(old, now group, seconds float64, cores int) measurement {
	m := measurement{Count: len(now.Processes), Unknown: now.Unverified}
	m.CPU, m.Private, m.Working, m.PrivateResident = math.NaN(), math.NaN(), math.NaN(), math.NaN()
	var priv, work, resident, dt uint64
	prev := make(map[identity]process, len(old.Processes))
	for _, p := range old.Processes {
		if p.CPUOK {
			prev[p.ID] = p
		}
	}
	for _, p := range now.Processes {
		if p.MemoryOK {
			m.MemoryKnown++
			priv += p.Private
			work += p.Working
		}
		if p.ResidentOK {
			m.ResidentKnown++
			resident += p.PrivateResident
		}
		if a, ok := prev[p.ID]; ok && p.CPUOK && p.CPU >= a.CPU {
			m.CPUKnown++
			dt += p.CPU - a.CPU
		}
	}
	// Omit incomplete totals rather than turn access denial into apparent savings.
	if m.Unknown == 0 && m.MemoryKnown == m.Count {
		m.Private = float64(priv) / 1048576
		m.Working = float64(work) / 1048576
	}
	if m.Unknown == 0 && m.ResidentKnown == m.Count {
		m.PrivateResident = float64(resident) / 1048576
	}
	// Churn between snapshots loses final process ticks; mark these intervals unknown.
	if m.Unknown == 0 && old.Unverified == 0 && m.CPUKnown == m.Count && len(old.Processes) == m.Count && seconds > 0 && cores > 0 {
		m.CPU = 100 * float64(dt) / (1e7 * seconds * float64(cores))
	}
	return m
}
