//go:build windows

package native

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unsafe"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
)

func portableSafeName(name string) bool {
	if name == "" || strings.ContainsAny(name, `\/:`) {
		return false
	}
	_, err := model.ValidRestoreDestination(`C:\`+name, `C:\`)
	return err == nil
}

// No path-based creation after the selected drive is opened. The root handle
// and simple relative name bind operations to the exact verified directory.
func portableRelativeHandle(parent windows.Handle, name string, access, share, disposition, options uint32) (windows.Handle, error) {
	if !portableSafeName(name) {
		return windows.InvalidHandle, errors.New("Invalid destination component")
	}
	n, e := windows.NewNTUnicodeString(name)
	if e != nil {
		return windows.InvalidHandle, e
	}
	oa := windows.OBJECT_ATTRIBUTES{RootDirectory: parent, ObjectName: n, Attributes: windows.OBJ_CASE_INSENSITIVE}
	oa.Length = uint32(unsafe.Sizeof(oa))
	var h windows.Handle
	var status windows.IO_STATUS_BLOCK
	e = windows.NtCreateFile(&h, access|windows.SYNCHRONIZE, &oa, &status, nil, windows.FILE_ATTRIBUTE_NORMAL, share, disposition, options|windows.FILE_SYNCHRONOUS_IO_NONALERT|windows.FILE_OPEN_REPARSE_POINT, 0, 0)
	if e != nil {
		return windows.InvalidHandle, e
	}
	return h, nil
}

// Publish only complete, size-checked content. Every ancestor and the exact
// CREATE_NEW temp handle stay open against replacement; a failure removes
// only this handle, not a pathname that another process could replace.
func publishPortableCopy(folder, name string, size uint64, r io.Reader, job *liveFileProgress, deadline time.Time) (err error) {
	if !portableSafeName(name) || size > model.PortableCopyLimit {
		return errors.New("Unsupported portable filename or size")
	}
	drive := filepath.VolumeName(folder) + `\`
	if len(drive) != 3 || !recycleDriveOK(drive) {
		return errors.New("Choose an ordinary local drive folder")
	}
	if folder != drive {
		if _, err := model.ValidRestoreDestination(folder, drive); err != nil {
			return err
		}
	}
	target := filepath.Join(folder, name)
	if _, err := model.ValidRestoreDestination(target, drive); err != nil {
		return err
	}
	parts := []string{}
	if folder != drive {
		parts = strings.Split(folder[3:], `\`)
	}
	if len(parts) > 128 {
		return errors.New("Destination too deeply nested")
	}
	var pinned []windows.Handle
	defer func() {
		for i := len(pinned) - 1; i >= 0; i-- {
			windows.CloseHandle(pinned[i])
		}
	}()
	parent, err := recycleOpenDir(drive)
	if err != nil {
		return err
	}
	pinned = append(pinned, parent)
	for _, p := range parts {
		child, e := portableRelativeHandle(parent, p, windows.FILE_READ_ATTRIBUTES|windows.FILE_GENERIC_EXECUTE, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, windows.FILE_OPEN, windows.FILE_DIRECTORY_FILE)
		if e != nil {
			return e
		}
		pinned = append(pinned, child)
		var info windows.ByHandleFileInformation
		if err := windows.GetFileInformationByHandle(child, &info); err != nil || info.FileAttributes&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0 || info.FileAttributes&windows.FILE_ATTRIBUTE_DIRECTORY == 0 {
			return errors.New("Destination includes a link or unsupported folder")
		}
		parent = child
	}
	if _, e := os.Lstat(target); !os.IsNotExist(e) {
		return errors.New("Destination file already exists or is unavailable")
	}
	var random [16]byte
	if _, err = rand.Read(random[:]); err != nil {
		return err
	}
	temp := ".wingo-" + hex.EncodeToString(random[:]) + ".partial"
	handle, err := portableRelativeHandle(parent, temp, windows.GENERIC_WRITE|windows.DELETE|windows.FILE_READ_ATTRIBUTES, 0, windows.FILE_CREATE, windows.FILE_NON_DIRECTORY_FILE)
	if err != nil {
		return err
	}
	published := false
	defer func() {
		if !published {
			flag := byte(1)
			if e := windows.SetFileInformationByHandle(handle, windows.FileDispositionInfo, &flag, 1); e != nil {
				err = fmt.Errorf("Copy not published; temporary partial cleanup failed: %w", e)
			}
		}
		windows.CloseHandle(handle)
	}()
	buf := make([]byte, 256*1024)
	var done uint64
	check := func() error {
		if job != nil && job.Tracker.CancelRequested() {
			job.Tracker.MarkAborted()
			return errors.New("Copy cancelled")
		}
		if time.Now().After(deadline) {
			return errors.New("Device copy time limit reached")
		}
		return nil
	}
	for {
		if err = check(); err != nil {
			return err
		}
		n, e := r.Read(buf)
		if n < 0 || n > len(buf) || uint64(n) > size-done {
			return errors.New("Device file size changed during copy")
		}
		if n > 0 {
			if err = check(); err != nil {
				return err
			}
			var written uint32
			if err = windows.WriteFile(handle, buf[:n], &written, nil); err != nil {
				return err
			}
			if int(written) != n {
				return io.ErrShortWrite
			}
			done += uint64(n)
			if job != nil && size > 0 {
				job.Tracker.Progress(1000, uint32(done*1000/size))
				job.notify(false)
			}
		}
		if e == io.EOF {
			break
		}
		if e != nil {
			return e
		}
		if n == 0 {
			return io.ErrNoProgress
		}
	}
	if done != size {
		return io.ErrUnexpectedEOF
	}
	if err = windows.FlushFileBuffers(handle); err != nil {
		return err
	}
	if err = check(); err != nil {
		return err
	}
	if err = renameSameParentHandle(handle, parent, name); err != nil {
		return fmt.Errorf("Could not publish file (existing files are not replaced): %w", err)
	}
	published = true
	return nil
}

func (h *host) beginPortableCopy() {
	if h.liveFileBusy || h.recycleRestoreBusy || h.portableScanBusy || h.portableCopyBusy {
		h.state.Status = "Wait for current file operation"
		return
	}
	ex := &h.state.Explorer
	row, ok := ex.NamespaceEntry(ex.Tab().Current.Selected)
	route, found := h.portableFileRoutes[model.PortableFilePrefix+row.ID]
	if !ok || !found || !row.PortableCopyable || row.Dir || !route.Copyable || route.ParentKey != ex.NamespaceKey() || route.Name != row.Name || route.Size != row.Size {
		h.state.Status = "Select a supported portable file again"
		return
	}
	folder, err := chooseFolder(h.hwnd, "", "Copy "+row.Name+" to folder")
	if err != nil {
		h.state.Status = err.Error()
		return
	}
	if folder == "" {
		return
	}
	plan := model.LiveFilePlan{Op: "portable-copy", Sources: []string{row.ID}, Destination: folder}
	h.liveFileBusy = true
	h.portableCopyBusy = true
	h.liveUndo = nil
	h.state.Explorer.LiveUndoAvailable = false
	job := newLiveFileProgress(h.hwnd, plan)
	job.Tracker.Track(plan.Sources)
	job.Tracker.EnableTracking()
	h.liveJob = job
	h.state.FileJob = job.Tracker.Snapshot()
	if h.liveFileResult == nil {
		h.liveFileResult = make(chan liveFileResult, 1)
	}
	ch, hwnd := h.liveFileResult, h.hwnd
	go func() {
		err := copyPortableFile(route, folder, job)
		if err == nil {
			job.Tracker.Post(row.ID, 0, true)
			job.Tracker.FinishCallback(0)
		}
		ch <- liveFileResult{plan: plan, err: err, view: job.complete(err)}
		pPostMessage.Call(hwnd, 0x802d, 0, 0)
	}()
}
