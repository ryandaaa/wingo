//go:build windows

package native

import (
	"github.com/ryandaaa/wingo/internal/model"
	"runtime"
	"strings"
	"time"
)

type windowDiscoveryResult struct {
	Windows     []windowApp
	Refs        []model.WindowRef
	Identifiers map[uintptr]identityCacheEntry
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
		h.switcherHistory.Reconcile(h.switcherCards())
		if fg, _, _ := pForeground.Call(); fg != 0 {
			h.rememberSwitcherForeground(fg, false)
		}
		h.reconcileWindows()
		h.hideMinimizedCaptionStubs()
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
