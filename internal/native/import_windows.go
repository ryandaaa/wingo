//go:build windows

package native

import (
	"github.com/ryandaaa/wingo/internal/model"
	"os"
	"path/filepath"
	"strings"
)

type importResult struct {
	folder, selected string
	err              error
	openAfter        bool
}

func (h *host) beginImport(paths []string) {
	h.beginImportAt(paths, h.state.Explorer.Tab().Current.Path, false)
}
func (h *host) beginImportAt(paths []string, folder string, drop bool) bool {
	ex := &h.state.Explorer
	if ex.NamespaceKey() != "" || ex.FindLocked {
		h.state.Status = "This shell location is read-only"
		return false
	}
	if h.importBusy || h.liveFileBusy || h.recycleRestoreBusy || h.state.FileJob.Active {
		h.state.Status = "A file copy is already in progress"
		return false
	}
	if !ex.CanEdit() {
		h.state.Status = "Enable editing to copy files here"
		return false
	}
	if folder == "" || !model.Inside(ex.Root, folder) {
		h.state.Status = "Open an editable folder first"
		return false
	}
	st, e := os.Lstat(folder)
	if e != nil || !st.IsDir() || !model.IndexItemAllowed(st) {
		h.state.Status = "Destination unavailable"
		return false
	}
	if len(paths) == 0 || len(paths) > 128 {
		h.state.Status = "Choose 1–128 files"
		return false
	}
	if drop {
		for _, source := range paths {
			info, e := os.Lstat(source)
			if e == nil && !ex.LiveEdit && !info.Mode().IsRegular() {
				h.state.Status = "Sandbox import accepts ordinary files; live editing supports folder copies"
				return false
			}
			if e != nil || !model.IndexItemAllowed(info) || strings.EqualFold(filepath.Clean(filepath.Dir(source)), filepath.Clean(folder)) || model.Inside(source, folder) {
				h.state.Status = "A dropped item is unavailable, already here, or contains the destination"
				return false
			}
		}
	}
	if ex.LiveEdit {
		h.beginLiveFile(model.LiveFilePlan{Op: "copy", Destination: folder, Sources: paths})
		return h.liveFileBusy
	}
	h.importBusy = true
	h.state.Status = "Copying files…"
	if h.importResult == nil {
		h.importResult = make(chan importResult, 1)
	}
	ch, hwnd, root := h.importResult, h.hwnd, ex.Root
	go func() {
		e := model.NewExplorer(root)
		e.Jump(folder)
		err := e.Import(paths)
		ch <- importResult{folder: folder, selected: e.Tab().Current.Selected, err: err}
		pPostMessage.Call(hwnd, 0x8016, 0, 0)
	}()
	return true
}

func (h *host) finishImport() {
	select {
	case r := <-h.importResult:
		h.importBusy = false
		if r.err != nil {
			h.state.Status = r.err.Error()
		} else {
			if r.openAfter && r.selected != "" {
				// Open only the explicitly chosen disposable copy.
				h.state.Explorer.InvalidateListings()
				h.state.InvalidateIndex()
				h.openPath(r.selected)
				return
			}
			h.state.Status = "Files copied into preview"
			h.state.Notify("Files", "Copy complete", "Files copied into the preview workspace.", "folder-open")
			if h.state.Explorer.Tab().Current.Path == r.folder {
				h.state.Explorer.Select(r.selected)
			}
			h.state.Explorer.InvalidateListings()
			h.state.InvalidateIndex()
		}
	default:
	}
}
