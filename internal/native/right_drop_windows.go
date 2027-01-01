//go:build windows

package native

import (
	"math"
	"path/filepath"
	"strings"

	"github.com/ryandaaa/wingo/internal/model"
)

var pRightDragCapture = user32.NewProc("GetCapture")

func (h *host) releaseRightFileCapture() {
	if owner, _, _ := pRightDragCapture.Call(); owner == h.hwnd {
		pReleaseCapture.Call()
	}
}

type rightFileDrag struct {
	Pressed string
	X, Y    float64
	Active  bool
	Draft   model.RightFileDrop
}

func (h *host) canRightFileDrag() bool {
	s, e := h.state, &h.state.Explorer
	return s.NativeMode && s.IndependentWindow() && s.Window == "Files" && e.LiveEdit && e.CanEdit() && e.Tab().Special == "" && e.Tab().Query == "" &&
		!h.liveFileBusy && !h.recycleRestoreBusy && !h.importBusy && !h.fileExportActive && !s.FileJob.Active && s.Panel == "" && len(s.Menu.Items) == 0 && s.Focus != "rename" && s.Focus != "folder"
}

func (h *host) beginRightFileDrag(x, y float64) {
	h.rightDropPlan = model.RightFileDrop{}
	if !h.canRightFileDrag() || h.frame.Scale <= 0 || h.leftButtonDown || h.drag.Action != "" {
		return
	}
	a := h.frame.HitAt(x, y)
	_, path, ok := strings.Cut(a, ":")
	if !ok || (!strings.HasPrefix(a, "select:") && !strings.HasPrefix(a, "go:")) || path == "" {
		return
	}
	e := &h.state.Explorer
	if !strings.EqualFold(filepath.Dir(path), e.Tab().Current.Path) {
		return
	}
	h.rightFileDrag = rightFileDrag{Pressed: path, X: x, Y: y, Draft: model.RightFileDrop{Root: e.Root, Parent: e.Tab().Current.Path, Tab: e.Active}}
	pCapture.Call(h.hwnd)
}

func (h *host) updateRightFileDrag(x, y float64) bool {
	d := &h.rightFileDrag
	if d.Pressed == "" {
		return false
	}
	if !h.canRightFileDrag() {
		h.cancelRightFileDrag()
		return true
	}
	if !d.Active {
		if math.Hypot(x-d.X, y-d.Y) < max(6, 6*h.frame.Scale) {
			return true
		}
		e := &h.state.Explorer
		rows, err := e.Read(d.Draft.Parent, "")
		if err != nil {
			h.cancelRightFileDrag()
			return true
		}
		picked, err := model.FileDragEntries(d.Draft.Parent, d.Pressed, e.SelectedPaths(), rows)
		if err != nil {
			h.cancelRightFileDrag()
			return true
		}
		d.Draft.Entries = picked
		d.Active = true
		paths := make([]string, len(picked))
		for i, v := range picked {
			paths[i] = v.Path
		}
		e.SelectPaths(paths)
		h.state.FilesRightDrag = true
		h.state.SetFocus("")
		h.redraw(h.hwnd)
	}
	target := h.filesDropAt(x, y)
	if strings.EqualFold(target, d.Draft.Parent) {
		target = ""
	}
	for _, source := range d.Draft.Entries {
		if target != "" && model.Inside(source.Path, target) {
			target = ""
			break
		}
	}
	d.Draft.Destination = target
	h.filesDropHover(target)
	return true
}

func (h *host) cancelRightFileDrag() {
	if h.rightFileDrag.Pressed == "" {
		return
	}
	h.rightFileDrag = rightFileDrag{}
	h.state.FilesRightDrag = false
	h.state.FilesDropTarget = ""
	h.releaseRightFileCapture()
	h.redraw(h.hwnd)
}

func (h *host) finishRightFileDrag(x, y float64) bool {
	if h.rightFileDrag.Pressed == "" {
		return false
	}
	h.updateRightFileDrag(x, y)
	d := h.rightFileDrag
	if d.Pressed == "" {
		h.releaseRightFileCapture()
		return true
	}
	h.rightFileDrag = rightFileDrag{}
	h.state.FilesRightDrag = false
	h.state.FilesDropTarget = ""
	h.releaseRightFileCapture()
	if !d.Active {
		return false
	}
	if d.Draft.Destination == "" {
		h.redraw(h.hwnd)
		return true
	}
	h.rightDropPlan = d.Draft
	h.state.Menu = model.ContextMenu{X: x / h.frame.Scale, Y: y / h.frame.Scale, Items: []model.MenuItem{
		{Label: "Copy into " + filepath.Base(d.Draft.Destination), Icon: "copy", Action: "right-drop:copy"},
		{Label: "Move into " + filepath.Base(d.Draft.Destination), Icon: "arrow-right", Action: "right-drop:move"},
		{Label: "Cancel", Icon: "x", Action: "right-drop:cancel"},
	}}
	h.state.BindFilesMenu()
	h.state.Focus = ""
	h.redraw(h.hwnd)
	return true
}

func (h *host) rightFileDropAction(a string) bool {
	op, ok := strings.CutPrefix(a, "right-drop:")
	if !ok {
		return false
	}
	d := h.rightDropPlan
	h.rightDropPlan = model.RightFileDrop{}
	if op == "cancel" {
		return true
	}
	e := &h.state.Explorer
	if !h.canRightFileDrag() || d.Root != e.Root || d.Parent != e.Tab().Current.Path || d.Tab != e.Active {
		h.state.Status = "Drop selection changed"
		return true
	}
	rows, err := e.Read(d.Parent, "")
	if err != nil {
		h.state.Status = "Drop destination unavailable"
		return true
	}
	p, err := d.Plan(op, rows)
	if err != nil {
		h.state.Status = err.Error()
		return true
	}
	h.beginLiveFile(p)
	return true
}
