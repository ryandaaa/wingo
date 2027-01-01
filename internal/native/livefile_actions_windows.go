//go:build windows

package native

import (
	"errors"
	"golang.org/x/sys/windows"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"unsafe"

	"github.com/ryandaaa/wingo/internal/model"
)

type liveFileResult struct {
	plan model.LiveFilePlan
	err  error
	undo *liveUndoRecord
	view model.FileJobView
}

func (h *host) beginLiveFile(p model.LiveFilePlan) {
	if h.liveFileBusy || h.recycleRestoreBusy {
		h.state.Status = "A file operation is in progress"
		return
	}
	if !h.state.Explorer.LiveEdit || !h.state.Explorer.CanEdit() {
		return
	}
	p.Root = h.state.Explorer.Root
	p.Sources = append([]string(nil), p.Sources...)
	h.clearLiveHistory()
	h.liveFileBusy = true
	h.state.Status = ""
	job := newLiveFileProgress(h.hwnd, p)
	h.liveJob = job
	h.state.FileJob = job.Tracker.Snapshot()
	if h.liveFileResult == nil {
		h.liveFileResult = make(chan liveFileResult, 1)
	}
	ch, hwnd := h.liveFileResult, h.hwnd
	go func() {
		candidate := prepareLiveUndo(p)
		err := runLiveFileOperation(hwnd, p, job)
		var undo *liveUndoRecord
		view := job.complete(err)
		if err == nil && !view.Aborted && (!view.Tracking || view.AllConfirmed()) {
			undo = verifyLiveUndo(candidate)
		}
		ch <- liveFileResult{plan: p, err: err, undo: undo, view: view}
		pPostMessage.Call(hwnd, 0x802d, 0, 0)
	}()
}
func (h *host) finishLiveFile() {
	select {
	case result := <-h.liveFileResult:
		h.liveFileBusy = false
		if result.plan.Op == "portable-copy" {
			h.portableCopyBusy = false
		}
		if result.plan.Op == "undo" || result.plan.Op == "redo" {
			if result.err != nil {
				h.state.Status = result.err.Error()
			} else {
				h.setLiveHistory(result.undo)
				if result.plan.Op == "redo" {
					h.state.Status = "Move or rename repeated"
					h.state.Notify("Files", "Redo finished", "The selected move or rename was repeated.", "folder-open")
				} else {
					h.state.Status = "Item returned to its original location"
					h.state.Notify("Files", "Undo finished", "The selected item was returned.", "folder-open")
				}
			}
		} else {
			h.liveJob = nil
			h.state.FileJob = result.view
			h.state.Status = ""
			h.setLiveHistory(result.undo)
			if result.view.AllConfirmed() {
				h.state.Notify("Files", "File operation finished", "Windows confirmed all requested items.", "folder-open")
			}
			if result.err == nil {
				h.state.Explorer.Select("")
			}
		}
		// Never reuse an internal cut list after an interrupted or partly
		// successful move; the user must choose the current items again.
		if result.plan.Op == "move" || result.plan.Op == "undo" || result.plan.Op == "redo" {
			h.liveCut = nil
			h.liveCutSeq = 0
		}

		h.state.Explorer.InvalidateListings()
		h.state.InvalidateIndex()
		if result.plan.Op == "newfolder" && result.err == nil && result.view.AllConfirmed() && h.state.Window == "Files" && h.state.Explorer.Tab().Current.Path == result.plan.Destination {
			path := filepath.Join(result.plan.Destination, result.plan.Name)
			if info, err := os.Lstat(path); err == nil && info.IsDir() && info.Mode()&os.ModeSymlink == 0 {
				h.state.FileJob = model.FileJobView{}
				h.state.BeginInlineRename(path)
			}
		}
	default:
	}
}
func (h *host) liveFileAction(a string) bool {
	ex := &h.state.Explorer
	if ex.FindLocked && h.state.Window == "Files" {
		// Recursive-search rows are read-only, but the lock must cover
		// only file mutations, not unrelated system actions. Otherwise
		// this earlier dispatcher silently consumes folderfind:parent,
		// folderfind:select and folderfind:close before their handlers.
		return a == "newfolder" || strings.HasPrefix(a, "fileop:") ||
			(a == "submit" && (h.state.Focus == "folder" || h.state.Focus == "rename"))
	}
	if !ex.LiveEdit || h.state.Window != "Files" {
		return false
	}
	if a == "newfolder" {
		if h.liveFileBusy || h.recycleRestoreBusy {
			return true
		}
		parent := ex.Tab().Current.Path
		if parent == "" || ex.Tab().Special != "" || !ex.CanEdit() || !model.Inside(ex.Root, parent) {
			h.state.Status = "Open an editable folder first"
			return true
		}
		name, err := model.NextFolderName(parent)
		if err != nil {
			h.state.Status = err.Error()
			return true
		}
		h.beginLiveFile(model.LiveFilePlan{Op: "newfolder", Destination: parent, Name: name})
		return true
	}
	if a == "submit" {
		return h.liveFileSubmit()
	}
	cmd, ok := strings.CutPrefix(a, "fileop:")
	if !ok {
		return false
	}
	switch cmd {
	case "copy", "cut":
		paths := ex.SelectedPaths()
		if len(paths) == 0 || len(paths) > 128 {
			h.state.Status = "Select 1–128 items"
			return true
		}
		if h.liveFileBusy {
			return true
		}
		h.liveCut = nil
		// Keep external clipboard effect COPY. A move is only performed in this
		// WinGo instance after matching its own cut list exactly.
		if err := writeFileClipboard(h.hwnd, paths, false); err != nil {
			h.state.Status = err.Error()
			return true
		}
		if cmd == "cut" {
			h.liveCut = append([]string(nil), paths...)
			h.liveCutSeq, _, _ = pClipSequence.Call()
			h.state.Status = "Cut — choose a destination inside this folder"
		} else {
			h.state.Status = "Copied"
		}
		return true
	case "paste":
		list, err := readFileClipboard(h.hwnd)
		if err != nil {
			h.state.Status = err.Error()
			return true
		}
		op := "copy"
		seq, _, _ := pClipSequence.Call()
		same := seq != 0 && seq == h.liveCutSeq && len(list) > 0 && len(list) == len(h.liveCut)
		for i, p := range list {
			if !same || !strings.EqualFold(p, h.liveCut[i]) {
				same = false
				break
			}
		}
		if same {
			op = "move"
		}
		h.beginLiveFile(model.LiveFilePlan{Op: op, Destination: ex.Tab().Current.Path, Sources: list})
	case "rename":
		if len(ex.SelectedPaths()) > 1 {
			return h.batchRenameAction("batch-rename:open")
		}
		if h.liveFileBusy {
			return true
		}
		h.state.Act(a)
	case "delete":
		h.beginLiveFile(model.LiveFilePlan{Op: "delete", Sources: ex.SelectedPaths()})
	case "undo":
		h.beginLiveUndo(false)
	case "redo":
		h.beginLiveUndo(true)
	case "restore":
		h.state.Status = "Use Windows File Explorer or Recycle Bin to undo this native operation"
	default:
		return false
	}
	return true
}
func (h *host) liveFileSubmit() bool {
	ex := &h.state.Explorer
	if !ex.LiveEdit {
		return false
	}
	f := h.state.Focus
	if f != "folder" && f != "rename" {
		return false
	}
	if h.liveFileBusy || h.recycleRestoreBusy {
		h.state.Status = "Wait for the current operation"
		return true
	}
	if f == "rename" {
		if !h.state.InlineRenameValid() {
			h.state.SetFocus("")
			return true
		}
		if h.state.Query == filepath.Base(h.state.RenameTarget) {
			h.state.SetFocus("")
			return true
		}
	}
	p := model.LiveFilePlan{Name: h.state.Query}
	if f == "folder" {
		p.Op = "newfolder"
		p.Destination = ex.Tab().Current.Path
	} else {
		p.Op = "rename"
		p.Sources = ex.SelectedPaths()
	}
	if p.Name == "" || filepath.Base(p.Name) != p.Name {
		h.state.Status = "Enter a valid file or folder name"
		return true
	}
	h.state.Focus = ""
	h.state.Query = ""
	h.beginLiveFile(p)
	return true
}

