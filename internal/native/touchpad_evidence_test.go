package native

import (
	"github.com/ryandaaa/wingo/internal/model"
	"testing"
)

func TestTouchpadPreflightEvidence(t *testing.T) {
	var e touchpadEvidence
	add := func(device uint64, valid bool, actions ...model.TouchpadGesture) {
		e.observe(device, actions, valid)
	}
	add(7, true, model.GestureSwitchPrevious, model.GestureSwitchCancel, model.GestureSwitchNext, model.GestureSwitchCommit, model.GestureWorkspaceOverview, model.GestureShowDesktop)
	if e.ready() {
		t.Fatal("canceled left gesture satisfied preflight")
	}
	add(7, true, model.GestureSwitchPrevious)
	if e.ready() {
		t.Fatal("horizontal gesture did not release")
	}
	add(7, false, model.GestureSwitchCommit)
	if e.ready() {
		t.Fatal("invalid packet committed gesture")
	}
	add(7, true, model.GestureSwitchPrevious, model.GestureSwitchCommit)
	if !e.ready() {
		t.Fatal("verified complete evidence rejected")
	}
	add(8, true, model.GestureWorkspaceOverview)
	if e.ready() {
		t.Fatal("evidence combined different devices")
	}
	add(0, true, model.GestureSwitchPrevious, model.GestureSwitchCommit, model.GestureSwitchNext, model.GestureSwitchCommit, model.GestureWorkspaceOverview, model.GestureShowDesktop)
	if e.ready() {
		t.Fatal("unverified device accepted")
	}
}
