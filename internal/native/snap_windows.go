//go:build windows

package native

import (
	"github.com/ryandaaa/wingo/internal/model"
	"strings"
	"unsafe"
)

var pGetPlacement = user32.NewProc("GetWindowPlacement")
var pSetPlacement = user32.NewProc("SetWindowPlacement")
var pShowAsync = user32.NewProc("ShowWindowAsync")

type windowPlacement struct {
	Length, Flags, Show uint32
	Min, Max            point
	Normal              rect
}
type snapWindow struct {
	Handle    uintptr
	Identity  model.WindowIdentity
	Action    string
	Placement windowPlacement
}

func (h *host) snapCandidate(target string) (snapWindow, string, bool) {
	w, ok := h.validatedWindow(target)
	if !ok {
		return snapWindow{}, "", false
	}
	style, _, _ := pGetWindowLong.Call(w.Handle, ^uintptr(15))
	if style&0x40000 == 0 || style&0xc00000 == 0 {
		return snapWindow{}, "", false
	}
	return snapWindow{Handle: w.Handle, Identity: w.Identity, Action: target}, w.Title, true
}
func (h *host) snapAction(a string) bool {
	if !h.state.IndependentDock() || !strings.HasPrefix(a, "snap:") {
		return false
	}
	if v, ok := strings.CutPrefix(a, "snap:choose:"); ok {
		win, title, ok := h.snapCandidate(v)
		if !ok {
			h.state.Status = "That window cannot be resized"
			return true
		}
		h.snapTarget = win
		h.state.SnapTitle = title
		h.state.Panel = "Snap"
		h.state.Focus = ""
		return true
	}
	if v, ok := strings.CutPrefix(a, "snap:apply:"); ok {
		target := h.snapTarget
		win, _, ok := h.snapCandidate(target.Action)
		if !ok || !win.Identity.Equal(target.Identity) {
			h.state.Status = "The selected window is no longer available"
			return true
		}
		area, e := workArea(win.Handle)
		if e != nil {
			h.state.Status = e.Error()
			return true
		}
		bounds := asBounds(area)
		if info, e := monitorArea(win.Handle); e == nil && h.state.UsesTopBar() && windowMonitorDevice(win.Handle) == h.dockMonitor.Device {
			bounds = h.topBarLayoutBounds(info)
		}
		b, ok := model.SnapBounds(bounds, v)
		if !ok {
			return true
		}
		place := windowPlacement{Length: uint32(unsafe.Sizeof(windowPlacement{}))}
		if ok, _, _ := pGetPlacement.Call(win.Handle, uintptr(unsafe.Pointer(&place))); ok == 0 {
			h.state.Status = "Could not read window placement"
			return true
		}
		win.Placement = place
		// For a minimized or maximized app restore it before requesting placement.
		// Asynchronous position flags avoid blocking the dock on another UI thread.
		if place.Show == 2 || place.Show == 3 || place.Show == 6 || place.Show == 7 {
			pShowAsync.Call(win.Handle, 9)
		}
		if raw, visible, ok := tileWindowBounds(win.Handle); ok {
			b = model.TileRawBounds(b, raw, visible)
		}
		result, _, _ := pSetWindowPos.Call(win.Handle, 0, uintptr(int64(b.Left)), uintptr(int64(b.Top)), uintptr(b.Right-b.Left), uintptr(b.Bottom-b.Top), 0x4014)
		if result == 0 {
			h.state.Status = "Windows refused the move"
			return true
		}
		h.snapUndo = win
		h.state.SnapUndo = true
		h.state.Panel = ""
		h.state.Status = "Window arrangement requested"
		return true
	}
	if a == "snap:undo" {
		v := h.snapUndo
		if v.Handle == 0 || !v.Identity.Equal(readWindowIdentity(v.Handle, nil)) {
			h.state.Status = "Original window is no longer available"
			h.state.SnapUndo = false
			return true
		}
		v.Placement.Flags |= 4 // WPF_ASYNCWINDOWPLACEMENT
		if ok, _, _ := pSetPlacement.Call(v.Handle, uintptr(unsafe.Pointer(&v.Placement))); ok == 0 {
			h.state.Status = "Windows refused to restore the layout"
		} else {
			h.state.SnapUndo = false
			h.snapUndo = snapWindow{}
			h.state.Panel = ""
			h.state.Status = "Original placement requested"
		}
		return true
	}
	return true
}
