package model

import (
	"strings"
	"time"
)

const StatusToastDuration = 5 * time.Second

type ToastClock struct {
	Text      string
	remaining time.Duration
	previous  time.Time
	paused    bool
}

func (c *ToastClock) Observe(now time.Time, text string, pause bool) bool {
	if text == "" {
		*c = ToastClock{}
		return false
	}
	if text != c.Text {
		*c = ToastClock{Text: text, remaining: StatusToastDuration, previous: now, paused: pause}
		return false
	}
	if !c.paused && !pause {
		c.remaining -= max(time.Duration(0), now.Sub(c.previous))
	}
	c.previous = now
	c.paused = pause
	return c.remaining <= 0 && !pause
}
func (c *ToastClock) Fraction() float64 {
	return max(0, min(1, float64(c.remaining)/float64(StatusToastDuration)))
}
func PersistentStatusToast(text string) bool {
	// Keep explicit shell-recovery errors visible until acknowledged.
	return strings.HasPrefix(text, "Restore request failed") || strings.HasPrefix(text, "Recovery failed") || strings.HasPrefix(text, "Recovery watchdog") || strings.HasPrefix(text, "Could not restore Explorer")
}
