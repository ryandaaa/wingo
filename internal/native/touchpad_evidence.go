package native

import "github.com/ryandaaa/wingo/internal/model"

// A preflight must observe all four three-finger directions from one verified
// device, including a real release after both horizontal directions. Per-device
// identity is ephemeral; it is never exposed in diagnostic output. A canceled
// horizontal swipe cannot satisfy the prerequisite.
type touchpadEvidence struct {
	device                uint64
	left, right, up, down bool
	pending               model.TouchpadGesture
}

func (e *touchpadEvidence) observe(device uint64, actions []model.TouchpadGesture, valid bool) {
	if device != e.device {
		*e = touchpadEvidence{device: device}
	}
	if !valid || device == 0 {
		e.pending = model.GestureNone
		return
	}
	for _, g := range actions {
		switch g {
		case model.GestureSwitchPrevious, model.GestureSwitchNext:
			e.pending = g
		case model.GestureSwitchCancel:
			e.pending = model.GestureNone
		case model.GestureSwitchCommit:
			if e.pending == model.GestureSwitchPrevious {
				e.left = true
			} else if e.pending == model.GestureSwitchNext {
				e.right = true
			}
			e.pending = model.GestureNone
		case model.GestureWorkspaceOverview:
			e.up = true
		case model.GestureShowDesktop:
			e.down = true
		}
	}
}
func (e touchpadEvidence) ready() bool {
	return e.device != 0 && e.left && e.right && e.up && e.down && e.pending == model.GestureNone
}
