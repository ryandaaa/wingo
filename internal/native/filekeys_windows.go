//go:build windows

package native

import (
	"github.com/ryandaaa/wingo/internal/model"
	"path/filepath"
	"strconv"
	"strings"
)

func (h *host) filesKeyScope() bool {
	return h.state.Window == "Files" && h.state.Panel == "" && len(h.state.Menu.Items) == 0 && !h.compactFilesDetail()
}
func (h *host) compactFilesDetail() bool {
	if h.state.Window != "Files" || !h.state.Explorer.DetailsVisible() {
		return false
	}
	close := false
	for _, hit := range h.frame.Hits {
		if hit.Action == "detail" {
			return false
		}
		if hit.Action == "detail:close" {
			close = true
		}
	}
	return close
}
func (h *host) fileNavigation(action string) bool {
	if h.state.Window != "Files" {
		return false
	}
	switch action {
	case "back", "forward", "up", "refresh":
		h.state.FilesDetailScroll = 0
		h.state.Panel = ""
		active := h.state.FolderFindActive()
		if active {
			h.stopFolderFind()
			if action == "back" {
				return true
			}
		}
		if action == "refresh" && h.namespaceAction(action) {
			return true
		}
		h.state.Act(action)
		if active && action == "refresh" && h.folderFindRun == nil {
			h.beginFolderFind()
		}
		return true
	}
	return false
}
func (h *host) fileTabAction(action string) bool {
	if h.state.Window != "Files" {
		return false
	}
	if arg, ok := strings.CutPrefix(action, "untab:"); ok {
		i, err := strconv.Atoi(arg)
		if err != nil || i < 0 || i >= len(h.state.Explorer.Tabs) {
			return true
		}
		if len(h.state.Explorer.Tabs) == 1 && h.state.IndependentWindow() {
			pPostMessage.Call(h.hwnd, 0x0010, 0, 0)
			return true
		}
	} else if action != "newtab" && action != "reopentab" {
		return false
	}
	h.state.FilesDetailScroll = 0
	h.state.Panel = ""
	h.state.Act(action)
	return true
}
func (h *host) fileGrid() bool {
	t := h.state.Explorer.Tab()
	return t.View == model.Grid || t.Special == "Gallery"
}

// Count hits actually drawn for this folder. The first row gives grid
// column count; list/columns use one item. Viewport sizing follows DPI.
func (h *host) fileKeyMetrics() (visible, columns int) {
	current := h.state.Explorer.Tab().Current.Path
	firstY := 0.
	for _, hit := range h.frame.Hits {
		kind, p, ok := strings.Cut(hit.Action, ":")
		if !ok || (kind != "select" && kind != "go") || !strings.EqualFold(filepath.Dir(p), current) {
			continue
		}
		if visible == 0 {
			firstY = hit.Rect.Y
		}
		visible++
		if hit.Rect.Y == firstY {
			columns++
		}
	}
	if visible < 1 {
		visible = 1
	}
	if columns < 1 {
		columns = 1
	}
	if !h.fileGrid() {
		columns = 1
	}
	return visible, columns
}
func (h *host) stepFileKeys(delta int, vertical bool) {
	if h.state.Explorer.StepNamespace(delta) {
		return
	}
	visible, cols := h.fileKeyMetrics()
	if vertical {
		delta *= cols
	}
	h.state.Explorer.StepSelectionVisible(delta, visible)
	if h.fileGrid() {
		h.state.Explorer.AlignSelectedGrid(visible, cols)
	}
}
func (h *host) newFolderShortcut() {
	if !h.state.Explorer.CanEdit() || h.state.Explorer.Tab().Current.Path == "" || h.state.FileJob.Active {
		return
	}
	if !h.liveFileAction("newfolder") {
		h.state.Act("newfolder")
	}
}

func (h *host) scrollFileGrid(path string, limit, wheel int) {
	_, cols := h.fileKeyMetrics()
	if path != h.gridWheelPath || cols != h.gridWheelColumns {
		h.gridWheelPath = path
		h.gridWheelColumns = cols
		h.gridWheelRemainder = 0
	}
	h.gridWheelRemainder += wheel
	rows := h.gridWheelRemainder / 120
	h.gridWheelRemainder %= 120
	if rows == 0 {
		return
	}
	t := h.state.Explorer.Tab()
	start := max(0, t.Current.Scroll) / cols * cols
	next := max(0, min(limit, start+rows*cols))
	h.state.Explorer.Scroll(path, next-t.Current.Scroll, limit)
}
func (h *host) copySelectedPath() bool {
	text, ok := h.state.SelectedCopyPathText()
	if !ok {
		h.state.Status = "Select local files first"
		return true
	}
	if err := writeClipboard(h.hwnd, text); err != nil {
		h.state.Status = err.Error()
	} else {
		h.state.Status = "Path copied"
	}
	return true
}