// The preview writes only into explicitly chosen ordinary folders on a
// local fixed/removable drive. A UNC/mapped drive or an entire volume remains
// browse-only, even when launching through the explicit edit-root argument.
func ValidateEditableRoot(path string) error {
	vol := filepath.VolumeName(path)
	if !filepath.IsAbs(path) || len(vol) != 2 || vol[1] != ':' || len(filepath.Clean(path)) <= 3 {
		return errors.New("Choose an ordinary local folder, not an entire drive or network share")
	}
	ptr, err := windows.UTF16PtrFromString(vol + "\\")
	if err != nil {
		return errors.New("Invalid editable folder")
	}
	drive := windows.GetDriveType(ptr)
	if drive != windows.DRIVE_FIXED && drive != windows.DRIVE_REMOVABLE {
		return errors.New("Editable folders must be on a local drive")
	}
	info, err := os.Lstat(path)
	if err != nil || !info.IsDir() || !model.IndexItemAllowed(info) {
		return errors.New("Editable folder is unavailable or linked")
	}
	real, err := filepath.EvalSymlinks(path)
	if err != nil || !model.SamePathSpelling(path, real) {
		return errors.New("Choose a folder without linked parent paths")
	}
	return nil
}

func (h *host) confirmLiveEdit() {
	ex := &h.state.Explorer
	if !ex.CanEnableLiveEdit() || h.state.Window != "Files" {
		return
	}
	path := ex.Tab().Current.Path
	if path == "" || !model.Inside(ex.Root, path) {
		return
	}
	real, err := filepath.EvalSymlinks(path)
	root, rootErr := filepath.EvalSymlinks(ex.Root)
	if err != nil || rootErr != nil || !model.Inside(root, real) || !model.SamePathSpelling(path, real) || !model.SamePathSpelling(ex.Root, root) {
		h.state.Status = "Folder is unavailable"
		return
	}
	if err := ValidateEditableRoot(real); err != nil {
		h.state.Status = err.Error()
		return
	}
	title, _ := windows.UTF16PtrFromString("Enable real file editing?")
	msg, _ := windows.UTF16PtrFromString("Open a separate editable Files window for this folder?\n\n" + real + "\n\nCopy, move, rename and delete will use Windows file dialogs. Start with a disposable folder while WinGo is in preview.")
	r, _, _ := pNoteMessage.Call(h.hwnd, uintptr(unsafe.Pointer(msg)), uintptr(unsafe.Pointer(title)), 0x134)
	runtime.KeepAlive(msg)
	runtime.KeepAlive(title)
	if r == 6 {
		h.launchSurface("files-edit", real)
	}
}
