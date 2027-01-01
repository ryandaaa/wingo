//go:build windows

package native

import (
	"github.com/ryandaaa/wingo/internal/model"
	"math"
	"strconv"
	"strings"
)

var pCapture = user32.NewProc("SetCapture")
var pReleaseCapture = user32.NewProc("ReleaseCapture")

type dragState struct {
	Action           string
	X, Y             float64
	OriginX, OriginY float64
	Window           string
	Active           bool
}

func (h *host) beginDrag(x, y float64) {
	if h.state.Panel != "" || len(h.state.Menu.Items) > 0 {
		return
	}
	a := h.frame.HitAt(x, y)
	if a == "" && h.state.DesktopLayer() && h.state.Window == "" && !h.state.DesktopIconsHidden && h.frame.Scale > 0 {
		h.drag = dragState{Action: "desktop:marquee", X: x, Y: y}
		pCapture.Call(h.hwnd)
		return
	}
	// Only start a dock drag while clicking the actual taskbar region.
	if strings.HasPrefix(a, "app:") && y/h.frame.Scale < float64(h.frame.Image.Bounds().Dy())/h.frame.Scale-70 {
		return
	}
	if h.state.IndependentWindow() && h.state.Window == "Files" && h.smoke == nil && h.state.NativeMode && !h.fileExportActive && !h.liveFileBusy && !h.importBusy && !h.recycleRestoreBusy && !h.state.FileJob.Active && (h.state.Explorer.ReadOnly || h.state.Explorer.LiveEdit) && !h.state.Explorer.FindLocked && h.state.Explorer.Tab().Special == "" && h.state.Explorer.Tab().Query == "" && h.state.Focus != "rename" {
		for _, prefix := range []string{"select:", "go:"} {
			if path, ok := strings.CutPrefix(a, prefix); ok && path != "" {
				h.drag = dragState{Action: "file-export:" + path, X: x, Y: y, Window: h.state.Explorer.Tab().Current.Path}
				pCapture.Call(h.hwnd)
				return
			}
		}
	}
	if h.state.IndependentWindow() && h.state.Window == "Archive" && h.smoke == nil && h.state.NativeMode && !h.archiveExport.running && !h.fileExportActive && !h.state.Archive.Busy && !h.state.Archive.Extracting && !h.state.Archive.ExtractPanel {
		if row, ok := strings.CutPrefix(a, "archive:select:"); ok && row != "" {
			h.drag = dragState{Action: "archive-export:" + row, X: x, Y: y, Window: h.state.Archive.Path + "\x00" + h.state.Archive.Folder}
			pCapture.Call(h.hwnd)
			return
		}
	}
	if h.state.CanDrag(a) {
		h.drag = dragState{Action: a, X: x, Y: y}
		if strings.HasPrefix(a, "desktop-icon:") {
			for _, hit := range h.frame.Hits {
				if hit.Action == a {
					h.drag.OriginX = hit.Rect.X
					h.drag.OriginY = hit.Rect.Y
					break
				}
			}
		} else if a == "preview:move" {
			r := h.state.PreviewWindowRect(float64(h.frame.Image.Bounds().Dx())/h.frame.Scale, float64(h.frame.Image.Bounds().Dy())/h.frame.Scale)
			h.drag.OriginX = r.X
			h.drag.OriginY = r.Y
			h.drag.Window = h.state.Window
		}
		pCapture.Call(h.hwnd)
	}
}
func (h *host) updateDrag(x, y float64) bool {
	if h.drag.Action == "" {
		return false
	}
	if !h.drag.Active && math.Hypot(x-h.drag.X, y-h.drag.Y) < 6*h.frame.Scale {
		return false
	}
	if row, ok := strings.CutPrefix(h.drag.Action, "archive-export:"); ok {
		if h.drag.Active {
			return true
		}
		if !h.leftButtonDown {
			h.drag.Active = true
			return true
		}
		h.beginArchiveExport(row)
		return true
	}
	if path, ok := strings.CutPrefix(h.drag.Action, "file-export:"); ok {
		// The final button-up can cross the threshold, but only a real held
		// primary button is allowed to begin the native modal drag operation.
		if !h.leftButtonDown {
			h.drag.Active = true
			return true
		}
		h.fileExportDrag(path)
		return true
	}
	if h.drag.Action == "desktop:marquee" {
		scale := h.frame.Scale
		if !h.drag.Active {
			ctrl, _, _ := pGetKey.Call(0x11)
			if !h.state.BeginDesktopMarquee(h.drag.X/scale, h.drag.Y/scale, int16(ctrl) < 0) {
				return false
			}
			h.drag.Active = true
		}
		h.state.UpdateDesktopMarquee(x/scale, y/scale, float64(h.frame.Image.Bounds().Dx())/scale, float64(h.frame.Image.Bounds().Dy())/scale)
		h.redraw(h.hwnd)
		return true
	}
	h.drag.Active = true
	if id, ok := strings.CutPrefix(h.drag.Action, "desktop-icon:"); ok {
		w, ht := float64(h.frame.Image.Bounds().Dx())/h.frame.Scale, float64(h.frame.Image.Bounds().Dy())/h.frame.Scale
		h.state.MoveDesktopIcon(id, h.drag.OriginX+(x-h.drag.X)/h.frame.Scale, h.drag.OriginY+(y-h.drag.Y)/h.frame.Scale, w, ht)
		h.state.DesktopRecycleHover = len(h.state.DesktopDragGroup) < 2 && h.state.DesktopShortcutOverBin(id, x/h.frame.Scale, y/h.frame.Scale, w, ht)
		h.redraw(h.hwnd)
		return true
	}
	if h.drag.Action == "preview:move" {
		w, ht := float64(h.frame.Image.Bounds().Dx())/h.frame.Scale, float64(h.frame.Image.Bounds().Dy())/h.frame.Scale
		h.state.MovePreviewWindow(h.drag.Window, h.drag.OriginX+(x-h.drag.X)/h.frame.Scale, h.drag.OriginY+(y-h.drag.Y)/h.frame.Scale, w, ht)
		h.redraw(h.hwnd)
		return true
	}
	old := h.state.Drag
	h.state.Drag = model.DragIndicator{Active: true}
	target := h.frame.HitAt(x, y)
	if h.state.CanDrag(target) && strings.SplitN(target, ":", 2)[0] == strings.SplitN(h.drag.Action, ":", 2)[0] {
		for _, hit := range h.frame.Hits {
			if hit.Action == target {
				h.state.Drag.Target = target
				h.state.Drag.After = x/h.frame.Scale > hit.Rect.X+hit.Rect.W/2
				if strings.HasPrefix(target, "tab:") {
					h.state.Drag.After = y/h.frame.Scale >= hit.Rect.Y+hit.Rect.H/2
				}
				break
			}
		}
	}
	if old != h.state.Drag {
		h.redraw(h.hwnd)
	}
	return true
}
func (h *host) endDrag() bool {
	d, mark := h.drag, h.state.Drag
	if d.Action == "" {
		return false
	}
	h.drag = dragState{}
	h.state.Drag = model.DragIndicator{}
	if d.Action == "desktop:marquee" {
		h.state.EndDesktopMarquee(false)
		pReleaseCapture.Call()
		h.redraw(h.hwnd)
		return d.Active
	}
	if strings.HasPrefix(d.Action, "archive-export:") && d.Active {
		h.cancelArchiveExport()
		pReleaseCapture.Call()
		h.redraw(h.hwnd)
		return true
	}
	if id, ok := strings.CutPrefix(d.Action, "desktop-icon:"); ok && d.Active {
		if h.state.DesktopRecycleHover {
			h.state.DesktopRecycleHover = false
			h.state.DesktopDrag = model.DesktopMove{}
			pReleaseCapture.Call()
			h.beginDesktopShortcutRecycle(id)
			h.redraw(h.hwnd)
			return true
		}
		group := h.state.DesktopDragIDs()
		if h.state.CommitDesktopIcon(float64(h.frame.Image.Bounds().Dx())/h.frame.Scale, float64(h.frame.Image.Bounds().Dy())/h.frame.Scale) {
			action := "desktop:move:" + id
			if len(group) > 1 {
				action = "desktop:move-group:" + strings.Join(group, ",")
			}
			h.savePreferences(action)
		}
		pReleaseCapture.Call()
		h.redraw(h.hwnd)
		return true
	}
	if d.Action == "preview:move" && d.Active {
		pReleaseCapture.Call()
		h.redraw(h.hwnd)
		return true
	}
	h.state.DesktopDrag = model.DesktopMove{}
	h.state.DesktopDragGroup = nil
	pReleaseCapture.Call()
	if !d.Active {
		return false
	}
	if mark.Target != "" {
		a, b := strings.TrimPrefix(d.Action, "tab:"), strings.TrimPrefix(mark.Target, "tab:")
		if strings.HasPrefix(d.Action, "tab:") {
			i, e := strconv.Atoi(a)
			j, f := strconv.Atoi(b)
			if e == nil && f == nil {
				h.state.Explorer.ReorderTab(i, j, mark.After)
			}
		}
		if strings.HasPrefix(d.Action, "app:") && h.state.ReorderDockPin(strings.TrimPrefix(d.Action, "app:"), strings.TrimPrefix(mark.Target, "app:"), mark.After) {
			h.savePreferences("dock:reorder")
		}
	}
	h.redraw(h.hwnd)
	return true
}
func (h *host) cancelDrag() {
	h.cancelArchiveExport()
	h.state.DesktopRecycleHover = false
	h.state.EndDesktopMarquee(true)
	h.state.DesktopDragGroup = nil
	if h.drag.Action != "" {
		if h.drag.Action == "preview:move" && h.drag.Active && h.frame.Image != nil {
			h.state.MovePreviewWindow(h.drag.Window, h.drag.OriginX, h.drag.OriginY, float64(h.frame.Image.Bounds().Dx())/h.frame.Scale, float64(h.frame.Image.Bounds().Dy())/h.frame.Scale)
		}
		h.state.DesktopDrag = model.DesktopMove{}
		h.drag = dragState{}
		h.state.Drag = model.DragIndicator{}
		h.redraw(h.hwnd)
	}
}

