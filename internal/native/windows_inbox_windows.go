//go:build windows

package native

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/ryandaaa/wingo/internal/model"
)

type notificationResult struct {
	Generation       uint64
	Rows             []model.WindowsNotice
	Allowed, Partial bool
	Status           string
}
type notificationHost struct {
	watchCancel                                context.CancelFunc
	watchActive, watchAttempted, changePending bool
	watchDone                                  chan uint64
	cancel                                     context.CancelFunc
	visible, worker, attempted                 bool
	generation                                 uint64
	lastRead                                   time.Time
	results                                    chan notificationResult
	op, info                                   uintptr // UI-thread consent operation and IAsyncInfo
	initialized                                bool
	deadline                                   time.Time
}

func (h *host) ensureNotifications() {
	if h.smoke != nil || !h.state.NativeMode || h.hwnd == 0 {
		return
	}
	inbox := &h.state.WindowsInbox
	n := &h.notices
	visible := h.state.Panel == "Inbox" && inbox.Selected
	if !visible {
		if n.visible {
			n.generation++
			h.stopNotificationWatch()
			if n.cancel != nil {
				n.cancel()
				n.cancel = nil
			}
			n.visible = false
			n.attempted = false
			inbox.ClearRows()
			inbox.Busy = n.op != 0
			// Never animate a cached frame containing private notification text.
			h.engine.ForgetPanel("Inbox")
			h.state.PanelScroll = 0
		}
		return
	}
	n.visible = true
	if inbox.Enabled && !n.watchAttempted && !n.watchActive {
		h.startNotificationWatch()
	}
	if inbox.Enabled && !inbox.Loaded && !n.attempted && !n.worker {
		h.readNotifications(nil)
	}
}
func (h *host) notificationAction(a string) bool {
	if !strings.HasPrefix(a, "winnotice:") {
		return false
	}
	if !h.state.NativeMode || h.smoke != nil {
		return true
	}
	inbox := &h.state.WindowsInbox
	n := &h.notices
	switch a {
	case "winnotice:local":
		inbox.Selected = false
		h.state.PanelScroll = 0
	case "winnotice:windows":
		inbox.Selected = true
		h.state.PanelScroll = 0
	case "winnotice:connect":
		if h.state.Panel == "Inbox" && inbox.Selected && !n.worker && n.op == 0 {
			h.beginNotificationConsent()
		}
	case "winnotice:disconnect":
		h.closeNotificationConsent(true)
		h.stopNotificationWatch()
		if n.cancel != nil {
			n.cancel()
			n.cancel = nil
		}
		n.generation++
		inbox.Enabled = false
		inbox.Busy = false
		inbox.ClearRows()
		h.engine.ForgetPanel("Inbox")
		inbox.Status = ""
		n.attempted = false
	case "winnotice:settings":
		if err := shellOpen("ms-settings:privacy-notifications", h.hwnd); err != nil {
			inbox.Status = "Windows notification privacy settings unavailable"
		}
	case "winnotice:refresh":
		if inbox.Enabled && h.state.Panel == "Inbox" && inbox.Selected && !n.worker && time.Since(n.lastRead) >= 2*time.Second {
			h.readNotifications(nil)
		}
	default:
		if raw, ok := strings.CutPrefix(a, "winnotice:remove:"); ok && inbox.Enabled && h.state.Panel == "Inbox" && inbox.Selected && !n.worker {
			id, err := strconv.ParseUint(raw, 10, 32)
			if err == nil {
				if row, found := inbox.Find(uint32(id)); found {
					// Mutate only the entry explicitly dismissed. Worker checks the
					// Windows ID AND creation time again before removal.
					h.readNotifications(&row)
				}
			}
		}
	}
	return true
}
func (h *host) readNotifications(remove *model.WindowsNotice) {
	n := &h.notices
	inbox := &h.state.WindowsInbox
	if n.worker || !inbox.Enabled || h.state.Panel != "Inbox" || !inbox.Selected {
		return
	}
	n.worker = true
	n.attempted = true
	n.lastRead = time.Now()
	inbox.Busy = true
	inbox.Status = ""
	if n.results == nil {
		n.results = make(chan notificationResult, 1)
	}
	ch, hwnd, generation := n.results, h.hwnd, n.generation
	// Only ID and creation time leave the UI thread for targeted dismissal.
	var target *model.WindowsNotice
	if remove != nil {
		target = &model.WindowsNotice{ID: remove.ID, Created: remove.Created}
	}
	ctx, cancel := context.WithCancel(context.Background())
	n.cancel = cancel
	go func() {
		defer cancel()
		out := notificationSnapshot(ctx, target)
		out.Generation = generation
		ch <- out
		pPostMessage.Call(hwnd, 0x8031, 0, 0)
	}()
}
func (h *host) finishNotifications() {
	n := &h.notices
	inbox := &h.state.WindowsInbox
	select {
	case out := <-n.results:
		n.worker = false
		n.cancel = nil
		inbox.Busy = false
		if out.Generation != n.generation || h.state.Panel != "Inbox" || !inbox.Selected || !inbox.Enabled {
			return
		}
		inbox.Status = out.Status
		if !out.Allowed {
			inbox.Enabled = false
			h.stopNotificationWatch()
			inbox.ClearRows()
			h.engine.ForgetPanel("Inbox")
			return
		}
		inbox.SetRows(out.Rows, out.Partial)
		h.state.PanelScroll = 0
	default:
	}
}

