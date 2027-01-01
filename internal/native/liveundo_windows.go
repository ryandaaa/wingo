//go:build windows

package native

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"unsafe"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
)

type liveUndoRecord struct {
	Root, Original, Current string
	Identity                recycleIdentity
	Dir                     bool
}

func liveUndoIdentity(path string) (recycleIdentity, bool, bool) {
	info, err := os.Lstat(path)
	if err != nil || info.Mode()&os.ModeSymlink != 0 || (!info.IsDir() && !info.Mode().IsRegular()) {
		return recycleIdentity{}, false, false
	}
	h, attrs, err := recycleOpen(path, windows.FILE_READ_ATTRIBUTES, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE, info.IsDir())
	if err != nil {
		return recycleIdentity{}, false, false
	}
	windows.CloseHandle(h)
	id := recycleIdentityOf(attrs)
	return id, info.IsDir(), id.High != 0 || id.Low != 0
}

// Record only a clean, one-item rename/move on the same local volume, with no
// existing destination before the operation. Conflicted/merged/copy/delete and
// multipart operations retain Windows' own undo record, not an invented one.
func prepareLiveUndo(plan model.LiveFilePlan) *liveUndoRecord {
	p, err := plan.Validate()
	if err != nil || len(p.Sources) != 1 || (p.Op != "move" && p.Op != "rename") {
		return nil
	}
	original := p.Sources[0]
	current := filepath.Join(filepath.Dir(original), p.Name)
	if p.Op == "move" {
		current = filepath.Join(p.Destination, filepath.Base(original))
	}
	volume := filepath.VolumeName(original)
	if len(volume) != 2 || volume[1] != ':' || !strings.EqualFold(volume, filepath.VolumeName(current)) {
		return nil
	}
	if _, err := model.ValidRestoreDestination(original, volume+`\`); err != nil {
		return nil
	}
	if _, err := model.ValidRestoreDestination(current, volume+`\`); err != nil {
		return nil
	}
	if _, err := os.Lstat(current); !os.IsNotExist(err) {
		return nil
	}
	id, dir, ok := liveUndoIdentity(original)
	if !ok {
		return nil
	}
	return &liveUndoRecord{Root: p.Root, Original: original, Current: current, Identity: id, Dir: dir}
}
func verifyLiveUndo(record *liveUndoRecord) *liveUndoRecord {
	if record == nil {
		return nil
	}
	if _, err := os.Lstat(record.Original); !os.IsNotExist(err) {
		return nil
	}
	id, dir, ok := liveUndoIdentity(record.Current)
	if !ok || id != record.Identity || dir != record.Dir {
		return nil
	}
	return record
}
func executeLiveUndo(record liveUndoRecord) error {
	// The reverse action is rooted and revalidated before any mutation.
	if !model.Inside(record.Root, record.Original) || !model.Inside(record.Root, record.Current) {
		return errors.New("Undo item is outside the editable root")
	}
	reverse := model.LiveFilePlan{Root: record.Root, Op: "move", Sources: []string{record.Current}, Destination: filepath.Dir(record.Original)}
	if strings.EqualFold(filepath.Dir(record.Original), filepath.Dir(record.Current)) {
		reverse.Op = "rename"
		reverse.Name = filepath.Base(record.Original)
		reverse.Destination = ""
	}
	validated, err := reverse.Validate()
	if err != nil {
		return err
	}
	if !strings.EqualFold(validated.Sources[0], record.Current) {
		return errors.New("Undo path changed")
	}
	if _, err := os.Lstat(record.Original); !os.IsNotExist(err) {
		return errors.New("Original name is no longer free; nothing overwritten")
	}
	volume := filepath.VolumeName(record.Original)
	if len(volume) != 2 || volume[1] != ':' || !strings.EqualFold(volume, filepath.VolumeName(record.Current)) {
		return errors.New("Undo is not on the same local volume")
	}
	if _, err := model.ValidRestoreDestination(record.Original, volume+`\`); err != nil {
		return err
	}
	if _, err := model.ValidRestoreDestination(record.Current, volume+`\`); err != nil {
		return err
	}
	var pinned []windows.Handle
	defer func() {
		for i := len(pinned) - 1; i >= 0; i-- {
			windows.CloseHandle(pinned[i])
		}
	}()
	// Pin every ancestor without follow-links, then perform a handle-relative,
	// no-replacement rename into the exact original parent.
	pinParent := func(path string) (windows.Handle, error) {
		root := filepath.VolumeName(path) + `\`
		parts := strings.Split(strings.TrimPrefix(filepath.Dir(path), root), `\`)
		h, e := recycleOpenDir(root)
		if e != nil {
			return windows.InvalidHandle, e
		}
		pinned = append(pinned, h)
		for _, p := range parts {
			if p == "" || p == "." {
				continue
			}
			root = filepath.Join(root, p)
			h, e = recycleOpenDir(root)
			if e != nil {
				return windows.InvalidHandle, e
			}
			pinned = append(pinned, h)
		}
		return h, nil
	}
	if _, err := pinParent(record.Current); err != nil {
		return err
	}
	parent, err := pinParent(record.Original)
	if err != nil {
		return err
	}
	source, info, err := recycleOpen(record.Current, windows.DELETE|windows.FILE_READ_ATTRIBUTES, windows.FILE_SHARE_READ, record.Dir)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(source)
	if recycleIdentityOf(info) != record.Identity {
		return errors.New("Undo item changed; nothing moved")
	}
	rename := renameRecycleHandle
	if strings.EqualFold(filepath.Dir(record.Original), filepath.Dir(record.Current)) {
		rename = renameSameParentHandle
	}
	if err := rename(source, parent, filepath.Base(record.Original)); err != nil {
		return fmt.Errorf("Undo not completed (no overwrite): %w", err)
	}
	return nil
}
func (h *host) beginLiveUndo() {
	if h.liveFileBusy || h.recycleRestoreBusy {
		h.state.Status = "Wait for the current file operation"
		return
	}
	if h.liveUndo == nil {
		h.state.Status = "No safe WinGo undo record; use Windows File Explorer or Recycle Bin"
		return
	}
	record := *h.liveUndo
	if !strings.EqualFold(record.Root, h.state.Explorer.Root) {
		h.state.Status = "Undo belongs to another editable folder"
		return
	}
	title, _ := windows.UTF16PtrFromString("Undo last file move?")
	msg, _ := windows.UTF16PtrFromString("Return this item to its original location?\n\n" + record.Current + "\n→ " + record.Original + "\n\nExisting files will not be overwritten.")
	answer, _, _ := pNoteMessage.Call(h.hwnd, uintptr(unsafe.Pointer(msg)), uintptr(unsafe.Pointer(title)), 0x134)
	runtime.KeepAlive(title)
	runtime.KeepAlive(msg)
	if answer != 6 {
		return
	}
	h.liveFileBusy = true
	h.state.FileJob = model.FileJobView{}
	h.state.Status = "Returning the selected item…"
	if h.liveFileResult == nil {
		h.liveFileResult = make(chan liveFileResult, 1)
	}
	ch, hwnd := h.liveFileResult, h.hwnd
	go func() {
		ch <- liveFileResult{plan: model.LiveFilePlan{Op: "undo"}, err: executeLiveUndo(record)}
		pPostMessage.Call(hwnd, 0x802d, 0, 0)
	}()
}
