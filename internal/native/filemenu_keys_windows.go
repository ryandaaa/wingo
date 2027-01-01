//go:build windows

package native

import (
	"strings"

	"github.com/ryandaaa/wingo/internal/model"
	"github.com/ryandaaa/wingo/internal/ui"
)

// The keyboard invocation targets only a currently visible selected Files
// row. It never guesses a hidden path, changes the selection to another file,
// or captures system/global keystrokes.
func filesContextAnchor(s *model.State, f ui.Frame) (ui.Hit, bool) {
	if s.Window != "Files" || s.Focus != "" || s.Panel != "" || s.Explorer.Tab().Current.Selected == "" && !s.FolderFindActive() {
		return ui.Hit{}, false
	}
	var selected string
	if s.FolderFindActive() {
		if p, ok := s.SelectedFolderFind(); ok {
			selected = "folderfind:select:" + p
		}
	} else if s.Explorer.NamespaceKey() != "" {
		p := s.Explorer.Tab().Current.Selected
		if _, ok := s.Explorer.NamespaceEntry(p); ok {
			selected = "namespace-select:" + p
		}
	} else {
		p := s.Explorer.Tab().Current.Selected
		for _, path := range s.Explorer.SelectedPaths() {
			if path == p {
				selected = "select:" + p
				break
			}
		}
	}
	if selected == "" {
		return ui.Hit{}, false
	}
	for i := len(f.Hits) - 1; i >= 0; i-- {
		hit := f.Hits[i]
		if hit.Action != selected && !(strings.HasPrefix(selected, "select:") && hit.Action == "go:"+strings.TrimPrefix(selected, "select:")) {
			continue
		}
		// Anchor at the actual visible row center, using the same logical
		// geometry as the renderer, and insist the row owns the hit.
		x, y := hit.Rect.X+hit.Rect.W/2, hit.Rect.Y+hit.Rect.H/2
		if f.Scale > 0 && f.HitAt(x*f.Scale, y*f.Scale) == hit.Action {
			return hit, true
		}
	}
	return ui.Hit{}, false
}

func (h *host) filesContextVisible() int {
	if h.frame.Image != nil && h.frame.Scale > 0 {
		return model.ContextMenuVisibleRows(len(h.state.Menu.Items), float64(h.frame.Image.Bounds().Dy())/h.frame.Scale)
	}
	for _, r := range h.frame.Scrolls {
		if r.Path == "@menu" {
			return max(1, len(h.state.Menu.Items)-r.Limit)
		}
	}
	return 0
}

// Called before TranslateMessage so that Enter, Escape, and other text
// keystrokes consumed by the open menu cannot leak into the underlying app.
func (h *host) filesContextKey(m msg) bool {
	if m.HWND != h.hwnd || h.state.Window != "Files" {
		return false
	}
	if m.Message == 0x0101 {
		if m.WParam == h.menuConsumedKey {
			h.menuConsumedKey = 0
			return true
		}
		return false
	}
	// F10 is a system-key message even without Alt; do not intercept
	// Alt shortcuts or any unrelated system key.
	if m.Message != 0x0100 && !(m.Message == 0x0104 && m.WParam == 0x79 && m.LParam&(1<<29) == 0) {
		return false
	}
	key := m.WParam
	repeat := m.LParam&(1<<30) != 0
	if key == h.menuConsumedKey {
		if repeat {
			return true
		}
		h.menuConsumedKey = 0
	}
	ctrl, _, _ := pGetKey.Call(0x11)
	shift, _, _ := pGetKey.Call(0x10)
	if len(h.state.Menu.Items) == 0 {
		if int16(ctrl) < 0 || !(key == 0x5d || key == 0x79 && int16(shift) < 0) || !h.filesKeyScope() {
			return false
		}
		if !repeat {
			if row, ok := filesContextAnchor(h.state, h.frame); ok {
				h.state.Context(row.Action, row.Rect.X+row.Rect.W/2, row.Rect.Y+row.Rect.H/2)
				h.redrawFilesContext()
			}
		}
		return true
	}
	if key == 0x1b {
		h.menuConsumedKey = key
		h.state.Menu = model.ContextMenu{}
		h.rightDropPlan = model.RightFileDrop{}
		h.redrawFilesContext()
		return true
	}
	if int16(ctrl) < 0 || int16(shift) < 0 {
		return true
	}
	visible := h.filesContextVisible()
	if visible < 1 {
		return true
	}
	switch key {
	case 0x26:
		h.state.Menu.MoveKey("up", visible)
	case 0x28:
		h.state.Menu.MoveKey("down", visible)
	case 0x24:
		h.state.Menu.MoveKey("home", visible)
	case 0x23:
		h.state.Menu.MoveKey("end", visible)
	case 0x0d:
		if repeat {
			return true
		}
		if !h.state.FilesMenuCurrent() {
			h.menuConsumedKey = key
			h.state.Menu = model.ContextMenu{}
			h.rightDropPlan = model.RightFileDrop{}
			h.state.Status = "File selection changed; reopen the menu"
			break
		}
		if a, ok := h.state.Menu.KeyAction(visible); ok {
			// Require the current render to expose the exact action.
			for _, hit := range h.frame.Hits {
				if hit.Action == "menu:"+a {
					h.menuConsumedKey = key
					h.state.Menu = model.ContextMenu{}
					h.dispatchSurfaceAction(h.hwnd, a)
					return true
				}
			}
		}
	}
	h.redrawFilesContext()
	return true
}

// Publish the highlight before the next keyboard action. WM_PAINT normally
// waits for the input queue to empty; fast Down/Enter must not target the old
// menu frame.
func (h *host) redrawFilesContext() {
	h.redraw(h.hwnd)
	pUpdate.Call(h.hwnd)
}
