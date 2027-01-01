package model

import "testing"

func TestTouchpadDispatch(t *testing.T) {
	p := TouchpadGesturePlan{Three: [4]bool{true, true, true, true}, Four: [4]bool{true, false, true, false}}
	var d TouchpadDispatch
	step := func(g TouchpadGesture, active, picker bool, want TouchpadShellAction) {
		t.Helper()
		if got := d.Apply(g, p, active, picker); got != want {
			t.Fatalf("gesture %v active %v picker %v: got %v want %v", g, active, picker, got, want)
		}
	}
	step(GestureSwitchPrevious, true, false, TouchpadActionPrevious)
	step(GestureSwitchStepNext, true, true, TouchpadActionNext)
	step(GestureSwitchCommit, true, true, TouchpadActionCommit)
	step(GestureSwitchCommit, true, true, TouchpadActionNone)
	step(GestureSwitchNext, true, true, TouchpadActionNone) // keyboard owns picker
	step(GestureSwitchStepPrevious, true, true, TouchpadActionNone)
	step(GestureSwitchCommit, true, true, TouchpadActionNone)
	step(GestureSwitchCancel, true, true, TouchpadActionNone)
	step(GestureSwitchNext, true, false, TouchpadActionNext)
	step(GestureSwitchCommit, false, true, TouchpadActionCancel) // revoked before release
	step(GestureSwitchCommit, true, true, TouchpadActionNone)
	step(GestureSwitchPrevious, true, false, TouchpadActionPrevious)
	if d.Interrupt() != TouchpadActionCancel || d.Interrupt() != TouchpadActionNone {
		t.Fatal("interrupt must cancel gesture owner once")
	}
	step(GestureSwitchCommit, true, true, TouchpadActionNone)
	step(GestureSwitchNext, true, false, TouchpadActionNext)
	step(GestureSwitchStepPrevious, true, false, TouchpadActionNone) // picker failed/closed
	step(GestureSwitchCommit, true, true, TouchpadActionNone)
	step(GestureWorkspaceOverview, true, false, TouchpadActionOverview)
	step(GestureShowDesktop, true, false, TouchpadActionDesktop)
	step(GestureWorkspaceOverview, true, true, TouchpadActionNone)
	step(GestureShowDesktop, false, false, TouchpadActionNone)
	step(GestureWorkspacePrevious, true, false, TouchpadActionNone)
	step(GestureWorkspaceNext, true, false, TouchpadActionNone)
}

func TestTouchpadDispatchRefusesUnleasedDirections(t *testing.T) {
	var d TouchpadDispatch
	for g := GestureSwitchPrevious; g <= GestureWorkspaceNext; g++ {
		if got := d.Apply(g, TouchpadGesturePlan{}, true, false); got != TouchpadActionNone {
			t.Fatalf("unleased gesture %v produced %v", g, got)
		}
	}
	p := TouchpadGesturePlan{Three: [4]bool{true, false, false, false}}
	if d.Apply(GestureSwitchPrevious, p, true, false) != TouchpadActionNone {
		t.Fatal("partial plan must not open picker")
	}
	full := TouchpadGesturePlan{Three: [4]bool{true, true, true, true}}
	if d.Apply(GestureSwitchPrevious, full, true, false) != TouchpadActionPrevious || d.Apply(GestureSwitchCommit, p, true, true) != TouchpadActionCancel {
		t.Fatal("changed lease must cancel, not commit")
	}
}
