//go:build windows

package native

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
)

type desktopFilesResult struct {
	roots   []string
	entries []model.Entry
	limited bool
	err     error
}

// The overlay is an explicit user choice to display their Desktop; read only
// shallow entries from the two Windows known Desktop locations. No recursive
// home scan, content inspection, network discovery, or changes to files.
func scanDesktopFiles() desktopFilesResult {
	var r desktopFilesResult
	for _, known := range []*windows.KNOWNFOLDERID{windows.FOLDERID_Desktop, windows.FOLDERID_PublicDesktop} {
		if len(r.entries) >= model.MaxDesktopFiles {
			r.limited = true
			break
		}
		root, err := windows.KnownFolderPath(known, windows.KF_FLAG_DONT_VERIFY)
		if err != nil || root == "" {
			if r.err == nil {
				r.err = err
			}
			continue
		}
		if strings.HasPrefix(root, `\\`) {
			r.err = errors.New("Remote Desktop location not read automatically")
			continue
		}
		root = filepath.Clean(root)
		if !filepath.IsAbs(root) {
			continue
		}
		f, err := os.Open(root)
		if err != nil {
			if r.err == nil {
				r.err = err
			}
			continue
		}
		r.roots = append(r.roots, root)
		count := model.MaxDesktopFiles - len(r.entries)
		items, err := f.ReadDir(count + 1)
		f.Close()
		if err != nil && err != io.EOF && r.err == nil {
			r.err = err
		}
		if len(items) > count {
			r.limited = true
			items = items[:count]
		}
		for _, d := range items {
			if strings.EqualFold(d.Name(), "desktop.ini") {
				continue
			}
			e := model.Entry{Name: d.Name(), Path: filepath.Join(root, d.Name()), Dir: d.IsDir(), Link: d.Type()&os.ModeSymlink != 0}
			if info, err := d.Info(); err == nil {
				if attr, ok := info.Sys().(*syscall.Win32FileAttributeData); ok && attr.FileAttributes&(windows.FILE_ATTRIBUTE_HIDDEN|windows.FILE_ATTRIBUTE_SYSTEM) != 0 {
					continue
				}
				e.InfoKnown = true
				e.Size = info.Size()
				e.Modified = info.ModTime()
			}
			r.entries = append(r.entries, e)
		}
	}
	return r
}
func (h *host) requestDesktopFiles(force bool) {
	if !h.state.IndependentDesktop() || h.desktopFilesBusy {
		return
	}
	if !force && time.Since(h.desktopFilesAt) < 5*time.Second {
		return
	}
	h.desktopFilesBusy = true
	h.desktopFilesAt = time.Now()
	if h.desktopFileResults == nil {
		h.desktopFileResults = make(chan desktopFilesResult, 1)
	}
	ch, hwnd := h.desktopFileResults, h.hwnd
	go func() { ch <- scanDesktopFiles(); pPostMessage.Call(hwnd, 0x8042, 0, 0) }()
}
func (h *host) finishDesktopFiles() {
	select {
	case r := <-h.desktopFileResults:
		h.desktopFilesBusy = false
		if len(r.roots) > 0 {
			old := map[string]model.Entry{}
			for _, d := range h.state.DesktopFiles {
				old[d.ID] = d.Entry
			}
			h.state.SetDesktopFiles(r.roots, r.entries, r.limited)
			for _, d := range h.state.DesktopFiles {
				if p, ok := old[d.ID]; ok && (p.Size != d.Entry.Size || !p.Modified.Equal(d.Entry.Modified)) {
					delete(h.iconLoader.Sources, d.ID)
					delete(h.state.NativeIcons, d.ID)
				}
			}
			h.reconcileDesktopIcons()
		}
		if r.err != nil && len(r.roots) == 0 {
			h.state.Status = "Desktop files unavailable — use Open Desktop folder"
		}
	default:
	}
}
func (h *host) openDesktopFile(id string) bool {
	v, ok := h.state.DesktopFileAt(id)
	if !ok {
		return true
	}
	// Only a currently rendered Desktop identity can launch; never accept a
	// path supplied directly as an action. Opening is a deliberate user click.
	info, err := os.Stat(v.Entry.Path)
	if err != nil {
		h.state.Status = err.Error()
		return true
	}
	if info.IsDir() {
		return h.launchSurface("files", v.Entry.Path)
	}
	if err = shellOpen(v.Entry.Path, h.hwnd); err != nil {
		h.state.Status = err.Error()
	} else {
		h.state.Status = ""
	}
	return true
}

