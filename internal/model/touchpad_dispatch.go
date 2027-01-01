package model

// TouchpadDispatch routes already verified gestures to the shell. The plan
// reflects directions actually taken over by the recovery guardian, not raw
// hardware capability. It never owns a switcher already opened by the keyboard
// or another UI interaction.
type TouchpadDispatch struct {
	owned bool
}

type TouchpadShellAction uint8

const (
	TouchpadActionNone TouchpadShellAction = iota
	TouchpadActionPrevious
	TouchpadActionNext
	TouchpadActionCommit
	TouchpadActionCancel
	TouchpadActionOverview
	TouchpadActionDesktop
)

// Interrupt drops ownership before another input source handles the UI. A
// caller may close the gesture-owned picker but must not commit its selection.
func (d *TouchpadDispatch) Interrupt() TouchpadShellAction {
	if d.owned {
		d.owned = false
		return TouchpadActionCancel
	}
	return TouchpadActionNone
}

// Apply accepts only gestures covered by the currently verified lease. A
// revoked lease or unavailable host cancels its own picker; it never switches
// an application after losing permission. Four-finger actions intentionally
// remain disabled until their Windows settings/desktop switching are verified.
func (d *TouchpadDispatch) Apply(g TouchpadGesture, plan TouchpadGesturePlan, active, pickerOpen bool) TouchpadShellAction {
	if !active || plan.Three != ([4]bool{true, true, true, true}) {
		return d.Interrupt()
	}
	if d.owned && !pickerOpen {
		d.owned = false
	}
	switch g {
	case GestureSwitchPrevious, GestureSwitchNext:
		if pickerOpen || d.owned {
			return TouchpadActionNone
		}
		if g == GestureSwitchPrevious && plan.Three[0] {
			d.owned = true
			return TouchpadActionPrevious
		}
		if g == GestureSwitchNext && plan.Three[2] {
			d.owned = true
			return TouchpadActionNext
		}
	case GestureSwitchStepPrevious, GestureSwitchStepNext:
		if d.owned && pickerOpen {
			if g == GestureSwitchStepPrevious && plan.Three[0] {
				return TouchpadActionPrevious
			}
			if g == GestureSwitchStepNext && plan.Three[2] {
				return TouchpadActionNext
			}
		}
	case GestureSwitchCommit:
		if d.owned && pickerOpen {
			d.owned = false
			return TouchpadActionCommit
		}
	case GestureSwitchCancel:
		return d.Interrupt()
	case GestureWorkspaceOverview:
		if !pickerOpen && plan.Three[1] {
			return TouchpadActionOverview
		}
	case GestureShowDesktop:
		if !pickerOpen && plan.Three[3] {
			return TouchpadActionDesktop
		}
	}
	return TouchpadActionNone
}
