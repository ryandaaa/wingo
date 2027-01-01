// Package winmem keeps the meanings of Windows process memory counters
// explicit, shared by the shell's Task Manager and the local benchmark.
package winmem

type Sample struct {
	WorkingSet, PrivateCommit, PrivateWorkingSet     uint64
	CommitAndWorkingSetKnown, PrivateWorkingSetKnown bool
}
