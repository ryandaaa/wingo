//go:build windows

package native

import (
	"context"
	"github.com/ryandaaa/wingo/internal/model"
	"path/filepath"
	"strings"
)

type packResult struct {
	Path string
	Err  error
}

func (h *host) packAction(a string) bool {
	if a == "pack:cancel" {
		if h.packCancel != nil {
			h.packCancel()
			h.state.Status = "Cancelling archive…"
		}
		return true
	}
	if a != "pack:selected" {
		return false
	}
	if h.state.Window != "Files" || h.state.Packing {
		return true
	}
	paths := h.state.Explorer.SelectedPaths()
	if len(paths) == 0 {
		return true
	}
	for _, p := range paths {
		if !model.Inside(h.state.Explorer.Root, p) {
			h.state.Status = "Selection is outside this Files window"
			return true
		}
	}
	name := filepath.Base(paths[0])
	if len(paths) > 1 {
		name = "Selected files"
	} else if ext := filepath.Ext(name); ext != "" {
		name = strings.TrimSuffix(name, ext)
	}
	dst, e := chooseFile(h.hwnd, "ZIP archives\x00*.zip", "Create new ZIP archive (existing files are never replaced)", "zip", name+".zip", true)
	if e != nil {
		h.state.Status = e.Error()
		return true
	}
	if dst == "" {
		return true
	}
	ctx, cancel := context.WithCancel(context.Background())
	h.packCancel = cancel
	h.state.Packing = true
	h.state.Status = "Creating ZIP archive…"
	if h.packResults == nil {
		h.packResults = make(chan packResult, 1)
	}
	ch, hwnd := h.packResults, h.hwnd
	go func() {
		ch <- packResult{dst, model.PackArchive(ctx, paths, dst)}
		pPostMessage.Call(hwnd, 0x8025, 0, 0)
	}()
	return true
}
func (h *host) finishPack() {
	select {
	case r := <-h.packResults:
		h.state.Packing = false
		if h.packCancel != nil {
			h.packCancel()
			h.packCancel = nil
		}
		if r.Err != nil {
			h.state.Status = r.Err.Error()
		} else {
			h.state.Status = "Created " + filepath.Base(r.Path)
			h.state.Notify("Files", "Archive created", "ZIP export completed.", "file-archive")
			h.state.Explorer.InvalidateListings()
		}
	default:
	}
}
