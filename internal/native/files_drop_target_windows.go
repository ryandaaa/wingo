//go:build windows

package native

import (
	"github.com/ryandaaa/wingo/internal/model"
	"path/filepath"
	"strings"
	"unsafe"
)

func (h *host) filesDropAt(px, py float64) string {
	s := h.state
	e := &s.Explorer
	if s.Window != "Files" || !s.IndependentWindow() || h.frame.Scale <= 0 || h.frame.Image == nil || s.Panel != "" || len(s.Menu.Items) > 0 || (s.Focus == "rename" || s.Focus == "folder") || !e.CanEdit() || e.Tab().Special != "" || e.Tab().Query != "" || h.importBusy || h.liveFileBusy || h.recycleRestoreBusy || s.FileJob.Active {
		return ""
	}
	scale := h.frame.Scale
	x, y := px/scale, py/scale
	// Exclude toolbar, tabs, navigation, inspector, and other overlays.
	blank := false
	for _, hit := range h.frame.Hits {
		if hit.Label == "Files content" && hit.Rect.Contains(x, y) && y >= hit.Rect.Y+65 {
			blank = true
			break
		}
	}
	if !blank {
		return ""
	}
	action := h.frame.HitAt(px, py)
	// A blank in an ancestor Miller column is not the active folder.
	if action == "noop" || action == "" {
		for _, region := range h.frame.Scrolls {
			if region.Rect.Contains(x, y) && region.Path != "" && !strings.HasPrefix(region.Path, "@") && !strings.EqualFold(region.Path, e.Tab().Current.Path) {
				return ""
			}
		}
	}
	if action != "noop" && len(action) > 0 {
		if old := s.FilesDropTarget; old != "" && old != e.Tab().Current.Path && strings.EqualFold(filepath.Dir(old), e.Tab().Current.Path) && (action == "go:"+old || action == "select:"+old) {
			return old
		}
		rows, err := e.Read(e.Tab().Current.Path, "")
		if err != nil {
			return ""
		}
		target, ok := model.FileDropFolder(e.Tab().Current.Path, action, false, rows)
		if ok {
			return target
		}
		return ""
	}
	target, ok := model.FileDropFolder(e.Tab().Current.Path, "noop", true, nil)
	if ok {
		if h.fileExportActive && target == e.Tab().Current.Path {
			return ""
		}
		return target
	}
	return ""
}
func (h *host) filesDropScreenTarget(packed uintptr) string {
	p := point{X: int32(uint32(packed)), Y: int32(uint32(packed >> 32))}
	pScreenToClient.Call(h.hwnd, uintptr(unsafe.Pointer(&p)))
	return h.filesDropAt(float64(p.X), float64(p.Y))
}
func (h *host) filesDropHover(path string) {
	if h.state.FilesDropTarget == path {
		return
	}
	h.state.FilesDropTarget = path
	h.redraw(h.hwnd)
}
