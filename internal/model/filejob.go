package model

import (
	"fmt"
	"strings"
	"sync"
)

// FileJobView is an ephemeral, path-free view of a real IFileOperation.
// Work estimates are Windows work units, not byte counts or elapsed-time
// guesses. The native dialog remains the primary conflict/overwrite UI.
type FileJobView struct {
	Visible, Active, Tracking, CancelRequested, Aborted bool
	FinishedCallback, OtherIssue                        bool
	Op, Error                                           string
	Total, Confirmed, Failed, Skipped, Unconfirmed      int
	WorkTotal, WorkDone                                 uint32
}

func (v FileJobView) AllConfirmed() bool {
	return !v.Active && v.Tracking && v.FinishedCallback && !v.Aborted && !v.OtherIssue && v.Error == "" && v.Total > 0 && v.Confirmed == v.Total
}
func (v FileJobView) Title() string {
	names := map[string]string{"newfolder": "Create folder", "copy": "Copy", "portable-copy": "Copy from device", "move": "Move", "rename": "Rename", "batch-rename": "Rename files", "delete": "Delete", "undo": "Undo move"}
	name := names[v.Op]
	if name == "" {
		name = "File operation"
	}
	if v.Active {
		if v.CancelRequested {
			return name + " — cancellation requested"
		}
		return name
	}
	if v.AllConfirmed() {
		return name + " completed"
	}
	if v.Aborted {
		return name + " canceled or incomplete"
	}
	if v.Error != "" || v.Failed > 0 {
		return name + " incomplete"
	}
	return name + " — check results"
}
func (v FileJobView) Summary() string {
	if !v.Tracking {
		if v.Active {
			return "Windows file dialog is handling this operation"
		}
		if v.Error != "" {
			return v.Error
		}
		return "Windows finished; individual outcomes could not be verified"
	}
	text := fmt.Sprintf("%d of %d items confirmed", v.Confirmed, v.Total)
	if v.Failed > 0 {
		text += fmt.Sprintf(", %d failed", v.Failed)
	}
	if v.Skipped > 0 {
		text += fmt.Sprintf(", %d skipped", v.Skipped)
	}
	if !v.Active && v.Unconfirmed > 0 {
		text += fmt.Sprintf(", %d unconfirmed", v.Unconfirmed)
	}
	if v.Active && v.CancelRequested {
		return text + "; waiting for Windows"
	}
	if !v.Active && v.OtherIssue {
		text += ". Some results need checking"
	}
	return text
}

type fileOutcome uint8

const (
	outcomeUnknown fileOutcome = iota
	outcomeConfirmed
	outcomeUnconfirmed
	outcomeSkipped
	outcomeFailed
)

// FileJobTracker consumes OS callbacks under a mutex; it never persists paths.
// Positive HRESULTs are not automatically success. S_OK and explicit
// resolved/keep-both collisions confirm only with materialized output (or
// successful delete); USER_IGNORED is skipped, merge/pending stay uncertain.
type FileJobTracker struct {
	mu       sync.Mutex
	view     FileJobView
	expected map[string]fileOutcome
}

func jobKey(s string) string { return strings.ToLower(strings.TrimSpace(s)) }
func NewFileJobTracker(op string, total int) *FileJobTracker {
	return &FileJobTracker{view: FileJobView{Visible: true, Active: true, Op: op, Total: max(1, total), Unconfirmed: max(1, total)}, expected: map[string]fileOutcome{}}
}
func (j *FileJobTracker) Track(paths []string) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.expected = map[string]fileOutcome{}
	for _, p := range paths {
		if p != "" {
			j.expected[jobKey(p)] = outcomeUnknown
		}
	}
	if len(j.expected) > 0 {
		j.view.Total = len(j.expected)
		j.view.Unconfirmed = len(j.expected)
	}
}
func (j *FileJobTracker) EnableTracking() {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.view.Tracking = true
}
func (j *FileJobTracker) Progress(total, done uint32) {
	j.mu.Lock()
	defer j.mu.Unlock()
	if !j.view.Active {
		return
	}
	if total == 0 || done > total {
		j.view.WorkTotal = 0
		j.view.WorkDone = 0
		return
	}
	j.view.WorkTotal = total
	j.view.WorkDone = done
}
func (j *FileJobTracker) Post(path string, hr uint32, materialized bool) {
	j.mu.Lock()
	defer j.mu.Unlock()
	if !j.view.Active {
		return
	}
	key := jobKey(path)
	prior, ok := j.expected[key]
	status := outcomeUnconfirmed
	switch {
	case int32(hr) < 0:
		status = outcomeFailed
	case hr == 0x00270005:
		status = outcomeSkipped // COPYENGINE_S_USER_IGNORED
	case materialized && (hr == 0 || hr == 0x0027000c || hr == 0x0027000e):
		status = outcomeConfirmed // S_OK, KEEP_BOTH, COLLISIONRESOLVED
	}
	if !ok {
		// Ignore successful child callbacks; never count them as selected items.
		if status != outcomeConfirmed {
			j.view.OtherIssue = true
		}
		return
	}
	if prior != outcomeUnknown && prior != status {
		// Conflicting outcomes/retries do not establish a clean operation.
		j.view.OtherIssue = true
		status = max(prior, status)
	}
	j.expected[key] = status
	j.recount()
}
func (j *FileJobTracker) recount() {
	j.view.Confirmed = 0
	j.view.Failed = 0
	j.view.Skipped = 0
	for _, s := range j.expected {
		if s == outcomeConfirmed {
			j.view.Confirmed++
		}
		if s == outcomeFailed {
			j.view.Failed++
		}
		if s == outcomeSkipped {
			j.view.Skipped++
		}
	}
	j.view.Unconfirmed = max(0, j.view.Total-j.view.Confirmed-j.view.Failed-j.view.Skipped)
}
func (j *FileJobTracker) FinishCallback(hr uint32) {
	j.mu.Lock()
	defer j.mu.Unlock()
	if !j.view.Active {
		return
	}
	j.view.FinishedCallback = true
	if hr != 0 {
		j.view.OtherIssue = true
	}
}
func (j *FileJobTracker) MarkAborted() {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.view.Aborted = true
}
func (j *FileJobTracker) RequestCancel() bool {
	j.mu.Lock()
	defer j.mu.Unlock()
	if !j.view.Active || !j.view.Tracking || j.view.CancelRequested {
		return false
	}
	j.view.CancelRequested = true
	return true
}
func (j *FileJobTracker) CancelRequested() bool {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.view.CancelRequested
}
func (j *FileJobTracker) Complete(err error) FileJobView {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.view.Active = false
	if err != nil {
		j.view.Error = err.Error()
	}
	// Paths are discarded once the operation finishes.
	clear(j.expected)
	return j.view
}
func (j *FileJobTracker) Snapshot() FileJobView {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.view
}