func (h *host) fileExportDrag(path string) {
	parent := h.drag.Window
	h.drag = dragState{}
	h.leftButtonDown = false
	h.pressed = ""
	h.state.Drag = model.DragIndicator{}
	pReleaseCapture.Call()
	e := &h.state.Explorer
	if e.Tab().Current.Path != parent || e.FindLocked || e.Tab().Special != "" || e.Tab().Query != "" {
		h.state.Status = "Folder changed; drag again"
		h.redraw(h.hwnd)
		return
	}
	rows, err := e.Read(parent, "")
	if err != nil {
		h.state.Status = err.Error()
		h.redraw(h.hwnd)
		return
	}
	items, err := model.FileDragEntries(parent, path, e.SelectedPaths(), rows)
	if err != nil {
		h.state.Status = err.Error()
		h.redraw(h.hwnd)
		return
	}
	selection := make([]string, 0, len(items))
	for _, v := range items {
		selection = append(selection, v.Path)
	}
	e.SelectPaths(selection)
	h.fileExportActive = true
	h.state.Status = ""
	h.redraw(h.hwnd)
	accepted, err := nativeFileDrag(h.hwnd, parent, items)
	h.fileExportActive = false
	if err != nil {
		h.state.Status = err.Error()
	} else if h.importBusy || h.liveFileBusy {
		// Receiving window owns progress; do not replace it with a completed claim.
	} else if accepted {
		h.state.Status = "Drop accepted (copy only)"
	} else {
		h.state.Status = "Drag canceled"
	}
	h.redraw(h.hwnd)
}
