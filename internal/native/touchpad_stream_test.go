package native

import (
	"testing"
	"time"

	"github.com/ryandaaa/wingo/internal/model"
)

func streamContacts(x float64) []model.TouchpadContact {
	return []model.TouchpadContact{{ID: 1, X: x, Y: 40}, {ID: 2, X: x + 10, Y: 40}, {ID: 3, X: x + 20, Y: 40}}
}
func TestTouchpadStreamRequiresConfirmedSessionAndRelease(t *testing.T) {
	plan := model.TouchpadGesturePlan{Three: [4]bool{true, true, true, true}}
	if newTouchpadStream(plan, false) != nil || newTouchpadStream(model.TouchpadGesturePlan{}, true) != nil {
		t.Fatal("unconfirmed enabled")
	}
	s := newTouchpadStream(plan, true)
	now := time.Unix(100, 0)
	s.deviceChange(42)
	if a := s.complete(42, streamContacts(40), now); a != model.GestureNone {
		t.Fatal(a)
	}
	if a := s.complete(42, streamContacts(60), now); a != model.GestureNone {
		t.Fatal("gesture before release", a)
	}
	s.complete(42, nil, now)
	s.complete(42, streamContacts(40), now)
	if a := s.complete(42, streamContacts(60), now); a != model.GestureSwitchNext {
		t.Fatal(a)
	}
	if a := s.complete(99, nil, now); a != model.GestureNone {
		t.Fatal("other device committed", a)
	}
	if a := s.deviceChange(99); a != model.GestureSwitchCancel {
		t.Fatal("device change must cancel", a)
	}
	if a := s.complete(99, nil, now); a != model.GestureNone {
		t.Fatal(a)
	}
	s.complete(99, streamContacts(40), now)
	if a := s.complete(99, streamContacts(60), now); a != model.GestureSwitchNext {
		t.Fatal(a)
	}
	if a := s.expire(now.Add(time.Second)); a != model.GestureSwitchCancel {
		t.Fatal("timeout committed or did not cancel", a)
	}
	if a := s.complete(99, nil, now.Add(time.Second)); a != model.GestureNone {
		t.Fatal("timeout release committed", a)
	}
	if s.close() != model.GestureNone || s.enabled {
		t.Fatal("close failed")
	}
}

func TestTouchpadVerifiedIdleDoesNotConsumeNextSwipe(t *testing.T) {
	plan := model.TouchpadGesturePlan{Three: [4]bool{true, true, true, true}}
	s := newTouchpadStream(plan, true)
	t0 := time.Unix(1000, 0)
	s.deviceChange(42)
	s.complete(42, nil, t0)
	// A verified release never becomes an ambiguous timeout just because
	// the user has not touched the pad for a while.
	t1 := t0.Add(time.Minute)
	if got := s.expire(t1); got != model.GestureNone || s.awaitRelease || !s.last.IsZero() {
		t.Fatal("idle reblocked", got, s.awaitRelease, s.last)
	}
	s.complete(42, streamContacts(60), t1)
	if got := s.complete(42, streamContacts(40), t1.Add(20*time.Millisecond)); got != model.GestureSwitchPrevious {
		t.Fatal("first left swipe lost", got)
	}
	if got := s.complete(42, nil, t1.Add(40*time.Millisecond)); got != model.GestureSwitchCommit {
		t.Fatal("verified release did not commit", got)
	}
	t2 := t1.Add(10 * time.Second)
	if got := s.expire(t2); got != model.GestureNone || s.awaitRelease {
		t.Fatal("post-switch idle reblocked", got)
	}
	initial := streamContacts(40)
	moved := streamContacts(40)
	for i := range moved {
		moved[i].Y += 25
	}
	s.complete(42, initial, t2)
	if got := s.complete(42, moved, t2.Add(20*time.Millisecond)); got != model.GestureShowDesktop {
		t.Fatal("first downward swipe lost", got)
	}
	s.complete(42, nil, t2.Add(40*time.Millisecond))
	if got := s.expire(t2.Add(time.Minute)); got != model.GestureNone || s.awaitRelease {
		t.Fatal("desktop idle reblocked", got)
	}
	// Still no fabricated release when contacts are down.
	t3 := t2.Add(2 * time.Minute)
	s.complete(42, streamContacts(40), t3)
	if got := s.complete(42, streamContacts(60), t3.Add(time.Millisecond)); got != model.GestureSwitchNext {
		t.Fatal(got)
	}
	if got := s.expire(t3.Add(time.Second)); got != model.GestureSwitchCancel || !s.awaitRelease {
		t.Fatal("missing release must cancel", got)
	}
}
