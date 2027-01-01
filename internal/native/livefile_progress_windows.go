//go:build windows

package native

import (
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"github.com/ryandaaa/wingo/internal/model"
)

var liveFileJobSerial atomic.Uint64
var liveFileJobEpoch = time.Now()

type liveFileProgress struct {
	ID              uint64
	Hwnd            uintptr
	Tracker         *model.FileJobTracker
	OutputRoot      string
	RecycleOnlyPath string
	RecycleIdentity recycleIdentity
	LastPost        atomic.Int64
	Closed          atomic.Bool
}

func newLiveFileProgress(hwnd uintptr, p model.LiveFilePlan) *liveFileProgress {
	return &liveFileProgress{ID: liveFileJobSerial.Add(1), Hwnd: hwnd, Tracker: model.NewFileJobTracker(p.Op, len(p.Sources))}
}
func (j *liveFileProgress) prepare(p model.LiveFilePlan) {
	paths := p.Sources
	j.OutputRoot = p.Destination
	if p.Op == "rename" && len(paths) == 1 {
		j.OutputRoot = filepath.Dir(paths[0])
	}
	if p.Op == "newfolder" {
		paths = []string{filepath.Join(p.Destination, p.Name)}
	}
	j.Tracker.Track(paths)
}
func (j *liveFileProgress) materialized(path string) bool {
	return path != "" && j.OutputRoot != "" && model.Inside(j.OutputRoot, path) && !strings.EqualFold(filepath.Clean(j.OutputRoot), filepath.Clean(path))
}
func (j *liveFileProgress) notify(force bool) {
	if j == nil || j.Hwnd == 0 || j.Closed.Load() {
		return
	}
	now := time.Since(liveFileJobEpoch).Nanoseconds() + int64(time.Second)
	last := j.LastPost.Load()
	if !force && (now-last < int64(90*time.Millisecond) || !j.LastPost.CompareAndSwap(last, now)) {
		return
	}
	if force {
		j.LastPost.Store(now)
	}
	pPostMessage.Call(j.Hwnd, 0x8035, uintptr(j.ID), 0)
}
func (j *liveFileProgress) complete(err error) model.FileJobView {
	j.Closed.Store(true)
	return j.Tracker.Complete(err)
}
func (h *host) updateLiveFileJob(id uint64) {
	if h.liveJob == nil || h.liveJob.ID != id {
		return
	}
	h.state.FileJob = h.liveJob.Tracker.Snapshot()
}
func (h *host) liveJobAction(a string) bool {
	switch a {
	case "job:cancel":
		if h.liveJob != nil && h.liveJob.Tracker.RequestCancel() {
			h.state.FileJob = h.liveJob.Tracker.Snapshot()
		}
		return true
	case "job:dismiss":
		if !h.state.FileJob.Active {
			h.state.FileJob = model.FileJobView{}
		}
		return true
	}
	return false
}
