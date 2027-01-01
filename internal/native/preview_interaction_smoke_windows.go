//go:build windows

package native

import (
	"path/filepath"
	"time"
)

// This test sends local client messages exclusively to the preview HWND.
// It never opens a real file, writes settings or changes a hardware control.
func (h *host) previewInteractionTick() {
	s := h.smoke.interaction
	if h.state.Explorer.ReadOnly || h.configPath != "" {
		h.interactionFail("Preview smoke must use disposable sample root, no config file")
		return
	}
	if h.frame.Image == nil || h.frame.Scale <= 0 {
		return
	}
	scale := h.frame.Scale
	w, ht := float64(h.frame.Image.Bounds().Dx())/scale, float64(h.frame.Image.Bounds().Dy())/scale
	switch s.stage {
	case 0:
		s.shellBefore, s.shellPID = stockShellSnapshot()
		h.state.Window, h.state.Panel = "", ""
		h.state.ReducedMotion = false
		h.state.DesktopIconsHidden = false
		h.redraw(h.hwnd)
		// Find known empty desktop space well away from icons/taskbar.
		x, y := int(w*.67*scale), int(ht*.32*scale)
		if h.frame.HitAt(float64(x), float64(y)) != "" {
			h.interactionFail("Empty preview desktop point missing")
			return
		}
		h.mouseMessage(0x0205, x, y, 0)
		if len(h.state.Menu.Items) < 4 {
			h.interactionFail("Preview desktop right-click menu")
			return
		}
		h.interactionPass("Preview desktop right-click menu")
		// Dismiss from blank space, never invoke a system setting.
		h.mouseMessage(0x0201, int(w*.45*scale), int(ht*.15*scale), 1)
		h.mouseMessage(0x0202, int(w*.45*scale), int(ht*.15*scale), 0)
		if len(h.state.Menu.Items) != 0 {
			h.interactionFail("Click outside desktop menu dismisses it")
			return
		}
		x, y, ok := h.interactionHit("desktop-icon:pc", .5)
		if !ok {
			h.interactionFail("This PC desktop target")
			return
		}
		h.mouseMessage(0x0200, x, y, 0)
		if h.state.Hover != "desktop-icon:pc" {
			h.interactionFail("Desktop icon hover")
			return
		}
		h.mouseMessage(0x0201, x, y, 1)
		if h.drag.Action != "desktop-icon:pc" || h.pressed != "desktop-icon:pc" {
			h.interactionFail("Desktop icon press and capture")
			return
		}
		dx, dy := int(135*scale), int(24*scale)
		h.mouseMessage(0x0200, x+dx, y+dy, 1)
		if !h.drag.Active || h.state.DesktopDrag.ID != "pc" {
			h.interactionFail("Desktop icon tracks pointer")
			return
		}
		h.mouseMessage(0x0202, x+dx, y+dy, 0)
		cell, ok := h.state.DesktopPositions["pc"]
		if !ok || cell.Col == 0 || h.state.Window != "" || h.drag.Action != "" {
			h.interactionFail("Drop snaps icon without launching it")
			return
		}
		h.interactionPass("Desktop hover, pointer capture, drag and snap without launch")
		// Reverse-direction marquee from verified blank space captures all
		// three sample icons and must never launch an app or write settings.
		mx, my := int(w*.38*scale), int(ht*.50*scale)
		if h.frame.HitAt(float64(mx), float64(my)) != "" {
			h.interactionFail("Marquee start not blank")
			return
		}
		h.mouseMessage(0x0201, mx, my, 1)
		h.mouseMessage(0x0200, int(2*scale), int(4*scale), 1)
		if !h.state.DesktopMarquee.Active || len(h.state.DesktopSelectedIDs()) != 3 {
			h.interactionFail("Marquee did not select all sample icons")
			return
		}
		h.mouseMessage(0x0202, int(2*scale), int(4*scale), 0)
		if h.state.DesktopMarquee.Active || h.drag.Action != "" || len(h.state.DesktopSelectedIDs()) != 3 || h.state.Window != "" {
			h.interactionFail("Marquee release lost selection or launched application")
			return
		}
		h.interactionPass("Captured desktop marquee selects multiple icons")
		// A press outside followed by release over Studio may not launch.
		sx, sy, found := h.interactionHit("desktop-icon:studio", .5)
		if !found {
			h.interactionFail("Studio target")
			return
		}
		h.mouseMessage(0x0201, int(w*.6*scale), int(ht*.2*scale), 1)
		h.mouseMessage(0x0202, sx, sy, 0)
		if h.state.Window != "" {
			h.interactionFail("Released over unrelated icon")
			return
		}
		h.interactionPass("Unrelated release cannot launch an application")
		if !h.clickSmoke("desktop-icon:studio") || h.state.Window != "Studio" {
			h.interactionFail("Actual desktop Studio click opens embedded window")
			return
		}
		s.stage = 1
	case 1:
		x, y, ok := h.interactionHit("preview:move", .47)
		if !ok {
			h.interactionFail("Studio draggable title target")
			return
		}
		before := h.state.PreviewWindowRect(w, ht)
		h.mouseMessage(0x0201, x, y, 1)
		h.mouseMessage(0x0200, x+int(54*scale), y+int(35*scale), 1)
		h.mouseMessage(0x0202, x+int(54*scale), y+int(35*scale), 0)
		after := h.state.PreviewWindowRect(w, ht)
		if after.X == before.X || after.Y == before.Y || h.state.Window != "Studio" || h.drag.Action != "" {
			h.interactionFail("Studio title drag follows pointer and releases")
			return
		}
		h.interactionPass("Studio title bar drags embedded window")
		tx, ty, ok := h.interactionHit("preview:move", .47)
		if !ok {
			h.interactionFail("Title after drag")
			return
		}
		h.mouseMessage(0x0203, tx, ty, 1)
		if !h.state.PreviewMax {
			h.interactionFail("Title double click maximizes")
			return
		}
		tx, ty, ok = h.interactionHit("preview:move", .47)
		if !ok {
			h.interactionFail("Maximized title remains actionable")
			return
		}
		h.mouseMessage(0x0203, tx, ty, 1)
		if h.state.PreviewMax || h.state.PreviewWindowRect(w, ht) != after {
			h.interactionFail("Title restores the previous position")
			return
		}
		h.interactionPass("Title double click maximizes and restores saved position")
		if !h.clickSmoke("close") || h.state.Window != "" {
			h.interactionFail("Close embedded Studio")
			return
		}
		h.state.Act("app:Files")
		h.state.Explorer.Jump(filepath.Join(h.state.Explorer.Root, "Documents"))
		h.state.Explorer.Detail = false
		h.redraw(h.hwnd)
		if !h.clickSmoke("detail") || !h.state.Explorer.Detail {
			h.interactionFail("Files Details opens with toolbar")
			return
		}
		s.since = time.Now()
		s.stage = 2
	case 2:
		if time.Since(s.since) < 250*time.Millisecond {
			return
		}
		if h.state.Motion.DetailProgress < .98 {
			h.interactionFail("Details reaches opened animation endpoint")
			return
		}
		x, y, ok := h.interactionHit("detail:close", .5)
		if !ok {
			h.interactionFail("Details has independent close hit")
			return
		}
		// A native hover over the separate close action must not report toolbar.
		h.mouseMessage(0x0200, x, y, 0)
		if h.state.Hover != "detail:close" {
			h.interactionFail("Details close receives distinct hover")
			return
		}
		if !h.clickSmoke("detail:close") || h.state.Explorer.Detail {
			h.interactionFail("Details close action closes only inspector")
			return
		}
		h.interactionPass("Details open endpoint and independent hover/close")
		s.since = time.Now()
		s.stage = 3
	case 3:
		if time.Since(s.since) < 220*time.Millisecond {
			return
		}
		if h.state.Motion.DetailProgress > .01 {
			h.interactionFail("Details reaches closed animation endpoint")
			return
		}
		h.state.ReducedMotion = true
		h.redraw(h.hwnd)
		if !h.clickSmoke("detail") || h.state.Motion.DetailProgress < .99 ||
			!h.clickSmoke("detail:close") || h.state.Motion.DetailProgress > .01 {
			h.interactionFail("Details reduced motion endpoints")
			return
		}
		h.interactionPass("Details closes smoothly and reduced motion is immediate")
		current, pid := stockShellSnapshot()
		if s.shellBefore != current || s.shellPID != pid {
			h.interactionFail("Stock Windows shell changed during preview smoke")
			return
		}
		h.interactionPass("Stock Windows shell unchanged")
		h.finishInteraction()
	}
}
