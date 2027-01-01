//go:build windows

package native

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/ryandaaa/wingo/internal/model"
)

const archiveDragMessage = 0x805e

var pArchiveAsyncKey = user32.NewProc("GetAsyncKeyState")

const archiveStageMarker = "WinGo archive drop cache v1\n"
const archiveStageAge = 24 * time.Hour

type archiveExportHost struct {
	running  bool
	cancel   context.CancelFunc
	result   chan archiveExportResult
	progress chan model.ArchiveProgress
}
type archiveExportResult struct {
	archive, folder, stage, parent string
	stageInfo                      os.FileInfo
	entries                        []model.Entry
	err                            error
}

// Successful drops may be copied asynchronously by another process (including
// WinGo Files). Keep the private staging files long enough for consumers to
// finish. Only our exact marked cache directories are eligible for cleanup.
func cleanArchiveStage(stage string, identity os.FileInfo) {
	if identity == nil {
		return
	}
	st, e := os.Lstat(stage)
	if e != nil || !st.IsDir() || !model.IndexItemAllowed(st) || !os.SameFile(st, identity) {
		return
	}
	_ = os.RemoveAll(stage)
}
func archiveStageRoot() (string, error) {
	base, e := os.UserCacheDir()
	if e != nil {
		return "", e
	}
	root := filepath.Join(base, "WinGo", "ArchiveDropCache-v1")
	if e = os.MkdirAll(root, 0700); e != nil {
		return "", e
	}
	st, e := os.Lstat(root)
	if e != nil || !st.IsDir() || !model.IndexItemAllowed(st) {
		return "", errors.New("Archive drag cache is unavailable")
	}
	rows, e := os.ReadDir(root)
	if e != nil {
		return "", e
	}
	active := 0
	for _, v := range rows {
		if !strings.HasPrefix(v.Name(), "stage-") {
			continue
		}
		full := filepath.Join(root, v.Name())
		st, e := os.Lstat(full)
		if e != nil || !st.IsDir() || !model.IndexItemAllowed(st) {
			continue
		}
		mark := filepath.Join(full, ".wingo-archive-stage")
		m, e := os.Lstat(mark)
		if e != nil || !m.Mode().IsRegular() || !model.IndexItemAllowed(m) || m.Size() != int64(len(archiveStageMarker)) {
			continue
		}
		b, e := os.ReadFile(mark)
		if e != nil || string(b) != archiveStageMarker {
			continue
		}
		if time.Since(st.ModTime()) > archiveStageAge {
			cleanArchiveStage(full, st)
		} else {
			active++
		}
	}
	if active >= 32 {
		return "", errors.New("Archive drag cache is full; use Extract selected for now")
	}
	return root, nil
}
func prepareArchiveExport(ctx context.Context, source, folder string, selected []string, emit func(model.ArchiveProgress)) (r archiveExportResult) {
	r.archive, r.folder = source, folder
	base, e := archiveStageRoot()
	if e != nil {
		r.err = e
		return
	}
	r.stage, e = os.MkdirTemp(base, "stage-")
	if e != nil {
		r.err = e
		return
	}
	r.stageInfo, e = os.Lstat(r.stage)
	if e != nil {
		r.err = e
		return
	}
	defer func() {
		if r.err != nil {
			cleanArchiveStage(r.stage, r.stageInfo)
		}
	}()
	if e = os.WriteFile(filepath.Join(r.stage, ".wingo-archive-stage"), []byte(archiveStageMarker), 0600); e != nil {
		r.err = e
		return
	}
	src, e := os.Stat(source)
	if e != nil || !src.Mode().IsRegular() {
		r.err = errors.New("Archive is unavailable")
		return
	}
	work, cancel := context.WithCancel(ctx)
	defer cancel()
	tooBig := false
	dest, e := extractNativeArchive(work, source, r.stage, selected, func(p model.ArchiveProgress) {
		if p.TotalBytes > model.MaxArchiveDragBytes || p.Bytes > model.MaxArchiveDragBytes || p.Count > 2048 && p.Stage == "Extracting into new folder" {
			tooBig = true
			cancel()
		}
		if emit != nil {
			emit(p)
		}
	})
	if tooBig {
		r.err = errors.New("Selection exceeds drag limit; use Extract selected")
		return
	}
	if e != nil {
		r.err = e
		return
	}
	if e = ctx.Err(); e != nil {
		r.err = e
		return
	}
	live, e := os.Stat(source)
	if e != nil || !os.SameFile(src, live) || src.Size() != live.Size() || !src.ModTime().Equal(live.ModTime()) {
		r.err = errors.New("Archive changed while preparing drag")
		return
	}
	r.parent, r.entries, r.err = model.ArchiveDragPreparedEntries(dest, folder, selected)

	return
}
func (h *host) beginArchiveExport(row string) {
	if h.archiveExport.running || h.fileExportActive {
		return
	}
	a := &h.state.Archive
	if h.drag.Window != a.Path+"\x00"+a.Folder {
		h.drag.Active = true
		h.state.Status = "Archive changed; drag again"
		return
	}
	ids, e := a.ArchiveDragPlan(row)
	if e != nil {
		h.state.Status = e.Error()
		h.drag.Active = true
		h.redraw(h.hwnd)
		return
	}
	h.drag.Active = true
	ctx, cancel := context.WithCancel(context.Background())
	h.archiveExport = archiveExportHost{running: true, cancel: cancel, result: make(chan archiveExportResult, 1), progress: make(chan model.ArchiveProgress, 1)}
	result, progress, source, folder, hwnd := h.archiveExport.result, h.archiveExport.progress, a.Path, a.Folder, h.hwnd
	h.state.Status = "Preparing archive drag…"
	h.redraw(h.hwnd)
	go func() {
		r := prepareArchiveExport(ctx, source, folder, ids, func(p model.ArchiveProgress) {
			select {
			case progress <- p:
				pPostMessage.Call(hwnd, archiveDragMessage, 0, 0)
			default:
			}
		})
		result <- r
		pPostMessage.Call(hwnd, archiveDragMessage, 0, 0)
	}()
}
func (h *host) cancelArchiveExport() {
	if h.archiveExport.running && h.archiveExport.cancel != nil {
		h.archiveExport.cancel()
	}
}
func (h *host) finishArchiveExport() {
	if !h.archiveExport.running {
		return
	}
	select {
	case p := <-h.archiveExport.progress:
		if p.TotalBytes > 0 {
			h.state.Status = fmt.Sprintf("Preparing drag: %d%%", min(100, p.Bytes*100/p.TotalBytes))
		} else if p.Stage != "" {
			h.state.Status = p.Stage
		}
	default:
	}
	select {
	case r := <-h.archiveExport.result:
		h.archiveExport.cancel()
		h.archiveExport = archiveExportHost{}
		down, _, _ := pArchiveAsyncKey.Call(1)
		held := int16(down) < 0
		active := h.drag.Active && strings.HasPrefix(h.drag.Action, "archive-export:") && h.state.Archive.Path == r.archive && h.state.Archive.Folder == r.folder
		h.drag = dragState{}
		h.leftButtonDown = false
		h.pressed = ""
		pReleaseCapture.Call()
		if r.err != nil || !held || !active {
			cleanArchiveStage(r.stage, r.stageInfo)
			h.state.Status = "Drag canceled"
			if r.err != nil && !errors.Is(r.err, context.Canceled) {
				h.state.Status = r.err.Error()
			}
			return
		}
		h.fileExportActive = true
		h.state.Status = ""
		h.redraw(h.hwnd)
		accepted, e := nativeFileDrag(h.hwnd, r.parent, r.entries)
		h.fileExportActive = false
		if !accepted {
			cleanArchiveStage(r.stage, r.stageInfo)
		}
		if e != nil {
			h.state.Status = e.Error()
		} else if accepted {
			h.state.Status = "Drop accepted (copy only)"
		} else {
			h.state.Status = "Drag canceled"
		}
	default:
	}
}
