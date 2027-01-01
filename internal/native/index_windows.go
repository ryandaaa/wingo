//go:build windows

package native

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
)

type indexJob struct {
	root     string
	global   bool
	refresh  bool
	revision uint64
	cancel   context.CancelFunc
	progress atomic.Pointer[model.IndexProgress]
}
type indexBuildResult struct {
	run   *indexJob
	index model.FileIndex
}
type indexQueryJob struct {
	key     model.IndexQueryKey
	cancel  context.CancelFunc
	content atomic.Pointer[model.ContentProgress]
}
type indexQueryResult struct {
	run     *indexQueryJob
	rows    []model.IndexEntry
	err     error
	content model.ContentProgress
}

// Only ordinary local DOS directories. Pin ancestors while opening os.Root,
// then release the pins promptly; the opened Root confines traversal by
// handle. Recheck root identity after scanning so a moved/replaced root can
// never silently publish stale paths. No network scans or elevated access.
func openLocalIndexRoot(root string) (*os.Root, os.FileInfo, error) {
	vol := filepath.VolumeName(root)
	if !filepath.IsAbs(root) || len(vol) != 2 || vol[1] != ':' {
		return nil, nil, errors.New("Indexing is available for local folders only")
	}
	drive := vol + `\`
	if !recycleDriveOK(drive) {
		return nil, nil, errors.New("Indexing is available for local folders only")
	}
	clean := filepath.Clean(root)
	var parts []string
	if !strings.EqualFold(clean, drive) {
		if _, e := model.ValidRestoreDestination(clean, drive); e != nil {
			return nil, nil, errors.New("Index root path is not supported")
		}
		parts = strings.Split(clean[3:], `\`)
	}
	if len(parts) > 64 {
		return nil, nil, errors.New("Index root nesting exceeds limit")
	}
	parent := drive
	var pins []windows.Handle
	defer func() {
		for i := len(pins) - 1; i >= 0; i-- {
			windows.CloseHandle(pins[i])
		}
	}()
	for i := 0; i <= len(parts); i++ {
		h, e := recycleOpenDir(parent)
		if e != nil {
			return nil, nil, e
		}
		pins = append(pins, h)
		if i < len(parts) {
			parent = filepath.Join(parent, parts[i])
		}
	}
	fs, e := os.OpenRoot(clean)
	if e != nil {
		return nil, nil, e
	}
	info, e := fs.Stat(".")
	if e != nil || !info.IsDir() {
		fs.Close()
		return nil, nil, errors.New("Index root is unavailable")
	}
	return fs, info, nil
}
func (h *host) beginIndex() { h.beginIndexScope(false) }
func (h *host) beginVolumeIndex() {
	if h.state.NativeMode && h.state.Explorer.ReadOnly {
		h.beginIndexScope(true)
	}
}
func (h *host) beginIndexScope(global bool) {
	if h.indexRun != nil {
		return
	}
	h.state.InvalidateIndex()
	h.state.IndexGlobal = global
	h.state.IndexRefreshing = false
	h.state.IndexLoading = true
	h.state.IndexCancelRequested = false
	h.state.IndexStatus = ""
	if h.indexResult == nil {
		h.indexResult = make(chan indexBuildResult, 1)
	}
	ctx, cancel := context.WithCancel(context.Background())
	run := &indexJob{root: h.state.Explorer.Root, global: global, revision: h.state.IndexRevision, cancel: cancel}
	h.indexRun = run
	limit := 250000
	real := h.state.Explorer.ReadOnly
	if !real {
		limit = 3000
	} // disposable sample workspace
	ch, hwnd := h.indexResult, h.hwnd
	go func() {
		defer cancel()
		// Removable media may disappear while a worker is active; suppress
		// device dialogs on this worker, not globally.
		defer recycleQuietThread()()
		var idx model.FileIndex
		if run.global {
			idx = buildVolumeIndex(ctx, func(p model.IndexProgress) { run.progress.Store(&p); pPostMessage.Call(hwnd, 0x803a, 0, 0) })
		} else {
			fs, identity, e := openLocalIndexRoot(run.root)

			if e != nil {
				idx = model.FileIndex{Root: run.root, Err: e.Error()}
			} else {
				var exclude func(string) bool
				if real {
					rules := indexExcludeFile()
					exclude = func(path string) bool { return model.IndexExcluded(path, rules) }
				}
				idx = model.BuildIndexFromRootFiltered(ctx, run.root, fs, limit, func(p model.IndexProgress) {
					run.progress.Store(&p)
					pPostMessage.Call(hwnd, 0x803a, 0, 0)
				}, exclude)
				fs.Close()
				if ctx.Err() == nil {
					again, now, e := openLocalIndexRoot(run.root)
					if again != nil {
						again.Close()
					}
					if e != nil || !os.SameFile(identity, now) {
						idx = model.FileIndex{Root: run.root, Err: "Index root changed during scan; please rebuild"}
					}
				}
			}
		}

		if ctx.Err() != nil {
			idx = model.FileIndex{Root: run.root, Canceled: true}
		}
		ch <- indexBuildResult{run, idx}
		pPostMessage.Call(hwnd, 0x8018, 0, 0)
	}()
}
func (h *host) cancelIndex() {
	if h.indexRun == nil || h.state.IndexCancelRequested {
		return
	}
	h.state.IndexCancelRequested = true
	h.indexRun.cancel()
}
func (h *host) receiveIndexProgress() {
	if h.indexRun == nil || h.indexRun.revision != h.state.IndexRevision {
		return
	}
	if p := h.indexRun.progress.Load(); p != nil {
		h.state.IndexProgress = *p
	}
}
func (h *host) finishIndex() {
	select {
	case r := <-h.indexResult:
		if h.indexRun != r.run {
			return
		}
		h.indexRun = nil
		h.state.IndexLoading = false
		h.state.IndexRefreshing = false
		h.state.IndexCancelRequested = false
		if r.run.revision != h.state.IndexRevision || !r.run.global && !strings.EqualFold(r.run.root, h.state.Explorer.Root) {
			h.state.IndexStatus = "Folder changed; rebuild index"
			return
		}
		if r.index.Canceled {
			h.state.IndexStatus = "Index canceled"
			return
		}
		if r.index.Err != "" {
			h.state.IndexStatus = r.index.Err
			return
		}
		if r.run.refresh {
			h.state.IndexRevision++
		}
		h.state.Index = r.index
		h.state.IndexStatus = ""
		if p := r.run.progress.Load(); p != nil {
			h.state.IndexProgress = *p
		}
	default:
	}
}

// Debounce input changes, cancel stale in-memory queries, never run more than
// one search worker. Results are gated by root/index revision/query.
func (h *host) ensureIndexWork() {
	if h.hwnd == 0 || h.smoke != nil || !h.state.NativeMode || !h.state.Explorer.Async {
		return
	}
	if run := h.indexRun; run != nil && (run.revision != h.state.IndexRevision || !run.global && !strings.EqualFold(run.root, h.state.Explorer.Root)) {
		h.cancelIndex()
	}
	visible := (h.state.Panel == "Search" || h.state.Panel == "Start") && strings.TrimSpace(h.state.Query) != ""
	if visible && h.state.Index.Global() && len(h.state.Index.NTFSRecords) > 0 && time.Since(h.state.Index.Finished) > 90*time.Second && h.indexRun == nil {
		h.refreshVolumeIndex()
	}
	if visible && !h.state.Explorer.ReadOnly && h.indexRun == nil && h.state.Index.Finished.IsZero() && h.state.IndexStatus == "" {
		h.beginIndex()
	}
	key, ok := h.state.CurrentIndexQuery()
	if !visible || !ok || h.state.HasIndexQuery(key) {
		if h.indexQueryRun != nil {
			h.indexQueryRun.cancel()
		}
		if h.indexQueryTimer {
			pKillTimer.Call(h.hwnd, 10)
			h.indexQueryTimer = false
		}
		h.indexWanted = model.IndexQueryKey{}
		h.indexQueryDue = false
		return
	}
	if key != h.indexWanted {
		h.indexWanted = key
		h.indexQueryDue = false
		if h.indexQueryRun != nil && h.indexQueryRun.key != key {
			h.indexQueryRun.cancel()
		}
		// Reset only when query/revision actually changes, not on every frame.
		if p, _, _ := pSetTimer.Call(h.hwnd, 10, 110, 0); p != 0 {
			h.indexQueryTimer = true
		} else {
			h.indexQueryDue = true
		}
	}
	h.startIndexQuery()
}
func (h *host) indexQueryTick() {
	pKillTimer.Call(h.hwnd, 10)
	h.indexQueryTimer = false
	h.indexQueryDue = true
	h.ensureIndexWork()
}
func (h *host) startIndexQuery() {
	if !h.indexQueryDue || h.indexQueryRun != nil || h.indexWanted.Query == "" {
		return
	}
	key, ok := h.state.CurrentIndexQuery()
	if !ok || key != h.indexWanted || h.state.HasIndexQuery(key) {
		return
	}
	if h.indexQueryResults == nil {
		h.indexQueryResults = make(chan indexQueryResult, 1)
	}
	ctx, cancel := context.WithCancel(context.Background())
	run := &indexQueryJob{key: key, cancel: cancel}
	h.indexQueryRun = run
	h.indexQueryDue = false
	idx := h.state.Index // immutable after publish, no copy of 250k records
	real := h.state.Explorer.ReadOnly
	ch, hwnd := h.indexQueryResults, h.hwnd
	go func() {
		defer cancel()
		maxItems := 64
		if real {
			maxItems = 512
		}
		var rows []model.IndexEntry
		var e error
		var cp model.ContentProgress
		var rules []string
		if real {
			rules = indexExcludeFile()
		}
		if model.IsContentSearch(key.Query) {
			memo := map[string]bool{}
			reader := func(path string, budget int64) ([]byte, error) {
				if ctx.Err() != nil {
					return nil, ctx.Err()
				}
				if !idx.ContainsPath(path) || model.IndexExcluded(path, rules) || !volumeParentAllowed(filepath.Dir(path), memo) {
					return nil, errors.New("Content unavailable")
				}
				fs, _, e := openLocalIndexRoot(filepath.Dir(path))
				if e != nil {
					return nil, e
				}
				defer fs.Close()
				return model.ReadContentFile(fs, filepath.Base(path), budget)
			}
			last := time.Time{}
			rows, cp, e = idx.SearchContentWithMatcher(ctx, key.Query, reader, func(p model.ContentProgress) {
				if time.Since(last) >= 100*time.Millisecond {
					run.content.Store(&p)
					pPostMessage.Call(hwnd, 0x8050, 0, 0)
					last = time.Now()
				}
			}, nativeContentMatcher(ctx))
		} else {
			rows, e = idx.QueryContext(ctx, key.Query, maxItems)
		}
		if e == nil && real {
			memo := map[string]bool{}
			out := make([]model.IndexEntry, 0, 64)
			for _, row := range rows {
				if ctx.Err() != nil {
					e = ctx.Err()
					break
				}
				if idx.ContainsPath(row.Path) && !model.IndexExcluded(row.Path, rules) && (!idx.Global() || verifyVolumeEntry(row.Path, memo)) {
					out = append(out, row)
					if len(out) >= 64 {
						break
					}
				}
			}
			rows = out
			if model.IsContentSearch(key.Query) && cp.Matched != len(rows) {
				cp.Skipped += max(0, cp.Matched-len(rows))
				cp.Matched = len(rows)
				cp.Partial = true
			}
		}
		ch <- indexQueryResult{run, rows, e, cp}
		pPostMessage.Call(hwnd, 0x803b, 0, 0)
	}()
}
func (h *host) finishIndexQuery() {
	select {
	case r := <-h.indexQueryResults:
		if h.indexQueryRun != r.run {
			return
		}
		h.indexQueryRun = nil
		if r.err == nil && h.indexWanted == r.run.key {
			h.state.ApplyIndexQuery(r.run.key, r.rows)
			if model.IsContentSearch(r.run.key.Query) {
				h.state.ApplyContentProgress(r.run.key, r.content)
			}
		}
		h.ensureIndexWork()
	default:
	}
}
func (h *host) closeIndexWorkers() {
	if h.indexRun != nil {
		h.indexRun.cancel()
	}
	if h.indexQueryRun != nil {
		h.indexQueryRun.cancel()
	}
	if h.indexQueryTimer {
		pKillTimer.Call(h.hwnd, 10)
	}
}

// This is an explicit click on an indexed name, not an automatic filesystem
// read. Refuse stale symlink/reparse/offline replacements before opening.
func (h *host) openIndexedPath(path string) {
	if h.state.Explorer.ReadOnly && h.state.IsSearchPanel() && model.IndexExcluded(path, indexExcludeFile()) {
		h.state.Status = "Path excluded from search"
		return
	}
	if !model.Inside(h.state.Explorer.Root, path) {
		if !h.state.Index.Global() || !h.state.Index.ContainsPath(path) {
			return
		}
		found := false
		for _, row := range h.state.SearchRows() {
			if row.File && strings.EqualFold(row.App.Path, path) {
				found = true
				break
			}
		}
		if !found || model.IndexExcluded(path, indexExcludeFile()) || !verifyVolumeEntry(path, map[string]bool{}) {
			h.state.Status = "Indexed path is not currently accessible"
			return
		}
	}
	defer recycleQuietThread()()
	fs, _, err := openLocalIndexRoot(filepath.Dir(path))
	if err != nil {
		h.state.Status = "Indexed path changed; rebuild index"
		return
	}
	defer fs.Close()
	info, err := fs.Lstat(filepath.Base(path))
	if err != nil || !model.IndexItemAllowed(info) {
		h.state.Status = "Indexed item is unavailable; rebuild index"
		return
	}
	h.openPath(path)
}

func (h *host) refreshVolumeIndex() {
	if h.indexRun != nil || !h.state.Index.Global() || len(h.state.Index.NTFSRecords) == 0 {
		return
	}
	if h.indexResult == nil {
		h.indexResult = make(chan indexBuildResult, 1)
	}
	ctx, cancel := context.WithCancel(context.Background())
	run := &indexJob{root: h.state.Explorer.Root, global: true, refresh: true, revision: h.state.IndexRevision, cancel: cancel}
	h.indexRun = run
	h.state.IndexLoading = true
	h.state.IndexRefreshing = true
	h.state.IndexCancelRequested = false
	old := h.state.Index
	ch, hwnd := h.indexResult, h.hwnd
	go func() {
		defer cancel()
		defer recycleQuietThread()()
		idx := refreshIndexedVolumes(ctx, old, func(p model.IndexProgress) { run.progress.Store(&p); pPostMessage.Call(hwnd, 0x803a, 0, 0) })
		ch <- indexBuildResult{run, idx}
		pPostMessage.Call(hwnd, 0x8018, 0, 0)
	}()
}

func (h *host) receiveContentProgress() {
	if run := h.indexQueryRun; run != nil {
		if p := run.content.Load(); p != nil {
			h.state.ApplyContentProgress(run.key, *p)
		}
	}
}
