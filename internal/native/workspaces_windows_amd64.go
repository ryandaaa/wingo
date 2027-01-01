//go:build windows && amd64

package native

import (
	"fmt"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
)

var clsidVirtualDesktopManager = windows.GUID{Data1: 0xaa509086, Data2: 0x5ca9, Data3: 0x4c25, Data4: [8]byte{0x8f, 0x95, 0x58, 0x9d, 0x3c, 0x07, 0xb4, 0x8a}}
var iidVirtualDesktopManager = windows.GUID{Data1: 0xa5cd92ff, Data2: 0x29be, Data3: 0x454c, Data4: [8]byte{0x8d, 0x04, 0xd8, 0x28, 0x79, 0xfb, 0x3f, 0x1b}}

type workspaceJobResult struct {
	Snapshot      model.WorkspaceSnapshot
	MoveStatus    string
	StepResult    bool
	StepConfirmed bool
}
type workspaceWalk struct {
	Own, Manager uintptr
	Rows         []model.WorkspaceWindow
	Cache        map[uint32]windowProcessIdentity
	Partial      bool
	Inspected    int
}

func desktopManager() uintptr {
	var m uintptr
	hr, _, _ := pCoCreate.Call(uintptr(unsafe.Pointer(&clsidVirtualDesktopManager)), 0, 1, uintptr(unsafe.Pointer(&iidVirtualDesktopManager)), uintptr(unsafe.Pointer(&m)))
	if failed(hr) {
		return 0
	}
	return m
}
func workspaceWindowCandidate(hwnd uintptr) bool {
	if hwnd == 0 {
		return false
	}
	valid, _, _ := pIsRealWindow.Call(hwnd)
	visible, _, _ := pVisible.Call(hwnd)
	if valid == 0 || visible == 0 {
		return false
	}
	owner, _, _ := pGetWindow.Call(hwnd, 4)
	ex, _, _ := pGetWindowLong.Call(hwnd, ^uintptr(19))
	if owner != 0 || ex&0x80 != 0 {
		return false
	}
	var cloak uint32
	hr, _, _ := pDwmCloaked.Call(hwnd, 14, uintptr(unsafe.Pointer(&cloak)), 4)
	// Other virtual desktop windows may be shell-cloaked; app/inherited
	// cloaked windows are not included, and COM must confirm desktop ID.
	return failed(hr) || cloak&^uint32(2) == 0
}
func workspaceWindow(hwnd, manager uintptr, cache map[uint32]windowProcessIdentity) (model.WorkspaceWindow, bool) {
	if !workspaceWindowCandidate(hwnd) {
		return model.WorkspaceWindow{}, false
	}
	title := windowTitle(hwnd)
	class := windowClass(hwnd)
	if title == "" || title == "Program Manager" || class == "Shell_TrayWnd" || class == "Progman" || class == "WorkerW" {
		return model.WorkspaceWindow{}, false
	}
	var pid uint32
	tid, _, _ := pWindowPID.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	if tid == 0 || pid == 0 || !tileSameUser(pid) {
		return model.WorkspaceWindow{}, false
	}
	proc, ok := cache[pid]
	if !ok {
		proc = processWindowIdentity(pid)
		if cache != nil {
			cache[pid] = proc
		}
	}
	identity := model.WindowIdentity{PID: pid, TID: uint32(tid), ProcessStarted: proc.Started, Path: proc.Path, Class: class}
	if !identity.Valid() {
		return model.WorkspaceWindow{}, false
	}
	var desktop windows.GUID
	var current int32
	if failed(com(manager, 3, hwnd, uintptr(unsafe.Pointer(&current)))) || failed(com(manager, 4, hwnd, uintptr(unsafe.Pointer(&desktop)))) || desktop == (windows.GUID{}) {
		return model.WorkspaceWindow{}, false
	}
	var bounds rect
	pWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&bounds)))
	name := strings.TrimSuffix(filepath.Base(proc.Path), filepath.Ext(proc.Path))
	return model.WorkspaceWindow{Ref: model.WindowRef{ID: uint64(hwnd), Token: identity.Token(uint64(hwnd), title), Title: title, Name: name, Path: proc.Path}, Desktop: strings.ToLower(desktop.String()), Current: current != 0, Bounds: model.Bounds{Left: bounds.L, Top: bounds.T, Right: bounds.R, Bottom: bounds.B}}, true
}

