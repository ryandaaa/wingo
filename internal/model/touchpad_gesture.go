package model

import "math"

// GestureDirections are ordered left, up, right, down. A zero plan is
// intentionally disabled. The native host must supply only directions for
// which Windows takeover was explicitly approved and verified.
type TouchpadGesturePlan struct {
	Three [4]bool
	Four  [4]bool
}

type TouchpadContact struct {
	ID   uint32
	X, Y float64 // physical millimetres; Y increases downwards
}

type TouchpadGesture uint8

const (
	GestureNone TouchpadGesture = iota
	GestureSwitchPrevious
	GestureSwitchNext
	GestureSwitchStepPrevious
	GestureSwitchStepNext
	GestureSwitchCommit
	GestureSwitchCancel
	GestureWorkspaceOverview
	GestureShowDesktop
	GestureWorkspacePrevious
	GestureWorkspaceNext
)

const (
	gestureIdle uint8 = iota
	gestureArmed
	gestureSwitching
	gestureBlocked
)

// TouchpadGestureTracker is a pure state machine, not a device reader.
// No HID capture, keyboard injection, registry writes or shell actions occur
// here. A caller must authenticate the device/report stream and enable only
// its independently confirmed, session-owned directions.
type TouchpadGestureTracker struct {
	stage uint8
	count int
	ids   [4]uint32
	x, y  float64
	plan  TouchpadGesturePlan
}

func gestureCentroid(pts []TouchpadContact) (x, y float64, ids [4]uint32, ok bool) {
	if len(pts) < 3 || len(pts) > 4 {
		return
	}
	for i, p := range pts {
		if math.IsNaN(p.X) || math.IsNaN(p.Y) || math.IsInf(p.X, 0) || math.IsInf(p.Y, 0) || p.X < 0 || p.X > 1000 || p.Y < 0 || p.Y > 1000 {
			return x, y, ids, false
		}
		for j := 0; j < i; j++ {
			if ids[j] == p.ID {
				return x, y, ids, false
			}
		}
		ids[i] = p.ID
		x += p.X
		y += p.Y
	}
	return x / float64(len(pts)), y / float64(len(pts)), ids, true
}

func gestureSameIDs(a, b [4]uint32, n int) bool {
	for i := 0; i < n; i++ {
		found := false
		for j := 0; j < n; j++ {
			if a[i] == b[j] {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

// Cancel never commits a selection. A dropped/malformed report, device
// disconnect, setting change or unavailable host must use this path rather
// than fabricating a release. The tracker stays blocked until all fingers lift.
func (t *TouchpadGestureTracker) Cancel() TouchpadGesture {
	wasSwitch := t.stage == gestureSwitching
	t.stage = gestureBlocked
	if wasSwitch {
		return GestureSwitchCancel
	}
	return GestureNone
}

func (t *TouchpadGestureTracker) Frame(pts []TouchpadContact, plan TouchpadGesturePlan) TouchpadGesture {
	n := len(pts)
	if t.stage != gestureIdle && t.stage != gestureBlocked && t.plan != plan {
		return t.Cancel()
	}
	if n == 0 {
		wasSwitch := t.stage == gestureSwitching
		*t = TouchpadGestureTracker{}
		if wasSwitch {
			return GestureSwitchCommit
		}
		return GestureNone
	}
	if t.stage == gestureBlocked {
		return GestureNone
	}
	if n > 4 {
		return t.Cancel()
	}
	if t.stage == gestureIdle && n < 3 {
		return GestureNone // ordinary pointing or two-finger scrolling
	}
	if n < 3 {
		// Natural lift can occur one finger at a time. Do not step/commit
		// until the verified final zero-contact report.
		if t.stage == gestureSwitching {
			for _, p := range pts {
				known := false
				for i := 0; i < t.count; i++ {
					if t.ids[i] == p.ID {
						known = true
						break
					}
				}
				if !known {
					return t.Cancel()
				}
			}
			return GestureNone
		}
		return t.Cancel()
	}
	x, y, ids, ok := gestureCentroid(pts)
	if !ok {
		return t.Cancel()
	}
	if t.stage == gestureArmed && t.count == 3 && n == 4 {
		for i := 0; i < t.count; i++ {
			found := false
			for j := 0; j < n; j++ {
				if t.ids[i] == ids[j] {
					found = true
					break
				}
			}
			if !found {
				return t.Cancel()
			}
		}
	}
	if t.stage == gestureIdle || (t.stage == gestureArmed && t.count == 3 && n == 4) {
		// Fingers may land staggered. A fourth before direction lock
		// starts a fresh four-contact centroid; after lock it cannot.
		t.stage, t.count, t.ids, t.x, t.y, t.plan = gestureArmed, n, ids, x, y, plan
		return GestureNone
	}
	if n != t.count || !gestureSameIDs(t.ids, ids, n) {
		return t.Cancel()
	}
	dx, dy := x-t.x, y-t.y
	ax, ay := math.Abs(dx), math.Abs(dy)
	if t.stage == gestureSwitching {
		if ax >= 15 && ax >= ay*1.2 {
			if dx < 0 {
				t.x -= 15
				t.y = y
				return GestureSwitchStepPrevious
			}
			t.x += 15
			t.y = y
			return GestureSwitchStepNext
		}
		return GestureNone
	}
	if math.Max(ax, ay) < 10 {
		return GestureNone
	}
	dir := -1
	if ax >= ay*1.2 {
		dir = 2
		if dx < 0 {
			dir = 0
		}
	} else if ay >= ax*1.2 {
		dir = 3
		if dy < 0 {
			dir = 1
		}
	}
	if dir < 0 {
		if math.Max(ax, ay) > 25 {
			return t.Cancel()
		}
		return GestureNone
	}
	t.stage = gestureBlocked // one shot, except the app picker
	if n == 4 {
		if !plan.Four[dir] {
			return GestureNone
		}
		if dir == 0 {
			return GestureWorkspacePrevious
		}
		if dir == 2 {
			return GestureWorkspaceNext
		}
		return GestureNone
	}
	if !plan.Three[dir] {
		return GestureNone
	}
	switch dir {
	case 0, 2:
		t.stage, t.x, t.y = gestureSwitching, x, y
		if dir == 0 {
			return GestureSwitchPrevious
		}
		return GestureSwitchNext
	case 1:
		return GestureWorkspaceOverview
	case 3:
		return GestureShowDesktop
	}
	return GestureNone
}
