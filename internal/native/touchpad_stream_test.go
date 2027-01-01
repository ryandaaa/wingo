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