var workspaceEnumCallback = syscall.NewCallback(func(hwnd, lparam uintptr) uintptr {
	walk := (*workspaceWalk)(unsafe.Pointer(lparam))
	walk.Inspected++
	if walk.Inspected > 2048 || len(walk.Rows) >= 128 {
		walk.Partial = true
		return 0
	}
	if hwnd == walk.Own {
		return 1
	}
	if row, ok := workspaceWindow(hwnd, walk.Manager, walk.Cache); ok {
		walk.Rows = append(walk.Rows, row)
	}
	return 1
})

func readWorkspaces(own, manager uintptr) model.WorkspaceSnapshot {
	if manager == 0 {
		return model.WorkspaceSnapshot{Status: "Windows virtual desktop interface unavailable"}
	}
	before, beforeOK := readWorkspaceRegistry()
	walk := &workspaceWalk{Own: own, Manager: manager, Cache: map[uint32]windowProcessIdentity{}}
	pEnumWindows.Call(workspaceEnumCallback, uintptr(unsafe.Pointer(walk)))
	runtime.KeepAlive(walk)
	result := model.WorkspaceSnapshot{Available: true, Partial: walk.Partial, Groups: model.GroupWorkspaces(walk.Rows), Status: "Observed desktops only"}
	after, afterOK := readWorkspaceRegistry()
	if beforeOK && afterOK && before.Current == after.Current && slices.Equal(before.IDs, after.IDs) {
		if groups, valid := model.MergeWorkspaceRegistry(walk.Rows, after, readWorkspaceNames(after.IDs)); valid {
			result.Groups = groups
			result.RegistryOrdered = true
			result.CurrentDesktop = after.Current
			result.Status = "Windows desktop order"
		}
	}
	return result
}
func (h *host) requestWorkspaces(moveWindow string, target string) {
	if h.workspaceBusy || h.hwnd == 0 || h.smoke != nil {
		return
	}
	var source model.WorkspaceWindow
	var dest model.WorkspaceGroup
	if moveWindow != "" {
		var ok bool
		source, dest, ok = h.state.Workspaces.ResolveMove(moveWindow, target)
		if !ok {
			h.state.WorkspaceStatus = "Selection changed; choose a window and destination"
			return
		}
	}
	if h.workspaceResults == nil {
		h.workspaceResults = make(chan workspaceJobResult, 1)
	}
	h.workspaceBusy = true
	h.state.WorkspaceLoading = true
	hwnd, ch := h.hwnd, h.workspaceResults
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		hr, _, _ := pCoInitialize.Call(0, 2)
		manager := uintptr(0)
		if !failed(hr) {
			defer pCoUninitialize.Call()
			manager = desktopManager()
			if manager != 0 {
				defer com(manager, 2)
			}
		}
		result := workspaceJobResult{}
		if moveWindow != "" {
			result.MoveStatus = "Windows could not move the window"
			if manager != 0 {
				current, ok := workspaceWindow(uintptr(source.Ref.ID), manager, nil)
				if !ok || !current.Current || current.Ref.ActionID() != source.Ref.ActionID() {
					result.MoveStatus = "Source window changed; select again"
				} else {
					targetLive := false
					for _, w := range dest.Windows {
						if live, found := workspaceWindow(uintptr(w.Ref.ID), manager, nil); found && !live.Current && live.Desktop == dest.Key && live.Ref.ActionID() == w.Ref.ActionID() {
							targetLive = true
							break
						}
					}
					// Empty desktop destinations are allowed only after a fresh
					// registry read sandwich around public COM observations,
					// and a separate live current-source check.
					if !targetLive && len(dest.Windows) == 0 && dest.DesktopID == dest.Key {
						fresh := readWorkspaces(hwnd, manager)
						if fresh.RegistryOrdered && fresh.CurrentDesktop == current.Desktop {
							for _, group := range fresh.Groups {
								if !group.Current && group.Key == dest.Key && group.DesktopID == dest.DesktopID && group.Ordinal > 0 {
									targetLive = true
									break
								}
							}
						}
						// The source itself must still be the exact observed
						// window and on the same desktop after registry reads.
						if live, found := workspaceWindow(uintptr(source.Ref.ID), manager, nil); !found || !live.Current || live.Desktop != current.Desktop || live.Ref.ActionID() != current.Ref.ActionID() {
							targetLive = false
						}
						// Recheck order/current at the call boundary; no
						// mutation occurs if the IDs changed during the scan.
						ids := make([]string, 0, len(fresh.Groups))
						for _, group := range fresh.Groups {
							ids = append(ids, group.DesktopID)
						}
						if reg, found := readWorkspaceRegistry(); !found || reg.Current != current.Desktop || !slices.Equal(reg.IDs, ids) || !slices.Contains(reg.IDs, dest.Key) {
							targetLive = false
						}
					}
					g, e := windows.GUIDFromString(dest.Key)
					if !targetLive || e != nil {
						result.MoveStatus = "Destination changed; refresh workspaces"
					} else if hr := com(manager, 5, uintptr(current.Ref.ID), uintptr(unsafe.Pointer(&g))); !failed(hr) {
						var actual windows.GUID
						if !failed(com(manager, 4, uintptr(current.Ref.ID), uintptr(unsafe.Pointer(&actual)))) && actual == g {
							result.MoveStatus = "Window moved"
						} else {
							result.MoveStatus = "Move requested; refresh to verify"
						}
					} else {
						result.MoveStatus = fmt.Sprintf("Windows refused the move (0x%08x); use Task View", uint32(hr))
					}
				}
			}
		}
		result.Snapshot = readWorkspaces(hwnd, manager)
		ch <- result
		pPostMessage.Call(hwnd, 0x8051, 0, 0)
	}()
}
func (h *host) finishWorkspaces() {
	select {
	case r := <-h.workspaceResults:
		h.workspaceBusy = false
		h.state.WorkspaceLoading = false
		if r.StepResult {
			h.state.WorkspaceClosing = false
			h.workspaceClosePlan = model.WorkspaceRegistry{}
			h.state.WorkspaceStatus = r.MoveStatus
			if r.StepConfirmed {
				if h.state.Panel == "Workspaces" {
					h.state.Panel = ""
				}
				h.state.WorkspaceSelected = ""
				h.state.WorkspaceTarget = ""
				h.scheduleWindowRefresh(220)
			} else if h.state.Panel == "Workspaces" {
				// The old list is not proof of the current desktop. Refresh
				// observations after the bounded attempt, without retrying
				// the shortcut or making any registry modifications.
				h.requestWorkspaces("", "")
			}
			return
		}
		h.state.SetWorkspaceSnapshot(r.Snapshot)
		if r.MoveStatus != "" {
			h.state.WorkspaceStatus = r.MoveStatus
		}
	default:
	}
}

