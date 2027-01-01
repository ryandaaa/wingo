//go:build windows

package native

import (
	"context"
	"github.com/ryandaaa/wingo/internal/model"
	"path"
	"path/filepath"
	"strings"
)

type archiveLoad struct {
	generation uint64
	archive    model.Archive
	dest       string
	err        error
	extracting bool
	progress   *model.ArchiveProgress
}

func (h *host) archiveRequest(p string) {
	if h.state.Archive.Extracting || h.state.Archive.Busy {
		return
	}
	h.archiveGeneration++
	gen := h.archiveGeneration
	h.state.Archive = model.Archive{Path: p, Busy: true}
	h.state.Status = ""
	if h.archiveResults == nil {
		h.archiveResults = make(chan archiveLoad, 8)
	}
	ctx, cancel := context.WithCancel(context.Background())
	h.archiveCancel = cancel
	ch, hwnd := h.archiveResults, h.hwnd
	go func() {
		ch <- archiveLoad{generation: gen, archive: readNativeArchive(ctx, p, func(p model.ArchiveProgress) {
			ch <- archiveLoad{generation: gen, progress: &p}
			pPostMessage.Call(hwnd, 0x8024, 0, 0)
		})}
		pPostMessage.Call(hwnd, 0x8024, 0, 0)
	}()
}
func (h *host) archiveFinish() {
	for {
		select {
		case r := <-h.archiveResults:
			if r.generation != h.archiveGeneration {
				continue
			}
			if r.progress != nil {
				h.state.Archive.Progress = *r.progress
				continue
			}
			if r.extracting {
				h.state.Archive.Extracting = false
				h.state.Archive.CancelRequested = false
				h.state.Archive.Progress = model.ArchiveProgress{}
				if h.archiveCancel != nil {
					h.archiveCancel()
					h.archiveCancel = nil
				}
				if r.err != nil {
					h.state.Archive.ExtractError = r.err.Error()
					h.state.Status = ""
				} else {
					h.state.Status = "Extracted to " + r.dest
					h.state.Notify("Archives", "Extraction complete", "Files extracted into the selected destination.", "file-archive")
					h.state.Archive.Extracted = r.dest
					if h.state.Archive.OpenAfter {
						h.launchSurface("files", r.dest)
					}
				}
			} else {
				if h.archiveCancel != nil {
					h.archiveCancel()
					h.archiveCancel = nil
				}
				h.state.Archive = r.archive
			}
		default:
			return
		}
	}
}
func (h *host) archiveExtract() {
	a := &h.state.Archive
	if a.Path == "" || a.Extracting || a.Busy || a.Error != "" {
		return
	}
	p := a.Path
	parent := a.ExtractParent
	if parent == "" {
		return
	}
	var selected []string
	if a.ExtractSelectedOnly {
		selected = a.SelectedPaths()
		if len(selected) == 0 {
			return
		}
	}
	a.ExtractCount, _, _ = a.SelectionTotals()
	a.ExtractError = ""
	ctx, cancel := context.WithCancel(context.Background())
	h.archiveCancel = cancel
	a.Extracting = true
	a.CancelRequested = false
	a.Progress = model.ArchiveProgress{Stage: "Rechecking archive"}
	gen, ch, hwnd := h.archiveGeneration, h.archiveResults, h.hwnd
	go func() {
		dest, e := extractNativeArchive(ctx, p, parent, selected, func(p model.ArchiveProgress) {
			ch <- archiveLoad{generation: gen, progress: &p}
			pPostMessage.Call(hwnd, 0x8024, 0, 0)
		})
		ch <- archiveLoad{generation: gen, dest: dest, err: e, extracting: true}
		pPostMessage.Call(hwnd, 0x8024, 0, 0)
	}()
}
func (h *host) archiveAction(a string) bool {
	if a == "archive:open-selected" {
		p := h.state.Explorer.Tab().Current.Selected
		if model.IsBrowseArchive(p) {
			h.launchSurface("archive", p)
		}
		return true
	}
	if h.state.Window != "Archive" {
		return false
	}
	if h.archiveExport.running && strings.HasPrefix(a, "archive:") {
		if a == "archive:cancel" {
			h.cancelArchiveExport()
		}
		return true
	}
	switch {
	case a == "archive:open":
		if h.state.Archive.Extracting || h.state.Archive.Busy {
			return true
		}
		p, e := chooseFile(h.hwnd, "Archives\x00*.zip;*.tar;*.tar.gz;*.tgz;*.7z", "Open archive", "", "", false)
		if e != nil {
			h.state.Status = e.Error()
		} else if p != "" {
			h.archiveRequest(p)
		}
	case a == "archive:back":
		h.state.Archive.NavigateBack()
	case a == "archive:forward":
		h.state.Archive.NavigateForward()
	case a == "archive:up":
		h.state.Archive.Up()
	case a == "archive:extract" || a == "archive:extract-selected":
		v := &h.state.Archive
		if v.Extracting || v.Busy || v.Path == "" || v.Error != "" {
			return true
		}
		v.ExtractSelectedOnly = a == "archive:extract-selected"
		if v.ExtractSelectedOnly && len(v.SelectedPaths()) == 0 {
			return true
		}
		v.ExtractPanel = true
		v.Extracted = ""
		v.ExtractError = ""
		v.ExtractParent = filepath.Dir(v.Path)
		v.OpenAfter = true
	case a == "archive:pick-destination":
		v := &h.state.Archive
		if v.ExtractPanel && !v.Extracting {
			if p, e := chooseFolder(h.hwnd, v.ExtractParent, "Choose extraction parent folder"); e != nil {
				v.ExtractError = e.Error()
			} else if p != "" {
				v.ExtractParent = p
				v.ExtractError = ""
			}
		}
	case a == "archive:toggle-open":
		h.state.Archive.OpenAfter = !h.state.Archive.OpenAfter
	case a == "archive:start-extract":
		h.archiveExtract()
	case a == "archive:clear-selection":
		h.state.Archive.Selected = nil
	case a == "archive:select-all":
		h.state.Archive.SelectAll()
	case a == "archive:theme":
		h.state.Dark = !h.state.Dark
		h.savePreferences("theme")
	case strings.HasPrefix(a, "archive:copy-name:") || strings.HasPrefix(a, "archive:copy-path:"):
		prefix := "archive:copy-name:"
		full := strings.HasPrefix(a, "archive:copy-path:")
		if full {
			prefix = "archive:copy-path:"
		}
		name := strings.TrimPrefix(a, prefix)
		for _, v := range h.state.Archive.Visible() {
			if v.Name == name {
				text := name
				if full {
					text = path.Join(h.state.Archive.Folder, name)
				}
				if e := writeClipboard(h.hwnd, text); e != nil {
					h.state.Status = e.Error()
				} else {
					h.state.Status = "Copied"
				}
				break
			}
		}
	case strings.HasPrefix(a, "archive:go:"):
		h.state.Archive.Go(strings.TrimPrefix(a, "archive:go:"))
	case strings.HasPrefix(a, "archive:sort:"):
		h.state.Archive.SortBy(strings.TrimPrefix(a, "archive:sort:"))
	case strings.HasPrefix(a, "archive:select:"):
		ctrl, _, _ := pGetKey.Call(0x11)
		shift, _, _ := pGetKey.Call(0x10)
		if !h.state.Archive.Extracting {
			h.state.Archive.Select(strings.TrimPrefix(a, "archive:select:"), int16(ctrl) < 0, int16(shift) < 0)
			h.state.SetFocus("")
		}
	case a == "archive:cancel":
		if h.archiveCancel != nil {
			h.state.Archive.CancelRequested = true
			h.archiveCancel()
		} else {
			h.state.Archive.ExtractPanel = false
			h.state.Archive.ExtractError = ""
		}
	case a == "archive:destination":
		if p := h.state.Archive.Extracted; p != "" {
			h.launchSurface("files", p)
		}
	case strings.HasPrefix(a, "archive:folder:"):
		h.state.Archive.Enter(strings.TrimPrefix(a, "archive:folder:"))
	default:
		return false
	}
	return true
}
