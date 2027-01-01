package native

import (
	"time"

	"github.com/ryandaaa/wingo/internal/model"
)

// A stream only exists for a separately confirmed gesture plan. New devices
// must report a complete release before they can trigger anything. Physical
// report loss, device removal and timeouts cancel rather than commit.
type touchpadStream struct {
	plan                  model.TouchpadGesturePlan
	tracker               model.TouchpadGestureTracker
	device                uint64
	enabled, awaitRelease bool
	last                  time.Time
}

func newTouchpadStream(plan model.TouchpadGesturePlan, confirmed bool) *touchpadStream {
	if !confirmed || plan == (model.TouchpadGesturePlan{}) {
		return nil
	}
	return &touchpadStream{plan: plan, enabled: true, awaitRelease: true}
}
func (s *touchpadStream) cancel() model.TouchpadGesture {
	if s == nil || !s.enabled {
		return model.GestureNone
	}
	s.awaitRelease = true
	s.last = time.Time{}
	return s.tracker.Cancel()
}
func (s *touchpadStream) deviceChange(device uint64) model.TouchpadGesture {
	if s == nil || !s.enabled {
		return model.GestureNone
	}
	if device == s.device {
		return model.GestureNone
	}
	a := s.cancel()
	s.device = device
	s.tracker = model.TouchpadGestureTracker{}
	return a
}
func (s *touchpadStream) complete(device uint64, pts []model.TouchpadContact, now time.Time) model.TouchpadGesture {
	if s == nil || !s.enabled || device == 0 || device != s.device || now.IsZero() {
		return model.GestureNone
	}
	// Silence is only ambiguous while contacts are still down. Once a
	// complete zero-contact frame has actually arrived, the stream is
	// safely idle and remains armed. Running the timeout on that frame
	// would re-block the *next* swipe after every 500 ms pause.
	if len(pts) == 0 {
		s.last = time.Time{}
	} else {
		s.last = now
	}
	if s.awaitRelease {
		if len(pts) == 0 {
			s.awaitRelease = false
			s.tracker = model.TouchpadGestureTracker{}
		}
		return model.GestureNone
	}
	return s.tracker.Frame(pts, s.plan)
}
func (s *touchpadStream) expire(now time.Time) model.TouchpadGesture {
	if s == nil || !s.enabled || s.last.IsZero() || now.Sub(s.last) < 500*time.Millisecond {
		return model.GestureNone
	}
	return s.cancel()
}
func (s *touchpadStream) close() model.TouchpadGesture {
	if s == nil {
		return model.GestureNone
	}
	a := s.cancel()
	*s = touchpadStream{}
	return a
}