// requestWorkspaceStep is shared groundwork for a future verified four-finger
// gesture, but is currently called only by the explicit workspace buttons.
func (h *host) requestWorkspaceStep(action string) {
	if h.workspaceBusy || h.hwnd == 0 || h.smoke != nil {
		return
	}
	dir := 1
	if action == "previous" {
		dir = -1
	}
	observed, ok := readWorkspaceRegistry()
	if !ok {
		h.state.WorkspaceStatus = "Desktop order unavailable; use Task View"
		return
	}
	plan, status := model.PlanWorkspaceStep(observed, dir)
	if status == model.WorkspaceStepEdge {
		h.state.WorkspaceStatus = "No adjacent desktop"
		return
	}
	if status != model.WorkspaceStepWaiting {
		h.state.WorkspaceStatus = "Desktop order unavailable; use Task View"
		return
	}
	h.requestVerifiedWorkspaceOperation(action, observed, plan.Observe, "Desktop switched")
}

func (h *host) requestWorkspaceChange(action string) {
	confirmed := h.workspaceClosePlan
	if action == "close" {
		if !h.state.WorkspaceClosing {
			return
		}
		// Consume confirmation even if another operation is underway, so
		// a stale click after a desktop change cannot remove another one.
		h.state.WorkspaceClosing = false
		h.workspaceClosePlan = model.WorkspaceRegistry{}
	}
	if h.workspaceBusy || h.hwnd == 0 || h.smoke != nil {
		return
	}
	observed, ok := readWorkspaceRegistry()
	if !ok {
		h.state.WorkspaceStatus = "Desktop order unavailable; use Task View"
		return
	}
	if action == "close" && (confirmed.Current == "" || confirmed.Current != observed.Current || !slices.Equal(confirmed.IDs, observed.IDs)) {
		h.state.WorkspaceStatus = "Desktops changed; confirm the current desktop again"
		return
	}
	plan, status := model.PlanWorkspaceChange(observed, action)
	if status == model.WorkspaceStepEdge {
		if action == "close" {
			h.state.WorkspaceStatus = "Cannot close the only desktop"
		} else {
			h.state.WorkspaceStatus = "Desktop limit reached"
		}
		return
	}
	if status != model.WorkspaceStepWaiting {
		h.state.WorkspaceStatus = "Desktop order unavailable; use Task View"
		return
	}
	success := "Desktop created"
	if action == "close" {
		success = "Desktop closed"
	}
	h.requestVerifiedWorkspaceOperation(action, observed, plan.Observe, success)
}

