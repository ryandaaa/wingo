//go:build windows

package native

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
)

type pinnedRename struct {
	handle windows.Handle
	item   model.BatchRenameItem
}

func executeBatchRename(d model.BatchRenameDraft, job *liveFileProgress) error {
	return executeBatchRenameWith(d, job, renameSameParentHandle)
}

func executeBatchRenameWith(d model.BatchRenameDraft, job *liveFileProgress, rename func(windows.Handle, windows.Handle, string) error) error {
	defer recycleQuietThread()()
	items, err := d.Plan()
	if err != nil {
		return err
	}
	if err = ValidateEditableRoot(d.Root); err != nil {
		return err
	}
	volume := filepath.VolumeName(d.Folder)
	if len(volume) != 2 || volume[1] != ':' || !model.Inside(d.Root, d.Folder) {
		return errors.New("Invalid editable folder")
	}
	drive := volume + `\`
	if _, err := model.ValidRestoreDestination(d.Folder, drive); err != nil {
		return err
	}
	parts := strings.Split(d.Folder[3:], `\`)
	if len(parts) > 128 {
		return errors.New("Folder is too deeply nested")
	}
	var dirs []windows.Handle
	defer func() {
		for i := len(dirs) - 1; i >= 0; i-- {
			windows.CloseHandle(dirs[i])
		}
	}()
	dir := drive
	var parent windows.Handle
	for i := 0; i <= len(parts); i++ {
		parent, err = recycleOpenDir(dir)
		if err != nil {
			return err
		}
		dirs = append(dirs, parent)
		if i < len(parts) {
			dir = filepath.Join(dir, parts[i])
		}
	}
	var files []pinnedRename
	defer func() {
		for _, f := range files {
			windows.CloseHandle(f.handle)
		}
	}()
	// Entire plan preflights before the first rename. No reparse point or
	// occupied destination, no path-based moves. Source handles stay pinned.
	for _, item := range items {
		if job != nil && job.Tracker.CancelRequested() {
			job.Tracker.MarkAborted()
			return errors.New("Rename cancelled before changes")
		}
		if _, err := model.ValidRestoreDestination(item.Entry.Path, drive); err != nil {
			return err
		}
		target := filepath.Join(d.Folder, item.Name)
		if _, err := model.ValidRestoreDestination(target, drive); err != nil {
			return err
		}
		if _, err := os.Lstat(target); !os.IsNotExist(err) {
			return errors.New("A target name already exists; nothing renamed")
		}
		source, info, err := recycleOpen(item.Entry.Path, windows.DELETE|windows.FILE_READ_ATTRIBUTES, windows.FILE_SHARE_READ, false)
		if err != nil {
			return err
		}
		files = append(files, pinnedRename{source, item})
		if !checksumMetadata(item.Entry, info) {
			return errors.New("A selected file changed; nothing renamed")
		}
	}
	changed := 0
	var failure error
	for i, f := range files {
		if job != nil && job.Tracker.CancelRequested() {
			job.Tracker.MarkAborted()
			failure = errors.New("Rename cancelled")
			break
		}
		if err := rename(f.handle, parent, f.item.Name); err != nil {
			failure = err
			break
		}
		changed = i + 1
		if job != nil {
			job.Tracker.Progress(uint32(len(files)), uint32(changed))
			job.notify(false)
		}
	}
	if failure != nil {
		// Reverse only our completed handle-relative moves. Never replace a
		// name created by another process. Report residual modified names.
		residual := 0
		for i := changed - 1; i >= 0; i-- {
			f := files[i]
			if err := rename(f.handle, parent, filepath.Base(f.item.Entry.Path)); err != nil {
				residual++
			}
		}
		if residual > 0 {
			return fmt.Errorf("Rename interrupted; %d names could not be rolled back (nothing overwritten): %w", residual, failure)
		}
		return fmt.Errorf("Rename interrupted; all completed changes rolled back: %w", failure)
	}
	if job != nil {
		for _, f := range files {
			job.Tracker.Post(f.item.Entry.Path, 0, true)
		}
		job.Tracker.FinishCallback(0)
	}
	return nil
}

func (h *host) batchRenameAction(a string) bool {
	if !strings.HasPrefix(a, "batch-rename:") {
		return false
	}
	switch a {
	case "batch-rename:open":
		if h.liveFileBusy || h.recycleRestoreBusy || !h.state.BeginBatchRename() {
			h.state.Status = "Select 2–128 ordinary files in an editable folder"
		}
	case "batch-rename:close":
		h.state.CloseBatchRename()
	case "batch-rename:apply":
		if h.liveFileBusy || h.recycleRestoreBusy || !h.state.BatchRenameMatchesSelection() {
			h.state.Status = "Selection changed; reopen the rename preview"
			return true
		}
		d := h.state.BatchRename
		items, err := d.Plan()
		if err != nil {
			h.state.Status = err.Error()
			return true
		}
		sources := make([]string, len(items))
		for i, item := range items {
			sources[i] = item.Entry.Path
		}
		plan := model.LiveFilePlan{Root: d.Root, Op: "batch-rename", Sources: sources, Destination: d.Folder}
		h.state.CloseBatchRename()
		h.state.Status = ""
		h.liveFileBusy = true
		h.liveUndo = nil
		h.state.Explorer.LiveUndoAvailable = false
		job := newLiveFileProgress(h.hwnd, plan)
		job.Tracker.Track(sources)
		job.Tracker.EnableTracking()
		h.liveJob = job
		h.state.FileJob = job.Tracker.Snapshot()
		if h.liveFileResult == nil {
			h.liveFileResult = make(chan liveFileResult, 1)
		}
		ch, hwnd := h.liveFileResult, h.hwnd
		go func() {
			err := executeBatchRename(d, job)
			view := job.complete(err)
			ch <- liveFileResult{plan: plan, err: err, view: view}
			pPostMessage.Call(hwnd, 0x802d, 0, 0)
		}()
	}
	return true
}
