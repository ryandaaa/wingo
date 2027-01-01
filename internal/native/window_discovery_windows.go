//go:build windows

package native

import (
	"github.com/ryandaaa/wingo/internal/model"
	"runtime"
	"strings"
	"time"
)

type windowDiscoveryResult struct {
	Windows       []windowApp
	Refs          []model.WindowRef
	Identifiers   map[uintptr]identityCacheEntry
	GlobalWindows []windowApp
	GlobalRefs    []model.WindowRef
	GlobalScope   bool
}
type windowDiscovery struct {
	Gate    model.DiscoveryGate
	Results chan windowDiscoveryResult
}

func (h *host) refreshWindows() {
	if h.state.IndependentWindow() || h.hwnd == 0 || h.smoke != nil {
		return
	}
	// Immediate, cheap reconciliation for pin reorder/active highlight. The
	// expensive process/COM/Win32 enumeration runs on one background worker.
	h.reconcileWindows()
	h.requestWindowDiscovery()
}
func (h *host) requestWindowDiscovery() {
	d := &h.windowDiscovery
	start, wait := d.Gate.Request(time.Now(), 180*time.Millisecond)
	if !start {
		if wait > 0 {
			h.scheduleWindowRefresh(uintptr(max(10, wait.Milliseconds())))
		}
		return
	}
	if d.Results == nil {
		d.Results = make(chan windowDiscoveryResult, 1)
	}
	hwnd, ch := h.hwnd, d.Results
	localDevice := ""
	if h.state.OverlayMulti {
		localDevice = h.dockMonitor.Device
	}
	globalScope := h.state.OverlayMulti && h.state.OverlayPrimary && h.state.IndependentDock()
	prior := make(map[uintptr]identityCacheEntry, len(h.windowIDs))
	for k, v := range h.windowIDs {
		prior[k] = v
	}
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		hr, _, _ := pCoInitialize.Call(0, 2)
		comReady := !failed(hr)
		if comReady {
			defer pCoUninitialize.Call()
		}
		windows := windowList(hwnd)
		if globalScope {
			refs, ids := groupRefs(windows, prior, comReady)
			local, localRefs := localDisplayWindows(windows, refs, localDevice, windowMonitorDevice)
			ch <- windowDiscoveryResult{Windows: local, Refs: localRefs, Identifiers: ids, GlobalWindows: windows, GlobalRefs: refs, GlobalScope: true}
		} else {
			if localDevice != "" {
				local := windows[:0]
				for _, w := range windows {
					if strings.EqualFold(windowMonitorDevice(w.Handle), localDevice) {
						local = append(local, w)
					}
				}
				windows = local
			}
			refs, ids := groupRefs(windows, prior, comReady)
			ch <- windowDiscoveryResult{Windows: windows, Refs: refs, Identifiers: ids}
		}
		pPostMessage.Call(hwnd, 0x8036, 0, 0)
	}()
}
func (h *host) finishWindowDiscovery() {
	d := &h.windowDiscovery
	select {
	case result := <-d.Results:
		pending := d.Gate.Done()
		h.windows = result.Windows
		h.windowRefs = result.Refs
		h.windowIDs = result.Identifiers
		h.globalDiscovery = result.GlobalScope
		h.globalWindows = result.GlobalWindows
		h.globalWindowRefs = result.GlobalRefs
		h.switcherHistory.Reconcile(h.switcherCards())
		if fg, _, _ := pForeground.Call(); fg != 0 {
			h.rememberSwitcherForeground(fg, false)
		}
		h.reconcileWindows()
		if h.state.BrutalActive {
			h.state.WorkspaceLoading = false
		}
		h.hideMinimizedCaptionStubs()
		h.reconcileTopBarMaximized()
		h.updateTiling(false)
		if pending {
			h.requestWindowDiscovery()
		}
	default:
	}
}

// One timer for an event burst. Do not reset it on every event, which could
// otherwise delay UI refresh forever when foreground/create/show events flood.
func (h *host) scheduleWindowRefresh(ms uintptr) {
	if h.hwnd == 0 || h.windowRefreshTimer {
		return
	}
	if id, _, _ := pSetTimer.Call(h.hwnd, 2, max(10, ms), 0); id != 0 {
		h.windowRefreshTimer = true
	}
}

// Preserve the immutable global discovery list while separating local tiling
// and top-bar app groups. An unknown monitor or mismatched HWND is never
// admitted to the local control list.
func localDisplayWindows(windows []windowApp, refs []model.WindowRef, device string, where func(uintptr) string) ([]windowApp, []model.WindowRef) {
	var local []windowApp
	var localRefs []model.WindowRef
	if device == "" || len(windows) != len(refs) {
		return nil, nil
	}
	for i, w := range windows {
		if refs[i].ID == uint64(w.Handle) && w.Handle != 0 && strings.EqualFold(where(w.Handle), device) {
			local = append(local, w)
			localRefs = append(localRefs, refs[i])
		}
	}
	return local, localRefs
}
func (h *host) switcherWindowRefs() []model.WindowRef {
	if h.globalDiscovery {
		return h.globalWindowRefs
	}
	return h.windowRefs
}
func (h *host) actionWindows() []windowApp {
	if h.globalDiscovery {
		return h.globalWindows
	}
	return h.windows
}