func (h *host) requestVerifiedWorkspaceOperation(action string, observed model.WorkspaceRegistry, observe func(model.WorkspaceRegistry) model.WorkspaceStepState, success string) {
	// Exact initial snapshot, not a merely waiting transitional state.
	// Never send a shortcut against a desktop that changed after planning.
	if fresh, found := readWorkspaceRegistry(); !found || fresh.Current != observed.Current || !slices.Equal(fresh.IDs, observed.IDs) {
		h.state.WorkspaceStatus = "Desktops changed; refresh and try again"
		return
	}
	if e := desktopShortcut(action); e != nil {
		h.state.WorkspaceStatus = e.Error()
		return
	}
	if h.workspaceResults == nil {
		h.workspaceResults = make(chan workspaceJobResult, 1)
	}
	h.workspaceBusy = true
	h.state.WorkspaceLoading = true
	hwnd, ch := h.hwnd, h.workspaceResults
	go func() {
		// Observe only, with a fixed deadline. No retry even if the first
		// command was not observed; close/create are never duplicated.
		result := workspaceJobResult{StepResult: true, MoveStatus: "Desktop change not confirmed; use Task View"}
		deadline := time.Now().Add(1500 * time.Millisecond)
		for time.Now().Before(deadline) {
			if live, valid := readWorkspaceRegistry(); valid {
				status := observe(live)
				if status == model.WorkspaceStepConfirmed {
					result.StepConfirmed = true
					result.MoveStatus = success
					break
				}
				if status == model.WorkspaceStepChanged {
					result.MoveStatus = "Desktops changed; refresh and try again"
					break
				}
			}
			time.Sleep(65 * time.Millisecond)
		}
		ch <- result
		pPostMessage.Call(hwnd, 0x8051, 0, 0)
	}()
}

