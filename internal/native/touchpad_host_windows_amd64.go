//go:build windows && amd64

package native

import (
	"errors"
	"time"

	"github.com/ryandaaa/wingo/internal/model"
)

// Dormant native session adapter. It deliberately does not register for raw
// input, change Windows settings or dispatch actions. A future opt-in shell
// session needs an independently verified reversible takeover before creating
// or connecting it to WM_INPUT and device-removal messages.
type nativeTouchpadSession struct {
	stream         *touchpadStream
	layout         touchpadReportLayout
	assembler      touchpadFrameAssembler
	rejectedDevice uint64
}

func newNativeTouchpadSession(plan model.TouchpadGesturePlan, confirmed bool) (*nativeTouchpadSession, error) {
	s := newTouchpadStream(plan, confirmed)
	if s == nil {
		return nil, errors.New("touchpad gesture plan not confirmed")
	}
	return &nativeTouchpadSession{stream: s}, nil
}
func appendTouchpadAction(out []model.TouchpadGesture, a model.TouchpadGesture) []model.TouchpadGesture {
	if a == model.GestureNone {
		return out
	}
	return append(out, a)
}
func (s *nativeTouchpadSession) invalid(out []model.TouchpadGesture, err error) ([]model.TouchpadGesture, error) {
	s.assembler.reset()
	out = appendTouchpadAction(out, s.stream.cancel())
	return out, err
}
func (s *nativeTouchpadSession) acceptRaw(raw uintptr, now time.Time) ([]model.TouchpadGesture, error) {
	if s == nil || s.stream == nil || !s.stream.enabled {
		return nil, errors.New("touchpad session inactive")
	}
	p, err := readTouchpadRawPacket(raw)
	if err != nil {
		return s.invalid(nil, err)
	}
	var out []model.TouchpadGesture
	if p.Device == s.rejectedDevice {
		return s.invalid(nil, errors.New("touchpad descriptor unavailable this session"))
	}
	if s.layout.Device != p.Device {
		// Do not mix coordinates from multiple devices. The prior picker
		// is canceled and the new device must report a complete lift.
		out = appendTouchpadAction(out, s.stream.deviceChange(0))
		s.assembler.reset()
		s.layout = touchpadReportLayout{}
		verified, err := readPrecisionTouchpadLayout(p.Device)
		if err != nil {
			s.rejectedDevice = p.Device
			return s.invalid(out, err)
		}
		decoded, err := buildTouchpadReportLayout(verified)
		if err != nil {
			s.rejectedDevice = p.Device
			return s.invalid(out, err)
		}
		s.rejectedDevice = 0
		s.layout = decoded
		out = appendTouchpadAction(out, s.stream.deviceChange(p.Device))
	}
	if p.ReportSize != int(s.layout.ReportBytes) {
		return s.invalid(out, errors.New("touchpad report size changed"))
	}
	for i := 0; i < p.Count; i++ {
		c, done, err := s.layout.decode(p.Report(i), &s.assembler)
		if err != nil {
			return s.invalid(out, err)
		}
		if done {
			out = appendTouchpadAction(out, s.stream.complete(p.Device, c, now))
		}
	}
	return out, nil
}
func (s *nativeTouchpadSession) deviceRemoved(device uint64) model.TouchpadGesture {
	if s == nil || s.stream == nil {
		return model.GestureNone
	}
	if s.rejectedDevice == device {
		s.rejectedDevice = 0
	}
	if s.layout.Device != device {
		return model.GestureNone
	}
	s.layout = touchpadReportLayout{}
	s.assembler.reset()
	return s.stream.deviceChange(0)
}
func (s *nativeTouchpadSession) expire(now time.Time) model.TouchpadGesture {
	if s == nil || s.stream == nil {
		return model.GestureNone
	}
	a := s.stream.expire(now)
	if s.stream.awaitRelease {
		s.assembler.reset()
	}
	return a
}
func (s *nativeTouchpadSession) close() model.TouchpadGesture {
	if s == nil || s.stream == nil {
		return model.GestureNone
	}
	a := s.stream.close()
	*s = nativeTouchpadSession{}
	return a
}
