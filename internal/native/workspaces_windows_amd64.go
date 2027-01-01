//go:build windows && amd64

package native

import (
	"fmt"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"unsafe"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
)

var clsidVirtualDesktopManager = windows.GUID{Data1: 0xaa509086, Data2: 0x5ca9, Data3: 0x4c25, Data4: [8]byte{0x8f, 0x95, 0x58, 0x9d, 0x3c, 0x07, 0xb4, 0x8a}}
var iidVirtualDesktopManager = windows.GUID{Data1: 0xa5cd92ff, Data2: 0x29be, Data3: 0x454c, Data4: [8]byte{0x8d, 0x04, 0xd8, 0x28, 0x79, 0xfb, 0x3f, 0x1b}}

type workspaceJobResult struct {
	Snapshot   model.WorkspaceSnapshot
	MoveStatus string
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
		h.state.SetWorkspaceSnapshot(r.Snapshot)
		if r.MoveStatus != "" {
			h.state.WorkspaceStatus = r.MoveStatus
		}
	default:
	}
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
func (h *host) workspaceAction(a string) bool {
	if !h.state.IndependentDock() || !strings.HasPrefix(a, "workspace:") {
		return false
	}
	s := h.state
	switch a {
	case "workspace:panel":
		s.Panel = "Workspaces"
		s.Menu = model.ContextMenu{}
		s.Focus = ""
		s.WorkspaceClosing = false
		s.WorkspaceStatus = ""
		h.requestWorkspaces("", "")
	case "workspace:refresh":
		s.WorkspaceStatus = ""
		h.requestWorkspaces("", "")
	case "workspace:close-ask":
		s.WorkspaceClosing = true
	case "workspace:close-cancel":
		s.WorkspaceClosing = false
	case "workspace:move":
		if !s.WorkspaceLoading && s.WorkspaceSelected != "" && s.WorkspaceTarget != "" {
			h.requestWorkspaces(s.WorkspaceSelected, s.WorkspaceTarget)
		}
	case "workspace:previous", "workspace:next", "workspace:new", "workspace:close", "workspace:taskview":
		if a == "workspace:close" && !s.WorkspaceClosing {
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
		if id, ok := strings.CutPrefix(a, "workspace:select:"); ok {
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
		if id, ok := strings.CutPrefix(a, "workspace:target:"); ok {
			for _, g := range s.Workspaces.Groups {
				if !g.Current && g.Key == id {
					s.WorkspaceTarget = id
				}
			}
		}
	}
	return true
}
