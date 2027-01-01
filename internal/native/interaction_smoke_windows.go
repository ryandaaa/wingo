//go:build windows

package native

import (
	"encoding/json"
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
	"os"
	"path/filepath"
	"strconv"
	"time"
	"unsafe"
)

// Optional Windows-only interaction smoke. All injected messages target WinGo's
// own HWND, never move the system cursor or issue global keyboard commands.
// Test paths are synthetic -sandbox paths. No device/settings/clipboard writes.
type interactionStep struct {
	Check  string
	Passed bool
}
type interactionSmoke struct {
	stage         int
	since         time.Time
	steps         []interactionStep
	px, py        int
	shellBefore   uintptr
	shellPID      uint32
	returnPending bool
	findCache     *folderFindCache
	filesPath     string
	findResult    string
}

func (h *host) interactionFail(check string) {
	h.smoke.interaction.steps = append(h.smoke.interaction.steps, interactionStep{check, false})
	h.smoke.err = fmt.Errorf("interaction smoke: %s", check)
	h.finishInteraction()
}
func (h *host) interactionPass(check string) {
	h.smoke.interaction.steps = append(h.smoke.interaction.steps, interactionStep{check, true})
}
func (h *host) saveInteractionResult() {
	b, e := json.MarshalIndent(h.smoke.interaction.steps, "", "  ")
	if e == nil {
		e = os.WriteFile(filepath.Join(h.smoke.dir, "interaction.json"), b, 0600)
	}
	if h.smoke.err == nil {
		h.smoke.err = e
	}
}
func (h *host) finishInteraction() { h.saveInteractionResult(); pDestroyWindow.Call(h.hwnd) }
func (h *host) interactionHit(action string, fraction float64) (int, int, bool) {
	// A synthetic SendMessage action can invalidate a normal HWND without
	// immediately delivering WM_PAINT. Look up the current frame, not the
	// hit map from the location that was visible before the action.
	if h.dirty && !h.state.IndependentDock() {
		pUpdate.Call(h.hwnd)
	}
	for _, v := range h.frame.Hits {
		if v.Action == action {
			return int((v.Rect.X + v.Rect.W*fraction) * h.frame.Scale), int((v.Rect.Y + v.Rect.H/2) * h.frame.Scale), true
		}
	}
	return 0, 0, false
}
func (h *host) mouseMessage(msg uint32, x, y int, button uintptr) {
	// LPARAM packs signed client coordinates; the smoke only uses visible targets.
	l := uintptr(uint16(x)) | uintptr(uint16(y))<<16
	pSendMessage.Call(h.hwnd, uintptr(msg), button, l)
}
func (h *host) clickSmoke(action string) bool {
	x, y, ok := h.interactionHit(action, .5)
	if !ok {
		return false
	}
	h.mouseMessage(0x0201, x, y, 1)
	h.mouseMessage(0x0202, x, y, 0)
	pUpdate.Call(h.hwnd)
	return true
}
func (h *host) interactionTick() {
	s := h.smoke.interaction
	if h.state.Surface == model.SurfacePreview {
		h.previewInteractionTick()
		return
	}
	if h.state.IndependentDock() {
		switch s.stage {
		case 0:
			s.shellBefore, s.shellPID = stockShellSnapshot()
			h.state.Panel = ""
			h.state.ReducedMotion = false
			h.redraw(h.hwnd)
			pSendMessage.Call(h.hwnd, trayCallback, 1, 0x0202) // local tray callback, no global input
			if h.state.Panel != "Start" {
				h.interactionFail("Tray Start opens panel")
				return
			}
			for _, v := range h.frame.Hits {
				if v.Label == "Panel" {
					s.px = int((v.Rect.X + v.Rect.W/2) * h.frame.Scale)
					s.py = int((v.Rect.Y + 8) * h.frame.Scale)
					break
				}
			}
			if s.px == 0 || s.py == 0 {
				h.interactionFail("Start panel target exists")
				return
			}
			h.interactionPass("Tray Start opens panel")
			s.since = time.Now()
			s.stage = 1
		case 1:
			if time.Since(s.since) < 220*time.Millisecond {
				return
			}
			if h.state.Motion.Panel.CurrentValue < .99 || h.frame.Image.RGBAAt(s.px, s.py).A != 255 {
				h.interactionFail("Start opacity settles")
				return
			}
			if !h.testLayerHits() {
				h.interactionFail("Dock alpha hit test")
				return
			}
			h.interactionPass("Start opacity settles and dock hit test")
			pSendMessage.Call(h.hwnd, trayCallback, 1, 0x0202)
			if h.state.Panel != "" || h.frame.HitAt(float64(s.px), float64(s.py)) != "" {
				h.interactionFail("Close removes old hit targets")
				return
			}
			h.interactionPass("Close removes old hit targets")
			s.since = time.Now()
			s.stage = 2
		case 2:
			if time.Since(s.since) < 200*time.Millisecond {
				return
			}
			if h.frame.Image.RGBAAt(s.px, s.py).A != 0 {
				h.interactionFail("Closing fade leaves no pixels")
				return
			}
			h.interactionPass("Closing fade leaves no pixels")
			h.state.ReducedMotion = true
			h.redraw(h.hwnd)
			pSendMessage.Call(h.hwnd, trayCallback, 1, 0x0202)
			if h.frame.Image.RGBAAt(s.px, s.py).A != 255 {
				h.interactionFail("Reduced motion opens immediately")
				return
			}
			// Type into Start without first clicking the field; selection
			// follows real WM_CHAR / WM_KEYDOWN and stays visible. Never
			// press Enter in smoke mode (would launch a real application).
			for _, r := range "cal" {
				pSendMessage.Call(h.hwnd, 0x0102, uintptr(r), 0)
			}
			rows := h.state.SearchRows()
			if h.state.Focus != "search" || h.state.Query != "cal" || len(rows) < 2 {
				h.interactionFail("Start type-to-search")
				return
			}
			first := h.state.SearchSelection(rows, false)
			pSendMessage.Call(h.hwnd, 0x0100, 0x28, 0)
			second := h.state.SearchSelection(h.state.SearchRows(), false)
			visible := false
			for _, hit := range h.frame.Hits {
				if hit.Action == second {
					visible = true
				}
			}
			if second == "" || second == first || !visible {
				h.interactionFail("Search arrow selection follows visible result")
				return
			}
			pSendMessage.Call(h.hwnd, 0x0100, 0x26, 0)
			if h.state.SearchSelection(h.state.SearchRows(), false) != first {
				h.interactionFail("Search up restores previous selection")
				return
			}
			h.interactionPass("Start typing and arrow keyboard selection")
			pSendMessage.Call(h.hwnd, trayCallback, 1, 0x0202)
			if h.frame.Image.RGBAAt(s.px, s.py).A != 0 {
				h.interactionFail("Reduced motion closes immediately")
				return
			}
			h.interactionPass("Reduced motion opens and closes immediately")
			// Read-only shell check and explicit own-window Return action.
			h.state.NativeMode = true
			h.redraw(h.hwnd)
			h.openTrayPanel("panel:Tray") // same panel path without showing a stock menu
			if h.state.Panel != "Tray" {
				h.interactionFail("Tray opens for safe return")
				return
			}
			s.returnPending = true
			s.stage = 3
			s.since = time.Now()
			if !h.clickSmoke("shell:return") {
				s.returnPending = false
				h.interactionFail("Return to Windows hit target")
				return
			}
		case 3:
			if time.Since(s.since) > 2*time.Second {
				h.interactionFail("Return to Windows did not close the own HWND")
			}

		}
		return
	}
	if h.state.Window != "Files" {
		h.interactionFail("Interaction requires Files or dock")
		return
	}
	switch s.stage {
	case 0:
		root := h.state.Explorer.Root
		h.state.ReducedMotion = false
		h.state.Explorer.Jump(filepath.Join(root, "Documents"))
		h.state.Explorer.NewTab()
		h.state.Explorer.Jump(filepath.Join(root, "Downloads"))
		h.state.Explorer.NewTab()
		h.state.Explorer.Jump(filepath.Join(root, "Pictures"))
		h.state.Explorer.SelectTab(0)
		h.redraw(h.hwnd)
		pUpdate.Call(h.hwnd)
		ax, ay, ok := h.interactionHit("tab:0", .5)
		bx, by, ok2 := h.interactionHit("tab:2", .5)
		by += int(6 * h.frame.Scale)
		if !ok || !ok2 {
			h.interactionFail("Three visible tab hit targets")
			return
		}
		h.mouseMessage(0x0201, ax, ay, 1)
		h.mouseMessage(0x0200, bx, by, 1)
		pUpdate.Call(h.hwnd)
		if !h.state.Drag.Active || h.state.Drag.Target != "tab:2" || !h.state.Drag.After {
			h.interactionFail("Tab drag insertion indicator")
			return
		}
		h.interactionPass("Tab insertion indicator follows drag")
		h.mouseMessage(0x0202, bx, by, 0)
		pUpdate.Call(h.hwnd)
		ex := &h.state.Explorer
		if len(ex.Tabs) != 3 || ex.Active != 2 || filepath.Base(ex.Tabs[2].Current.Path) != "Documents" || h.state.Drag.Active {
			h.interactionFail("Tab drop preserves active document")
			return
		}
		h.interactionPass("Tab drop preserves active document")
		s.stage = 1
	case 1:
		// Column selection must change synchronously, with no animation lane.
		for _, v := range h.frame.Hits {
			if len(v.Action) > 3 && v.Action[:3] == "go:" {
				if !h.clickSmoke(v.Action) || h.state.Panel != "" || h.state.Explorer.Tab().Current.Path != v.Action[3:] {
					h.interactionFail("Column navigation immediate")
					return
				}
				h.interactionPass("Column navigation immediate")
				s.stage = 2
				return
			}
		}
		h.interactionFail("Sandbox folder target available")
	case 2:
		s.filesPath = h.state.Explorer.Tab().Current.Path
		if !h.clickSmoke("sidebar:toggle") || !h.state.FilesSidebarHidden || h.state.Explorer.Tab().Current.Path != s.filesPath {
			h.interactionFail("Sidebar collapse preserves location")
			return
		}
		if _, _, ok := h.interactionHit("sidebar:resize", .5); ok {
			h.interactionFail("Collapsed sidebar retains no grip")
			return
		}
		// The renderer intentionally removes resize hit targets during
		// animation. Exercise both completed transitions, not two clicks
		// on the same timer tick while the sidebar is still moving.
		s.stage, s.since = 20, time.Now()
	case 20:
		if !h.state.Motion.SidebarReady || h.state.Motion.SidebarProgress > .02 {
			if time.Since(s.since) > 2*time.Second {
				h.interactionFail("Sidebar collapse animation did not settle")
			}
			return
		}
		if !h.state.FilesSidebarHidden || h.state.Explorer.Tab().Current.Path != s.filesPath {
			h.interactionFail("Sidebar collapse changes location after animation")
			return
		}
		if _, _, ok := h.interactionHit("sidebar:resize", .5); ok {
			h.interactionFail("Collapsed sidebar retains resize grip after animation")
			return
		}
		if !h.clickSmoke("sidebar:toggle") || h.state.FilesSidebarHidden {
			h.interactionFail("Sidebar expands")
			return
		}
		s.stage, s.since = 21, time.Now()
	case 21:
		if !h.state.Motion.SidebarReady || h.state.Motion.SidebarProgress < .98 {
			if time.Since(s.since) > 2*time.Second {
				h.interactionFail("Sidebar expand animation did not settle")
			}
			return
		}
		path := s.filesPath
		if h.state.FilesSidebarHidden || h.state.Explorer.Tab().Current.Path != path {
			h.interactionFail("Sidebar expand changes location after animation")
			return
		}
		h.interactionPass("Sidebar collapse and expand settle and preserve location")
		x, y, ok := h.interactionHit("sidebar:resize", .5)
		if !ok {
			h.interactionFail("Resize grip present after expansion")
			return
		}
		h.mouseMessage(0x0201, x, y, 1)
		h.mouseMessage(0x0200, x+int(36*h.frame.Scale), y, 1)
		pUpdate.Call(h.hwnd)
		if !h.sidebarDrag.Active || h.state.FilesSidebarWidth <= h.sidebarDrag.Start || h.state.Explorer.Tab().Current.Path != path {
			h.interactionFail("Sidebar grip follows pointer")
			return
		}
		h.mouseMessage(0x0202, x+int(36*h.frame.Scale), y, 0)
		pUpdate.Call(h.hwnd)
		if h.sidebarDrag.Active || h.state.Explorer.Tab().Current.Path != path {
			h.interactionFail("Sidebar resize finishes cleanly")
			return
		}
		h.interactionPass("Sidebar grip follows pointer without changing location")
		// Disposable sample directory only. Native asynchronous search can
		// be tested without launching files, writing clipboard or setting OS.
		h.state.NativeMode = true
		h.state.Explorer.Async = true
		h.state.Explorer.Jump(filepath.Join(h.state.Explorer.Root, "Documents"))
		h.state.Explorer.Tab().Query = "readme"
		h.redraw(h.hwnd)
		pUpdate.Call(h.hwnd)
		if !h.clickSmoke("folderfind:begin") || !h.state.FolderFindActive() {
			h.interactionFail("Start recursive sandbox search")
			return
		}
		s.stage = 3
		s.since = time.Now()
	case 3:
		if h.state.FolderFind.Loading {
			if time.Since(s.since) > 7*time.Second {
				h.interactionFail("Sandbox search timed out")
			}
			return
		}
		if len(h.state.FolderFind.Rows) != 2 || h.folderFindCache == nil || h.state.FolderFind.Error != "" {
			h.interactionFail("Recursive sandbox README results")
			return
		}
		pSendMessage.Call(h.hwnd, 0x0100, 0x28, 0)
		if _, ok := h.state.SelectedFolderFind(); !ok || len(h.state.Explorer.SelectedPaths()) != 0 {
			h.interactionFail("Recursive keyboard selection isolated from file operations")
			return
		}
		h.interactionPass("Recursive sandbox results and isolated keyboard selection")
		s.findCache = h.folderFindCache
		h.state.SetFocus("file")
		h.state.SelectAll()
		for _, r := range "palette" {
			pSendMessage.Call(h.hwnd, 0x0102, uintptr(r), 0)
		}
		s.stage = 4
		s.since = time.Now()
	case 4:
		if h.state.FolderFind.Loading {
			if time.Since(s.since) > 7*time.Second {
				h.interactionFail("Sandbox requery timed out")
			}
			return
		}
		if h.folderFindCache != s.findCache || len(h.state.FolderFind.Rows) != 1 || h.state.FolderFind.Rows[0].Name != "Palette.txt" || h.state.FolderFind.Selected != "" {
			h.interactionFail("Recursive query reuses index and clears old selection")
			return
		}
		h.interactionPass("Recursive typing reuses the same bounded index")
		s.findResult = h.state.FolderFind.Rows[0].Path
		action := "folderfind:select:" + s.findResult
		x, y, ok := h.interactionHit(action, .5)
		if !ok || h.frame.HitAt(float64(x), float64(y)) != action {
			h.interactionFail("Recursive result hit target")
			return
		}
		h.mouseMessage(0x0205, x, y, 0)
		pUpdate.Call(h.hwnd)
		if h.state.FolderFind.Selected != s.findResult || len(h.state.Menu.Items) != 3 {
			h.interactionFail("Right click opens recursive-result context menu")
			return
		}
		s.stage, s.since = 40, time.Now()
	case 40:
		if h.state.Motion.MenuAlpha < .98 {
			if time.Since(s.since) > 2*time.Second {
				h.interactionFail("Recursive result context menu did not settle")
			}
			return
		}
		p := s.findResult
		action := "menu:folderfind:parent:" + p
		x, y, ok := h.interactionHit(action, .5)
		if !ok || h.frame.HitAt(float64(x), float64(y)) != action {
			h.interactionFail("Containing folder context item is not a visible hit target")
			return
		}
		if !h.clickSmoke(action) {
			h.interactionFail("Containing folder click target disappeared")
			return
		}
		if h.state.FolderFind.Active {
			h.interactionFail("Containing folder did not close recursive search: " + h.state.Status)
			return
		}
		if h.state.Explorer.Tab().Current.Path != filepath.Dir(p) {
			h.interactionFail("Containing folder navigation mismatch")
			return
		}
		if h.state.Explorer.Tab().Current.Selected != p {
			h.interactionFail("Containing folder did not select verified result")
			return
		}
		h.interactionPass("Open containing folder selects sandbox result")
		// Explicit native tab clicks and context reopening, then Windows
		// keyboard and mouse messages for navigation. Only disposable paths.
		ex := &h.state.Explorer
		before := ex.Tab().Current.Path
		beforeCount := len(ex.Tabs)
		h.redraw(h.hwnd)
		pUpdate.Call(h.hwnd)
		tabX, tabY, tabOK := h.interactionHit("tab:"+strconv.Itoa(ex.Active), .5)
		if !tabOK {
			h.interactionFail("Tab hover target")
			return
		}
		h.mouseMessage(0x0200, tabX, tabY, 0)
		pUpdate.Call(h.hwnd)
		if !h.clickSmoke("untab:"+strconv.Itoa(ex.Active)) || len(ex.Tabs) != beforeCount-1 || !ex.HasClosedTabs() {
			h.interactionFail("Close tab remembers session view")
			return
		}
		x, y, ok = h.interactionHit("newtab", .5)
		if !ok {
			h.interactionFail("New tab target")
			return
		}
		h.mouseMessage(0x0205, x, y, 0)
		pUpdate.Call(h.hwnd)
		if !h.clickSmoke("menu:reopentab") || len(ex.Tabs) != beforeCount || ex.Tab().Current.Path != before {
			h.interactionFail("Reopen tab restores position and folder")
			return
		}
		h.interactionPass("Session tab close/reopen via actual context menu")
		pSendMessage.Call(h.hwnd, 0x0104, 0x26, 1<<29)
		if ex.Tab().Current.Path != filepath.Dir(before) {
			h.interactionFail("Alt Up navigates parent")
			return
		}
		pSendMessage.Call(h.hwnd, 0x020c, 1<<16, 0)
		if ex.Tab().Current.Path != before {
			h.interactionFail("Mouse back navigates history")
			return
		}
		pSendMessage.Call(h.hwnd, 0x020c, 2<<16, 0)
		if ex.Tab().Current.Path != filepath.Dir(before) {
			h.interactionFail("Mouse forward navigates history")
			return
		}
		h.interactionPass("Scoped Alt and mouse back/forward navigation")
		// The disposable sample WinGo folder has README.md. Use the
		// portable listing path in the smoke (no background listing worker).
		ex.Async = false
		h.state.Focus = ""
		pSendMessage.Call(h.hwnd, 0x0102, 'r', 0)
		if filepath.Base(ex.Tab().Current.Selected) != "README.md" {
			h.interactionFail("File typeahead selects filename")
			return
		}
		h.interactionPass("Typeahead selects actual sandbox file without launching")
		h.redraw(h.hwnd)
		pUpdate.Call(h.hwnd)
		folder := filepath.Join(ex.Tab().Current.Path, "Design")
		x, y, ok = h.interactionHit("go:"+folder, .5)
		if !ok || h.frame.HitAt(float64(x), float64(y)) != "go:"+folder {
			h.interactionFail("Pin candidate in sandbox folder")
			return
		}
		h.mouseMessage(0x0205, x, y, 0)
		pUpdate.Call(h.hwnd)
		if !h.clickSmoke("menu:folderpin:add:"+folder) || !h.state.HasFolderPin(folder) || len(h.state.Preferences().FolderPins) != 0 {
			h.interactionFail("Session folder pin leaked or missing")
			return
		}
		if !h.clickSmoke("folderpin:open:"+folder) || ex.Tab().Current.Path != folder {
			h.interactionFail("Open pinned sandbox folder")
			return
		}
		x, y, ok = h.interactionHit("folderpin:open:"+folder, .5)
		if !ok {
			h.interactionFail("Pinned sidebar row missing")
			return
		}
		h.mouseMessage(0x0205, x, y, 0)
		pUpdate.Call(h.hwnd)
		if !h.clickSmoke("menu:folderpin:remove:"+folder) || h.state.HasFolderPin(folder) {
			h.interactionFail("Unpin folder")
			return
		}
		h.interactionPass("Pin, open and unpin sandbox folder without real preferences")
		h.finishInteraction()
	}
}

