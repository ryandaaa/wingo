//go:build windows

package native

import (
	"context"
	"github.com/ryandaaa/wingo/internal/model"
	"os"
	"path/filepath"
	"sync/atomic"
)

type folderFindCache struct {
	scope    model.FolderFindKey
	index    *model.FileIndex
	identity os.FileInfo
	progress model.IndexProgress
}
type folderFindJob struct {
	key      model.FolderFindKey
	scanning bool
	cancel   context.CancelFunc
	progress atomic.Pointer[model.IndexProgress]
}
type folderFindResult struct {
	run      *folderFindJob
	cache    *folderFindCache
	rows     []model.IndexEntry
	progress model.IndexProgress
	partial  bool
	message  string
}

func (h *host) beginFolderFind() {
	if h.folderFindRun != nil {
		h.state.Status = "Finishing previous search…"
		return
	}
	k, ok := h.state.BeginFolderFind()
	if !ok {
		return
	}
	h.folderFindCache = nil
	h.startFolderFindWork(k, nil)
}

// Only one worker is active. A completed bounded index is retained while the
// explicitly opened result view stays in the same folder. Queries never walk
// the filesystem again; a changed location/invalidation discards the cache.
func (h *host) startFolderFindWork(k model.FolderFindKey, cache *folderFindCache) {
	if h.folderFindRun != nil {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	run := &folderFindJob{key: k, scanning: cache == nil, cancel: cancel}
	h.folderFindRun = run
	if h.folderFindResults == nil {
		h.folderFindResults = make(chan folderFindResult, 1)
	}
	ch, hwnd := h.folderFindResults, h.hwnd
	go func() {
		defer cancel()
		defer recycleQuietThread()()
		res := folderFindResult{run: run}
		if cache == nil {
			fs, ident, err := openLocalIndexRoot(k.Folder)
			if err != nil {
				res.message = "Subfolder search is available only for ordinary local folders"
			} else {
				idx := model.BuildIndexFromRoot(ctx, k.Folder, fs, 250000, func(p model.IndexProgress) {
					run.progress.Store(&p)
					pPostMessage.Call(hwnd, 0x803c, 0, 0)
				})
				fs.Close()
				if p := run.progress.Load(); p != nil {
					res.progress = *p
				}
				if ctx.Err() == nil && idx.Err == "" {
					cache = &folderFindCache{scope: k, index: &idx, identity: ident, progress: res.progress}
				} else if idx.Err != "" {
					res.message = "Unable to read this folder"
				}
			}
		} else {
			res.progress = cache.progress
		}
		if ctx.Err() == nil && cache != nil {
			// Revalidate the root identity on every query, even reused index.
			again, now, err := openLocalIndexRoot(k.Folder)
			if again != nil {
				again.Close()
			}
			if err != nil || !os.SameFile(cache.identity, now) {
				res.message = "Folder changed; search again"
				cache = nil
			} else {
				res.cache = cache
				res.rows, err = cache.index.QueryFolderNames(ctx, k.Query, 512)
				if err != nil {
					res.message = "Search canceled"
				}
				res.partial = cache.index.Partial || cache.index.Skipped > 0 || len(res.rows) >= 512
			}
		}
		if ctx.Err() != nil {
			res.rows = nil
			res.message = "Search canceled"
		}
		ch <- res
		pPostMessage.Call(hwnd, 0x803d, 0, 0)
	}()
}
func (h *host) ensureFolderFind() {
	if !h.state.FolderFind.Active {
		return
	}
	k, ok := h.state.FolderFindKey()
	if !ok || !k.SameScope(h.state.FolderFind.Key) {
		h.stopFolderFind()
		return
	}
	if k != h.state.FolderFind.Key {
		h.state.RequeryFolderFind(k)
		if h.folderFindRun != nil && !h.folderFindRun.scanning {
			h.folderFindRun.cancel()
		}
	}
	if h.state.FolderFind.Loading && h.folderFindRun == nil {
		if h.folderFindCache != nil && h.folderFindCache.scope.SameScope(k) {
			h.startFolderFindWork(k, h.folderFindCache)
		} else {
			h.state.ApplyFolderFind(k, nil, model.IndexProgress{}, false, "Search unavailable; return to folder and retry")
		}
	}
}
func (h *host) folderFindProgress() {
	run := h.folderFindRun
	if run == nil || !h.state.FolderFindActive() || !run.key.SameScope(h.state.FolderFind.Key) {
		return
	}
	if p := run.progress.Load(); p != nil {
		h.state.FolderFind.Indexed = p.Indexed
		h.state.FolderFind.Inspected = p.Inspected
		h.state.FolderFind.Skipped = p.Skipped
	}
}
func (h *host) stopFolderFind() {
	if h.folderFindRun != nil {
		h.folderFindRun.cancel()
	}
	h.folderFindCache = nil
	h.state.EndFolderFind()
}
func (h *host) finishFolderFind() {
	select {
	case r := <-h.folderFindResults:
		if h.folderFindRun != r.run {
			return
		}
		h.folderFindRun = nil
		k, ok := h.state.FolderFindKey()
		if !ok || !h.state.FolderFind.Active || !k.SameScope(r.run.key) {
			return
		}
		if r.cache != nil {
			h.folderFindCache = r.cache
		}
		// A canceled cached query does not invalidate the previous immutable
		// index. An error on a noncanceled root validation does.
		if r.cache == nil && r.message != "Search canceled" {
			h.folderFindCache = nil
		}
		if k != h.state.FolderFind.Key {
			h.state.RequeryFolderFind(k)
		}
		if k == r.run.key && !(r.message == "Search canceled" && h.folderFindCache != nil) {
			h.state.ApplyFolderFind(k, r.rows, r.progress, r.partial, r.message)
		} else if h.folderFindCache == nil {
			h.state.ApplyFolderFind(k, nil, r.progress, false, "Unable to read this folder; return and retry")
		}
		h.ensureFolderFind()
	default:
	}
}

func (h *host) folderFindOpenParent(path string) {
	if !h.state.FolderFindContains(path) {
		return
	}
	parent := filepath.Dir(path)
	if !model.Inside(h.state.FolderFind.Key.Folder, parent) {
		return
	}
	defer recycleQuietThread()()
	fs, _, err := openLocalIndexRoot(parent)
	if err != nil {
		h.state.Status = "Containing folder changed; search again"
		return
	}
	defer fs.Close()
	info, err := fs.Lstat(filepath.Base(path))
	if err != nil || !model.IndexItemAllowed(info) {
		h.state.Status = "Result changed; search again"
		return
	}
	h.stopFolderFind()
	h.state.Panel = ""
	h.state.Focus = ""
	h.state.Explorer.Jump(parent)
	h.state.Explorer.Select(path)
}