type desktopRecycleResult struct {
	id  string
	err error
}

func (h *host) beginDesktopShortcutRecycle(id string) {
	if h.smoke != nil || !h.state.NativeMode || !h.state.IndependentDesktop() || h.liveFileBusy {
		return
	}
	d, ok := h.state.DesktopFileAt(id)
	if !ok || d.Entry.Dir || d.Entry.Link || !d.Entry.InfoKnown {
		return
	}
	ext := strings.ToLower(filepath.Ext(d.Entry.Name))
	if ext != ".lnk" && ext != ".url" {
		return
	}
	root, err := windows.KnownFolderPath(windows.FOLDERID_Desktop, windows.KF_FLAG_DONT_VERIFY)
	if err != nil || !strings.EqualFold(filepath.Clean(root), filepath.Dir(d.Entry.Path)) {
		h.state.Status = "Only shortcuts on your personal Desktop can be recycled here"
		return
	}
	if err = ValidateEditableRoot(root); err != nil {
		h.state.Status = err.Error()
		return
	}
	vol, _ := windows.UTF16PtrFromString(filepath.VolumeName(root) + "\\")
	if vol == nil || windows.GetDriveType(vol) != windows.DRIVE_FIXED {
		h.state.Status = "Shortcut is not on a fixed local drive"
		return
	}
	st, err := os.Lstat(d.Entry.Path)
	if err != nil || !st.Mode().IsRegular() || st.Size() != d.Entry.Size || !st.ModTime().Equal(d.Entry.Modified) {
		h.state.Status = "Shortcut changed; drag it again"
		return
	}
	ident, dir, ok := liveUndoIdentity(d.Entry.Path)
	if !ok || dir {
		h.state.Status = "Shortcut identity could not be verified"
		return
	}
	p := model.LiveFilePlan{Root: root, Op: "delete", Sources: []string{d.Entry.Path}}
	job := newLiveFileProgress(0, p)
	job.RecycleOnlyPath = d.Entry.Path
	job.RecycleIdentity = ident
	h.liveFileBusy = true
	h.desktopRecycleResult = make(chan desktopRecycleResult, 1)
	ch, hwnd := h.desktopRecycleResult, h.hwnd
	h.state.Status = "Moving shortcut to Recycle Bin"
	go func() {
		err := runLiveFileOperation(hwnd, p, job)
		v := job.complete(err)
		if err == nil && !v.AllConfirmed() {
			err = errors.New("Windows did not confirm recycling")
		}
		ch <- desktopRecycleResult{id, err}
		pPostMessage.Call(hwnd, 0x8043, 0, 0)
	}()
}
func (h *host) finishDesktopShortcutRecycle() {
	if h.desktopRecycleResult == nil {
		return
	}
	select {
	case r := <-h.desktopRecycleResult:
		h.liveFileBusy = false
		h.desktopRecycleResult = nil
		if r.err != nil {
			h.state.Status = "Shortcut recycle not confirmed: " + r.err.Error()
		} else {
			h.state.Status = "Shortcut moved to Recycle Bin"
			for i, f := range h.state.DesktopFiles {
				if f.ID == r.id {
					h.state.DesktopFiles = append(h.state.DesktopFiles[:i], h.state.DesktopFiles[i+1:]...)
					break
				}
			}
		}
		h.desktopFilesAt = time.Time{}
		h.requestDesktopFiles(true)
	default:
	}
}
