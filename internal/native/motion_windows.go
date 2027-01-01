//go:build windows

package native

import (
	"github.com/ryandaaa/wingo/internal/model"
	"strings"
	"time"
	"unsafe"
)

var pTrackMouse = user32.NewProc("TrackMouseEvent")

type trackMouseEvent struct {
	Size, Flags uint32
	Window      uintptr
	Hover       uint32
}

func motionAction(a string) bool {
	// No transitional state for Finder-style columns, text input, native
	// sliders/drag handles or the image canvas: direct manipulation is 1:1.
	for _, prefix := range []string{"go:", "select:", "searchfile:", "indexedfile:", "search-result:", "folderfind:", "volume:", "brightness:", "mix:", "photo:canvas", "capture:canvas", "focus:", "tab:", "untab:", "sidebar:", "preview:move"} {
		if strings.HasPrefix(a, prefix) {
			return false
		}
	}
	return a != "" && a != "noop"
}

// Press is a discrete response, independent from hover interpolation. Keep
// direct manipulation 1:1; tabs and launcher rows are actual press targets.
func motionPressAction(a string) bool {
	for _, prefix := range []string{"panel-scroll:", "media:seek:", "capture:handle:", "capture:move"} {
		if strings.HasPrefix(a, prefix) {
			return false
		}
	}
	if a == "sidebar:toggle" {
		return true
	}
	for _, prefix := range []string{"tab:", "untab:", "search-result:", "searchfile:", "indexedfile:"} {
		if strings.HasPrefix(a, prefix) {
			return true
		}
	}
	return motionAction(a)
}
func (h *host) trackMouseLeave() {
	if h.mouseTracked {
		return
	}
	t := trackMouseEvent{Size: uint32(unsafe.Sizeof(trackMouseEvent{})), Flags: 2, Window: h.hwnd}
	if r, _, _ := pTrackMouse.Call(uintptr(unsafe.Pointer(&t))); r != 0 {
		h.mouseTracked = true
	}
}
func (h *host) syncMotion() {
	if h.hwnd == 0 {
		return
	}
	hover := h.state.Hover
	if !motionAction(hover) {
		hover = ""
	}
	press := h.pressed
	if !motionPressAction(press) && !(h.state.Window == "Files" && h.state.Explorer.Tab().View == model.Columns && (strings.HasPrefix(press, "go:") || strings.HasPrefix(press, "select:"))) {
		press = ""
	}
	v, active := h.motion.Sync(time.Now(), model.FlyoutPanel(h.state.Panel), hover, press, h.state.DockMotionTarget(), h.state.Dark, h.state.ReducedMotion)
	menuAlpha, menuMoving := h.motion.MenuEntrance(time.Now(), len(h.state.Menu.Items) > 0, h.state.ReducedMotion)
	v.MenuAlpha = menuAlpha
	detail, detailMoving := h.motion.SyncDetail(time.Now(), h.state.Window == "Files" && h.state.Explorer.DetailsVisible(), h.state.ReducedMotion)
	v.DetailReady = true
	v.DetailProgress = detail
	active = active || detailMoving
	if h.state.Window == "Files" {
		progress, moving := h.motion.SyncSidebar(time.Now(), !h.state.FilesSidebarHidden, h.state.ReducedMotion)
		v.SidebarReady = true
		v.SidebarProgress = progress
		active = active || moving
	} else {
		h.motion.ResetSidebar()
	}
	radios, radioMoving := h.motion.SyncDeviceSwitches(time.Now(), h.state.Devices, h.state.ReducedMotion)
	v.DeviceSwitches = radios
	active = active || radioMoving
	active = active || menuMoving
	h.state.Motion = v
	h.state.Animation = 1
	h.state.AnimAction = ""
	if active && !h.motionTimer {
		if n, _, _ := pSetTimer.Call(h.hwnd, 3, 16, 0); n != 0 {
			h.motionTimer = true
		}
	}
	if !active && h.motionTimer {
		pKillTimer.Call(h.hwnd, 3)
		h.motionTimer = false
	}
}
func (h *host) startAnimation(action string) { h.syncMotion() }
func (h *host) advanceAnimation()            { h.syncMotion() }
