package model

import (
	"testing"
	"time"
)

func TestFocusRetryOnlyWithinGesture(t *testing.T) {
	const target, owner, origin, prior = uint64(11), uint64(12), uint64(13), uint64(14)
	for _, v := range []uint64{0, owner, origin, prior} {
		if !FocusRetryAllowed(v, target, owner, origin, prior, false) {
			t.Fatal("rejected", v)
		}
	}
	for _, v := range []uint64{target, 22, 99} {
		if FocusRetryAllowed(v, target, owner, origin, prior, false) {
			t.Fatal("unexpected", v)
		}
	}
	if FocusRetryAllowed(owner, target, owner, origin, prior, true) {
		t.Fatal("new input")
	}
}
func TestStatusToastHoverBusyAndReset(t *testing.T) {
	var c ToastClock
	n := time.Now()
	if c.Observe(n, "Copied", false) {
		t.Fatal("first frame")
	}
	if c.Observe(n.Add(2*time.Second), "Copied", true) {
		t.Fatal("hover")
	}
	if c.Observe(n.Add(20*time.Second), "Copied", true) {
		t.Fatal("hover expired")
	}
	if c.Observe(n.Add(21*time.Second), "Copied", false) {
		t.Fatal("resume expired")
	}
	if c.Observe(n.Add(26*time.Second), "Saved", false) {
		t.Fatal("new message expired")
	}
	if !c.Observe(n.Add(31*time.Second), "Saved", false) {
		t.Fatal("not expired")
	}
	if c.Observe(n.Add(32*time.Second), "", false) || c.Text != "" {
		t.Fatal("empty not reset")
	}
	if !PersistentStatusToast("Restore request failed: access denied") || PersistentStatusToast("Screenshot copied") {
		t.Fatal("recovery classification")
	}
}
func TestToastDismissDoesNotClosePanel(t *testing.T) {
	s := New(t.TempDir())
	s.Panel = "Quick"
	s.Status = "Saved"
	s.Act("toast:dismiss")
	if s.Panel != "Quick" || s.Status != "" {
		t.Fatal("dismiss changed panel", s.Panel, s.Status)
	}
}
