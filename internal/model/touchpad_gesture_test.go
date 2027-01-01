package model

import (
	"math"
	"reflect"
	"testing"
)

var gestureTestPlan = TouchpadGesturePlan{Three: [4]bool{true, true, true, true}, Four: [4]bool{true, false, true, false}}

func gestureFrame(n int, x, y float64) []TouchpadContact {
	pts := make([]TouchpadContact, n)
	for i := range pts {
		pts[i] = TouchpadContact{uint32(i + 1), x + 8*float64(i), y}
	}
	return pts
}
func gestureCollect(t *TouchpadGestureTracker, plan TouchpadGesturePlan, frames ...[]TouchpadContact) []TouchpadGesture {
	out := []TouchpadGesture{}
	for _, frame := range frames {
		if a := t.Frame(frame, plan); a != GestureNone {
			out = append(out, a)
		}
	}
	return out
}

func TestTouchpadDirectionsOnlyWithConfirmedPlan(t *testing.T) {
	for _, tc := range []struct {
		n    int
		x, y float64
		want []TouchpadGesture
	}{
		{3, 20, 40, []TouchpadGesture{GestureSwitchPrevious, GestureSwitchCommit}},
		{3, 60, 40, []TouchpadGesture{GestureSwitchNext, GestureSwitchCommit}},
		{3, 40, 20, []TouchpadGesture{GestureWorkspaceOverview}},
		{3, 40, 60, []TouchpadGesture{GestureShowDesktop}},
		{4, 20, 40, []TouchpadGesture{GestureWorkspacePrevious}},
		{4, 60, 40, []TouchpadGesture{GestureWorkspaceNext}},
		{4, 40, 20, []TouchpadGesture{}},
		{2, 60, 40, []TouchpadGesture{}},
	} {
		var tr TouchpadGestureTracker
		got := gestureCollect(&tr, gestureTestPlan, gestureFrame(tc.n, 40, 40), gestureFrame(tc.n, tc.x, tc.y), gestureFrame(tc.n, tc.x, tc.y), nil)
		if !reflect.DeepEqual(got, tc.want) {
			t.Fatal(tc, got)
		}
		var disabled TouchpadGestureTracker
		if x := gestureCollect(&disabled, TouchpadGesturePlan{}, gestureFrame(tc.n, 40, 40), gestureFrame(tc.n, tc.x, tc.y), nil); len(x) != 0 {
			t.Fatal("disabled plan emitted", x)
		}
	}
}
func TestTouchpadSwitcherStepsAndCancellation(t *testing.T) {
	var tr TouchpadGestureTracker
	got := gestureCollect(&tr, gestureTestPlan, gestureFrame(3, 40, 40), gestureFrame(3, 55, 40), gestureFrame(3, 75, 40), gestureFrame(2, 75, 40), nil)
	if !reflect.DeepEqual(got, []TouchpadGesture{GestureSwitchNext, GestureSwitchStepNext, GestureSwitchCommit}) {
		t.Fatal(got)
	}
	got = gestureCollect(&tr, gestureTestPlan, gestureFrame(3, 40, 40), gestureFrame(3, 55, 40), gestureFrame(4, 55, 40), gestureFrame(3, 20, 40), nil)
	if !reflect.DeepEqual(got, []TouchpadGesture{GestureSwitchNext, GestureSwitchCancel}) {
		t.Fatal(got)
	}
	got = gestureCollect(&tr, gestureTestPlan, gestureFrame(3, 40, 40), gestureFrame(4, 40, 40), gestureFrame(4, 60, 40), nil)
	if !reflect.DeepEqual(got, []TouchpadGesture{GestureWorkspaceNext}) {
		t.Fatal(got)
	}
}
func TestTouchpadRejectsUnstableContactsAndDiagonal(t *testing.T) {
	var tr TouchpadGestureTracker
	changed := gestureFrame(3, 60, 40)
	changed[2].ID = 99
	got := gestureCollect(&tr, gestureTestPlan, gestureFrame(3, 40, 40), changed, gestureFrame(3, 60, 40), nil)
	if len(got) != 0 {
		t.Fatal("changed IDs emitted", got)
	}
	bad := gestureFrame(3, 60, 40)
	bad[0].X = math.NaN()
	got = gestureCollect(&tr, gestureTestPlan, gestureFrame(3, 40, 40), bad, gestureFrame(3, 60, 40), nil)
	if len(got) != 0 {
		t.Fatal("invalid contact emitted", got)
	}
	got = gestureCollect(&tr, gestureTestPlan, gestureFrame(3, 40, 40), gestureFrame(3, 55, 55), gestureFrame(3, 70, 70), nil)
	if len(got) != 0 {
		t.Fatal("diagonal emitted", got)
	}
	tr.Frame(gestureFrame(3, 40, 40), gestureTestPlan)
	if tr.Frame(gestureFrame(3, 55, 40), gestureTestPlan) != GestureSwitchNext {
		t.Fatal("switch not started")
	}
	if tr.Frame(nil, TouchpadGesturePlan{}) != GestureSwitchCancel {
		t.Fatal("changed plan committed")
	}
	if tr.Frame(nil, TouchpadGesturePlan{}) != GestureNone {
		t.Fatal("second release committed")
	}
}
