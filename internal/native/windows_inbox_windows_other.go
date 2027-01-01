//go:build windows && !amd64

package native

import (
	"context"
	"github.com/ryandaaa/wingo/internal/model"
)

func (h *host) beginNotificationConsent() {
	h.state.WindowsInbox.Status = "Notification listener is not available on this build"
	h.state.WindowsInbox.Busy = false
}
func (h *host) closeNotificationConsent(bool) {}
func (h *host) pollNotificationConsent()      {}
func notificationSnapshot(context.Context, *model.WindowsNotice) notificationResult {
	return notificationResult{Status: "Notification listener is not available on this build"}
}

func observeNotificationChanges(context.Context, uintptr, uint64) {}
