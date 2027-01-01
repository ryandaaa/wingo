package model

import (
	"math"
	"strconv"
	"strings"
)

type NamedCounter struct {
	Name  string
	Value float64
}

// GPU engine counters are not additive across different hardware engines.
// Sum competing process instances on the same engine, then report the most
// utilized engine per system and per process. Distinct adapter LUIDs remain
// distinct. Invalid or negative samples are never treated as zero.
func GPUCounterUsage(rows []NamedCounter) (float64, map[uint32]float64, bool) {
	engines := map[string]float64{}
	per := map[uint32]map[string]float64{}
	for _, r := range rows {
		if math.IsNaN(r.Value) || math.IsInf(r.Value, 0) || r.Value < 0 {
			continue
		}
		n := strings.ToLower(r.Name)
		if !strings.HasPrefix(n, "pid_") {
			continue
		}
		rest := strings.TrimPrefix(n, "pid_")
		id, key, ok := strings.Cut(rest, "_")
		if !ok || !strings.HasPrefix(key, "luid_") {
			continue
		}
		pid, e := strconv.ParseUint(id, 10, 32)
		if e != nil {
			continue
		}
		// PDH duplicate-instance suffixes (#1) do not identify a separate engine.
		if k := strings.LastIndex(key, "#"); k >= 0 {
			key = key[:k]
		}
		engines[key] += r.Value
		p := per[uint32(pid)]
		if p == nil {
			p = map[string]float64{}
			per[uint32(pid)] = p
		}
		p[key] += r.Value
	}
	out := map[uint32]float64{}
	total := 0.
	for _, v := range engines {
		total = max(total, min(100., v))
	}
	for id, byEngine := range per {
		for _, v := range byEngine {
			out[id] = max(out[id], min(100., v))
		}
	}
	return total, out, len(engines) > 0
}
func NetworkCounterRate(rows []NamedCounter) (float64, bool) {
	v := 0.
	known := false
	hasTotal := false
	for _, r := range rows {
		if strings.EqualFold(r.Name, "_Total") && !math.IsNaN(r.Value) && !math.IsInf(r.Value, 0) && r.Value >= 0 {
			v = r.Value
			known = true
			hasTotal = true
			break
		}
	}
	if !hasTotal {
		for _, r := range rows {
			if math.IsNaN(r.Value) || math.IsInf(r.Value, 0) || r.Value < 0 {
				continue
			}
			v += r.Value
			known = true
		}
	}
	return v * 8, known // Bytes/sec to bits/sec
}