// Only documented, fixed virtual-desktop shortcuts on explicit click; no
// undocumented COM interfaces, registry writes, or simulated workspace IDs.
func desktopShortcut(action string) error {
	var keys []uint16
	switch action {
	case "previous":
		keys = []uint16{0x5b, 0x11, 0x25}
	case "next":
		keys = []uint16{0x5b, 0x11, 0x27}
	case "new":
		keys = []uint16{0x5b, 0x11, 'D'}
	case "close":
		keys = []uint16{0x5b, 0x11, 0x73}
	case "taskview":
		keys = []uint16{0x5b, 0x09}
	default:
		return fmt.Errorf("Unsupported workspace command")
	}
	for _, key := range []uintptr{0x10, 0x11, 0x12, 0x5b, 0x5c, uintptr(keys[len(keys)-1])} {
		if r, _, _ := pAccessAsyncKey.Call(key); int16(r) < 0 {
			return fmt.Errorf("Release keyboard keys and try again")
		}
	}
	events := make([]accessInput, 0, len(keys)*2)
	event := func(k uint16, up bool) accessInput {
		flags := uint32(0)
		if k == 0x5b || k == 0x25 || k == 0x27 {
			flags = 1
		}
		if up {
			flags |= 2
		}
		return accessInput{Kind: 1, Keyboard: accessKey{VK: k, Flags: flags}}
	}
	for _, k := range keys {
		events = append(events, event(k, false))
	}
	for i := len(keys) - 1; i >= 0; i-- {
		events = append(events, event(keys[i], true))
	}
	n, _, _ := pAccessInput.Call(uintptr(len(events)), uintptr(unsafe.Pointer(&events[0])), unsafe.Sizeof(accessInput{}))
	if n != uintptr(len(events)) {
		if n > 0 {
			release := events[len(keys):]
			pAccessInput.Call(uintptr(len(release)), uintptr(unsafe.Pointer(&release[0])), unsafe.Sizeof(accessInput{}))
		}
		return fmt.Errorf("Windows refused the shortcut")
	}
	return nil
}
func (h *host) requestWorkspaceJump(target string) {
	if h.workspaceBusy || h.smoke != nil || h.state.BrutalActive || !h.state.Workspaces.RegistryOrdered {
		return
	}
	observed, ok := readWorkspaceRegistry()
	if !ok || observed.Current != h.state.Workspaces.CurrentDesktop {
		h.state.WorkspaceStatus = "Desktop list changed; refresh"
		return
	}
	plans, ok := model.PlanWorkspaceJump(observed, target)
	if !ok {
		h.state.WorkspaceStatus = "Choose an available desktop"
		return
	}
	if len(plans) == 1 {
		act := "next"
		if slices.Index(observed.IDs, target) < slices.Index(observed.IDs, observed.Current) {
			act = "previous"
		}
		h.requestVerifiedWorkspaceOperation(act, observed, plans[0].Observe, "Desktop switched")
		return
	}
	if h.workspaceResults == nil {
		h.workspaceResults = make(chan workspaceJobResult, 1)
	}
	h.workspaceBusy = true
	h.state.WorkspaceLoading = true
	hwnd, ch := h.hwnd, h.workspaceResults
	go func() {
		result := workspaceJobResult{StepResult: true, MoveStatus: "Desktop switch not confirmed"}
		defer func() { ch <- result; pPostMessage.Call(hwnd, 0x8051, 0, 0) }()
		for _, plan := range plans {
			if stockShellAbsent() {
				result.MoveStatus = "Windows Explorer is unavailable"
				return
			}
			current, ok := readWorkspaceRegistry()
			if !ok || plan.Observe(current) != model.WorkspaceStepWaiting {
				result.MoveStatus = "Desktop order changed"
				return
			}
			act := "next"
			if slices.Index(plan.IDs, plan.Target) < slices.Index(plan.IDs, plan.Origin) {
				act = "previous"
			}
			if e := desktopShortcut(act); e != nil {
				result.MoveStatus = e.Error()
				return
			}
			confirmed := false
			for deadline := time.Now().Add(1500 * time.Millisecond); time.Now().Before(deadline); {
				if live, ok := readWorkspaceRegistry(); ok {
					switch plan.Observe(live) {
					case model.WorkspaceStepConfirmed:
						confirmed = true
					case model.WorkspaceStepChanged:
						result.MoveStatus = "Desktop order changed"
						return
					}
				}
				if confirmed {
					break
				}
				time.Sleep(65 * time.Millisecond)
			}
			if !confirmed {
				return
			}
		}
		result.StepConfirmed = true
		result.MoveStatus = "Desktop switched"
	}()
}
func (h *host) workspaceAction(a string) bool {
	if !h.state.IndependentDock() || !strings.HasPrefix(a, "workspace:") {
		return false
	}
	s := h.state
	// Native virtual-desktop shortcuts require the stock shell. Do not
	// send ineffective commands, or move a window to an inaccessible
	// workspace, while WinGo's temporary shell owns the desktop.
	if s.BrutalActive && (a == "workspace:previous" || a == "workspace:next" || a == "workspace:new" || a == "workspace:close-ask" || a == "workspace:close" || a == "workspace:move" || a == "workspace:taskview" || strings.HasPrefix(a, "workspace:switch:")) {
		s.WorkspaceStatus = "Windows desktop management requires Explorer"
		return true
	}
	switch a {
	case "workspace:panel":
		s.WorkspaceMoveMode = false
		s.WorkspaceSelected = ""
		s.WorkspaceTarget = ""
		s.WorkspaceScroll = 0
		s.WorkspaceWindowScroll = 0
		s.Panel = "Workspaces"
		s.Menu = model.ContextMenu{}
		s.Focus = ""
		s.WorkspaceClosing = false
		h.workspaceClosePlan = model.WorkspaceRegistry{}
		s.WorkspaceStatus = ""
		if s.BrutalActive {
			s.WorkspaceLoading = true
			h.refreshWindows()
		} else {
			h.requestWorkspaces("", "")
		}
	case "workspace:move-mode":
		if !s.BrutalActive && s.Workspaces.Available && s.Workspaces.RegistryOrdered && !s.WorkspaceLoading {
			s.WorkspaceMoveMode = true
			s.WorkspaceSelected = ""
			s.WorkspaceTarget = ""
			s.WorkspaceWindowScroll = 0
		}
	case "workspace:cancel-move":
		s.WorkspaceMoveMode = false
		s.WorkspaceSelected = ""
		s.WorkspaceTarget = ""
	case "workspace:refresh":
		s.WorkspaceClosing = false
		h.workspaceClosePlan = model.WorkspaceRegistry{}
		s.WorkspaceStatus = ""
		if s.BrutalActive {
			s.WorkspaceLoading = true
			h.refreshWindows()
		} else {
			h.requestWorkspaces("", "")
		}
	case "workspace:close-ask":
		if h.workspaceBusy || h.smoke != nil {
			return true
		}
		s.WorkspaceClosing = false
		h.workspaceClosePlan = model.WorkspaceRegistry{}
		// Confirm the specific desktop the user is looking at, not whatever
		// becomes current by the time they press the confirmation button.
		if live, ok := readWorkspaceRegistry(); ok && s.Workspaces.RegistryOrdered && s.Workspaces.CurrentDesktop == live.Current && len(live.IDs) > 1 {
			h.workspaceClosePlan = live
			s.WorkspaceClosing = true
		} else {
			s.WorkspaceStatus = "Refresh desktop order before closing a desktop"
		}
	case "workspace:close-cancel":
		s.WorkspaceClosing = false
		h.workspaceClosePlan = model.WorkspaceRegistry{}
	case "workspace:move":
		if !s.WorkspaceLoading && s.WorkspaceSelected != "" && s.WorkspaceTarget != "" {
			h.requestWorkspaces(s.WorkspaceSelected, s.WorkspaceTarget)
		}
	case "workspace:previous", "workspace:next":
		h.requestWorkspaceStep(strings.TrimPrefix(a, "workspace:"))
	case "workspace:new", "workspace:close":
		h.requestWorkspaceChange(strings.TrimPrefix(a, "workspace:"))
	case "workspace:taskview":
		if h.workspaceBusy {
			return true
		}
		if e := desktopShortcut(strings.TrimPrefix(a, "workspace:")); e != nil {
			s.WorkspaceStatus = e.Error()
		} else {
			s.Panel = ""
			s.WorkspaceStatus = "Windows shortcut sent"
			s.WorkspaceClosing = false
			s.WorkspaceSelected = ""
			s.WorkspaceTarget = ""
			h.scheduleWindowRefresh(220)
		}
	default:
		if id, ok := strings.CutPrefix(a, "workspace:switch:"); ok {
			h.requestWorkspaceJump(id)
			return true
		}
		if id, ok := strings.CutPrefix(a, "workspace:select:"); ok && s.WorkspaceMoveMode {
			for _, g := range s.Workspaces.Groups {
				if g.Current {
					for _, w := range g.Windows {
						if w.Ref.ActionID() == id {
							s.WorkspaceSelected = id
						}
					}
				}
			}
		}
		if id, ok := strings.CutPrefix(a, "workspace:target:"); ok && s.WorkspaceMoveMode {
			for _, g := range s.Workspaces.Groups {
				if !g.Current && g.Key == id {
					s.WorkspaceTarget = id
				}
			}
		}
	}
	return true
}