var pSmokeFindWindow = user32.NewProc("FindWindowW")

func stockShellSnapshot() (uintptr, uint32) {
	name, _ := windows.UTF16PtrFromString("Shell_TrayWnd")
	hwnd, _, _ := pSmokeFindWindow.Call(uintptr(unsafe.Pointer(name)), 0)
	var pid uint32
	if hwnd != 0 {
		pWindowPID.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	}
	return hwnd, pid
}

// Invoked only on WinGo's own WM_CLOSE triggered by the tested Return action.
// Stock Explorer identity is queried, not modified. If Explorer was absent
// before the test we report that condition rather than claiming a live shell.
func (h *host) recordSmokeReturn() {
	if h.smoke == nil || h.smoke.interaction == nil || !h.smoke.interaction.returnPending {
		return
	}
	s := h.smoke.interaction
	s.returnPending = false
	hwnd, pid := stockShellSnapshot()
	if s.shellBefore == 0 {
		h.interactionPass("Return closes only own HWND; stock shell unavailable at smoke start")
	} else if hwnd == s.shellBefore && pid == s.shellPID && pid != 0 {
		h.interactionPass("Return closes own HWND with same stock Windows taskbar PID/HWND")
	} else {
		h.smoke.err = fmt.Errorf("stock Windows taskbar identity changed during smoke")
		s.steps = append(s.steps, interactionStep{"Stock shell identity did not remain stable", false})
	}
	h.saveInteractionResult()
}
