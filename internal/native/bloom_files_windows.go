//go:build windows

package native

import (
	"github.com/ryandaaa/wingo/internal/model"
	"os"
	"path/filepath"
	"strings"
)

func (h *host) bloomFilesAction(a string) bool {
	s := h.state
	if a == "recent:pick" {
		if h.smoke == nil && h.filesKeyScope() {
			h.pickRecentFile()
		}
		return true
	}
	if p, ok := strings.CutPrefix(a, "recent:details:"); ok {
		if s.RecentManaged && !nativeRecentAllowed() {
			s.ApplyWindowsRecent(false, nil, true)
			return true
		}
		s.ReviewRecentDetails(p)
		return true
	}
	if a == "pictures:choose" {
		if h.smoke == nil && s.PicturesSurface() {
			h.choosePictures()
		}
		return true
	}
	if a == "inspector:parent" {
		s.FilesDetailScroll = 0
		if t, ok := s.InspectorTarget(); ok && t.Folder && !t.Selected {
			h.fileNavigation("up")
		}
		return true
	}
	for _, prefix := range []string{"inspector:open:", "inspector:copy:", "inspector:poster:", "inspector:child:"} {
		p, ok := strings.CutPrefix(a, prefix)
		if !ok {
			continue
		}
		if h.smoke != nil {
			return true
		} // fixture smoke must never open/copy data
		if prefix == "inspector:poster:" || prefix == "inspector:child:" {
			v, valid := s.InspectorChild(p)
			if !valid {
				s.Status = "Folder entry changed"
				return true
			}
			h.openInspectorEntry(v.Path)
			return true
		}
		t, valid := s.InspectorTarget()
		if !valid || t.Path != p {
			return true
		}
		if prefix == "inspector:copy:" {
			if text, ok := model.CopyPathText(s.Explorer.Root, []string{p}); ok {
				if err := writeClipboard(h.hwnd, text); err != nil {
					s.Status = err.Error()
				} else {
					s.Status = "Path copied"
				}
			}
		} else if t.Selected {
			h.openInspectorEntry(p)
		}
		return true
	}
	return false
}
func (h *host) openInspectorEntry(p string) {
	h.state.FilesDetailScroll = 0
	if !model.Inside(h.state.Explorer.Root, p) {
		return
	}
	info, err := os.Lstat(p)
	if err != nil || info.Mode()&os.ModeSymlink != 0 {
		h.state.Status = "Folder entry is unavailable"
		return
	}
	if info.IsDir() {
		h.state.Act("go:" + p)
		return
	}
	if info.Mode().IsRegular() {
		h.openPath(p)
	}
}
func (h *host) pickRecentFile() {
	if h.importBusy || h.state.Explorer.FindLocked {
		return
	}
	root := h.state.Explorer.Root
	paths, err := chooseFiles(h.hwnd, "All files\x00*.*", "Open file", root, false)
	if err != nil {
		h.state.Status = err.Error()
		return
	}
	if len(paths) == 0 {
		return
	}
	p := paths[0]
	info, err := os.Lstat(p)
	if err != nil || !info.Mode().IsRegular() {
		h.state.Status = "Choose a regular file"
		return
	}
	if model.Inside(root, p) {
		h.openPath(p)
		return
	}
	if h.state.Explorer.ReadOnly {
		// The picker is explicit but history must remain within this browse
		// scope. A real external file opens without silently broadening it.
		if err := shellOpen(p, h.hwnd); err != nil {
			h.state.Status = err.Error()
		} else {
			h.state.Status = "Opened outside this workspace"
		}
		return
	}
	// In sample mode, use a disposable copy instead of opening/modifying a
	// real document from the user profile. Never track its original path.
	h.importBusy = true
	h.state.Status = "Opening a preview copy…"
	if h.importResult == nil {
		h.importResult = make(chan importResult, 1)
	}
	ch, hwnd := h.importResult, h.hwnd
	go func() {
		folder, err := os.MkdirTemp(root, "Opened-")
		selected := ""
		if err == nil {
			e := model.NewExplorer(root)
			e.Jump(folder)
			err = e.Import([]string{p})
			if err == nil {
				selected = e.Tab().Current.Selected
			}
		}
		if err != nil && folder != "" {
			_ = os.RemoveAll(folder)
		}
		ch <- importResult{folder: folder, selected: selected, err: err, openAfter: true}
		pPostMessage.Call(hwnd, 0x8016, 0, 0)
	}()
}
func (h *host) choosePictures() {
	ex := &h.state.Explorer
	editable := ex.CanEdit()
	paths, err := chooseFiles(h.hwnd, "Images\x00*.png;*.jpg;*.jpeg;*.gif;*.bmp;*.webp;*.tif;*.tiff;*.ico;*.heic;*.heif;*.avif", "Choose photos", ex.Tab().Current.Path, editable)
	if err != nil {
		h.state.Status = err.Error()
		return
	}
	if len(paths) == 0 {
		return
	}
	for _, p := range paths {
		if !model.IsPhoto(filepath.Base(p)) {
			h.state.Status = "Choose a supported image file"
			return
		}
	}
	if editable {
		h.beginImport(paths)
		return
	}
	// Browsing a real folder remains read-only; explicit image selection
	// opens the viewer, not an implicit copy into the user's Pictures.
	if h.state.IndependentWindow() {
		h.launchSurface("photo", paths[0])
	} else {
		h.state.Act("app:Photos")
		h.requestPhoto(paths[0])
	}
}
