package model

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
)

type Process struct {
	Name, InternalRole                              string
	App, Self, WinGoOwned                           bool
	IOBytes                                         uint64
	IO, Network, GPU                                float64
	IOKnown, IOCounterKnown, NetworkKnown, GPUKnown bool
	PID, ParentPID, Threads                         uint32
	Memory                                          uint64 // private resident bytes; never shared working set or commit
	MemoryKnown                                     bool
	WorkingSet, PrivateCommit                       uint64
	CommitAndWorkingSetKnown                        bool
	CPU                                             float64
	CPUKnown                                        bool
	Created, CPUTicks                               uint64
}
type ProcessSnapshot struct {
	Processes                                           []Process
	Startup                                             []StartupEntry
	IO                                                  float64
	IOKnown                                             bool
	Network, GPU                                        float64
	NetworkKnown, GPUKnown                              bool
	DiskBusy                                            float64
	DiskBusyKnown                                       bool
	TotalTicks, IdleTicks, MemoryTotal, MemoryAvailable uint64
	CPU                                                 float64
	CPUKnown                                            bool
	Time                                                time.Time
	Error                                               string
}

func CompareProcesses(old, next ProcessSnapshot) ProcessSnapshot {
	next.Processes = append([]Process(nil), next.Processes...)
	next.CPU, next.IO = 0, 0
	next.CPUKnown, next.IOKnown = false, false
	for i := range next.Processes {
		next.Processes[i].CPU, next.Processes[i].IO = 0, 0
		next.Processes[i].CPUKnown, next.Processes[i].IOKnown = false, false
	}

	if old.TotalTicks == 0 || next.TotalTicks <= old.TotalTicks {
		return next
	}
	delta := next.TotalTicks - old.TotalTicks
	if next.IdleTicks >= old.IdleTicks {
		idle := next.IdleTicks - old.IdleTicks
		if idle <= delta {
			next.CPU = 100 * float64(delta-idle) / float64(delta)
			next.CPUKnown = true
		}
	}
	previous := map[uint32]Process{}
	secs := next.Time.Sub(old.Time).Seconds()
	for _, p := range old.Processes {
		previous[p.PID] = p
	}
	for i := range next.Processes {
		p := &next.Processes[i]
		o, ok := previous[p.PID]
		if !ok || p.Created == 0 || o.Created != p.Created || p.CPUTicks < o.CPUTicks {
			continue
		}
		p.CPU = min(100., 100*float64(p.CPUTicks-o.CPUTicks)/float64(delta))
		p.CPUKnown = true
		if p.IOCounterKnown && o.IOCounterKnown && p.IOBytes >= o.IOBytes && secs > 0 {
			p.IO = float64(p.IOBytes-o.IOBytes) / secs
			p.IOKnown = true
			next.IO += p.IO
			next.IOKnown = true
		} else {
			p.IOKnown = false
		}
	}
	return next
}

// Only a verified WinGo window can supply this role. The executable
// name is always retained for search, process actions and interpretation.
// Do not present termination for the current Task Manager or for verified
// WinGo supervisor/shell windows without a distinct first-party app role.
func (p Process) CanEndTask() bool {
	return p.PID != 0 && p.Created != 0 && p.App && !p.Self && !strings.EqualFold(p.Name, "explorer.exe") && (!p.WinGoOwned || InternalAppTitle(p.InternalRole) != p.InternalRole)
}
func (p Process) PresentationName() string {
	if p.InternalRole != "" {
		if title := InternalAppTitle(p.InternalRole); title != p.InternalRole {
			return title + " (" + p.Name + ")"
		}
	}
	return p.Name
}
func (p Process) MatchesTaskQuery(q string) bool {
	q = strings.ToLower(strings.TrimSpace(q))
	return strings.Contains(strings.ToLower(p.PresentationName()), q) || strings.Contains(strings.ToLower(p.Name), q) || q != "" && strings.Contains(fmt.Sprint(p.PID), q)
}
func (s *State) ProcessRows() []Process {
	q := strings.ToLower(strings.TrimSpace(s.TaskQuery))
	var rows []Process
	for _, p := range s.Tasks.Processes {
		if p.MatchesTaskQuery(q) {
			rows = append(rows, p)
		}
	}
	sort.SliceStable(rows, func(i, j int) bool {
		a, b := rows[i], rows[j]
		switch s.TaskSort {
		case "CPU":
			if a.CPU != b.CPU {
				return a.CPU > b.CPU
			}
		case "Memory":
			if a.Memory != b.Memory {
				return a.Memory > b.Memory
			}
		case "I/O":
			if a.IO != b.IO {
				return a.IO > b.IO
			}
		case "Network":
			if a.Network != b.Network {
				return a.Network > b.Network
			}
		case "GPU":
			if a.GPU != b.GPU {
				return a.GPU > b.GPU
			}
		case "PID":
			if a.PID != b.PID {
				return a.PID < b.PID
			}
		}
		return strings.ToLower(a.PresentationName()) < strings.ToLower(b.PresentationName())
	})
	return rows
}

type StartupEntry struct{ Name, Source, Command string }
type TaskSample struct {
	CPU, Memory, IO, Network, GPU                          float64
	CPUKnown, MemoryKnown, IOKnown, NetworkKnown, GPUKnown bool
}

func (s ProcessSnapshot) Sample() TaskSample {
	a := TaskSample{CPU: s.CPU, CPUKnown: s.CPUKnown, IO: s.IO, IOKnown: s.IOKnown, Network: s.Network, NetworkKnown: s.NetworkKnown, GPU: s.GPU, GPUKnown: s.GPUKnown}
	if s.MemoryTotal > 0 && s.MemoryAvailable <= s.MemoryTotal {
		a.Memory = 100 * float64(s.MemoryTotal-s.MemoryAvailable) / float64(s.MemoryTotal)
		a.MemoryKnown = true
	}
	return a
}

// Bind row and context-menu actions to the exact observed process lifetime,
// not a PID that Windows may recycle between rendering and a click.
func TaskProcessToken(p Process) string { return fmt.Sprintf("%d:%d", p.PID, p.Created) }
func (s *State) ResolveTaskProcess(token string) (Process, bool) {
	pidText, createdText, ok := strings.Cut(token, ":")
	if !ok {
		return Process{}, false
	}
	pid, e1 := strconv.ParseUint(pidText, 10, 32)
	created, e2 := strconv.ParseUint(createdText, 10, 64)
	if e1 != nil || e2 != nil {
		return Process{}, false
	}
	var out Process
	matches := 0
	for _, p := range s.Tasks.Processes {
		if p.PID == uint32(pid) {
			matches++
			if p.Created == created {
				out = p
			}
		}
	}
	return out, matches == 1 && out.PID == uint32(pid) && out.Created == created
}