// The OS event callback sends only a token. Throttle expensive GetNotificationsAsync
// calls, coalesce bursts, stop watching during close/disconnect, and use
// explicit Refresh when the event API is unavailable.
func (h *host) startNotificationWatch() {
	n := &h.notices
	if n.watchActive || n.watchAttempted {
		return
	}
	n.watchAttempted = true
	n.watchActive = true
	if n.watchDone == nil {
		n.watchDone = make(chan uint64, 1)
	}
	ctx, cancel := context.WithCancel(context.Background())
	n.watchCancel = cancel
	hwnd, generation, ch := h.hwnd, n.generation, n.watchDone
	go func() {
		defer cancel()
		observeNotificationChanges(ctx, hwnd, generation)
		ch <- generation
		pPostMessage.Call(hwnd, 0x8033, 0, 0)
	}()
}
func (h *host) stopNotificationWatch() {
	n := &h.notices
	if n.watchCancel != nil {
		n.watchCancel()
		n.watchCancel = nil
	}
	n.watchAttempted = false
	n.changePending = false
	if h.hwnd != 0 {
		pKillTimer.Call(h.hwnd, 9)
	}
}
func (h *host) finishNotificationWatch() {
	n := &h.notices
	select {
	case generation := <-n.watchDone:
		n.watchActive = false
		n.watchCancel = nil
		if n.generation != generation {
			n.watchAttempted = false
		}
	default:
	}
}
func (h *host) notificationChanged(generation uint64) {
	n := &h.notices
	if generation != n.generation || !n.visible || !h.state.WindowsInbox.Enabled {
		return
	}
	if !n.changePending {
		n.changePending = true
		// First event sets a fixed timer, so an endless burst cannot postpone it
		// indefinitely. Minimum five seconds between expensive OS reads.
		delay := max(700*time.Millisecond, 5*time.Second-time.Since(n.lastRead))
		pSetTimer.Call(h.hwnd, 9, uintptr(delay/time.Millisecond), 0)
	}
}
func (h *host) refreshChangedNotifications() {
	n := &h.notices
	if !n.changePending || !n.visible || !h.state.WindowsInbox.Enabled {
		pKillTimer.Call(h.hwnd, 9)
		n.changePending = false
		return
	}
	if n.worker {
		return
	}
	if time.Since(n.lastRead) < 5*time.Second {
		return
	}
	pKillTimer.Call(h.hwnd, 9)
	n.changePending = false
	h.readNotifications(nil)
}
