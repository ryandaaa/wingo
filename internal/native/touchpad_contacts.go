package native

import (
	"errors"
	"math"

	"github.com/ryandaaa/wingo/internal/model"
)

const maxTouchpadContacts = 16

type touchpadAxis struct {
	Min, Max  uint32
	MMPerUnit float64
}

// Follow HID length units and signed nibble exponent, refusing descriptors
// that omit physical size instead of guessing a pad width.
func physicalTouchpadAxis(lmin, lmax, pmin, pmax int32, units, exp uint32) (touchpadAxis, bool) {
	if lmin < 0 || lmax <= lmin || pmax <= pmin {
		return touchpadAxis{}, false
	}
	var mm float64
	switch units {
	case 0x11:
		mm = 10 // SI linear centimetres
	case 0x13:
		mm = 25.4 // English linear inches
	default:
		return touchpadAxis{}, false
	}
	power := int(exp & 0xf)
	if power >= 8 {
		power -= 16
	}
	span := float64(int64(pmax)-int64(pmin)) * math.Pow10(power) * mm
	scale := span / float64(int64(lmax)-int64(lmin))
	if span < 1 || span > 1000 || scale <= 0 || math.IsNaN(scale) || math.IsInf(scale, 0) {
		return touchpadAxis{}, false
	}
	return touchpadAxis{uint32(lmin), uint32(lmax), scale}, true
}

func (a touchpadAxis) position(raw uint32) (float64, bool) {
	if raw < a.Min || raw > a.Max || a.MMPerUnit <= 0 {
		return 0, false
	}
	v := float64(raw-a.Min) * a.MMPerUnit
	return v, !math.IsNaN(v) && !math.IsInf(v, 0) && v <= 1000
}

type touchpadSlot struct {
	Contact        model.TouchpadContact
	Tip, Confident bool
}

// One assembler per verified device. Hybrid reports declare total contacts
// in the first report; subsequent fragments have count zero and the same
// scan time. Never infer a fingertip release from incomplete/lost reports.
type touchpadFrameAssembler struct {
	expect, seen, active int
	scan                 uint32
	ids                  [maxTouchpadContacts]uint32
	contacts             [maxTouchpadContacts]model.TouchpadContact
}

func (a *touchpadFrameAssembler) reset() { *a = touchpadFrameAssembler{} }

func (a *touchpadFrameAssembler) begin(count int, scan uint32, slots int) (int, error) {
	bad := func() (int, error) { a.reset(); return 0, errors.New("incomplete or invalid touchpad frame") }
	if count < 0 || count > maxTouchpadContacts || slots < 1 || slots > maxTouchpadContacts {
		return bad()
	}
	if count > 0 {
		if a.expect != 0 {
			return bad()
		} // lost previous fragment, not a release
		a.expect, a.scan = count, scan
	} else if a.expect == 0 || scan != a.scan {
		return bad()
	}
	if a.seen >= a.expect {
		return bad()
	}
	return min(slots, a.expect-a.seen), nil
}
func (a *touchpadFrameAssembler) append(slots []touchpadSlot) ([]model.TouchpadContact, bool, error) {
	bad := func() ([]model.TouchpadContact, bool, error) {
		a.reset()
		return nil, false, errors.New("invalid touchpad contact frame")
	}
	if a.expect == 0 || len(slots) == 0 || len(slots) > a.expect-a.seen {
		return bad()
	}
	for _, s := range slots {
		for i := 0; i < a.seen; i++ {
			if a.ids[i] == s.Contact.ID {
				return bad()
			}
		}
		a.ids[a.seen] = s.Contact.ID
		a.seen++
		if s.Tip {
			// A palm/non-confident contact makes the entire gesture
			// ambiguous; do not turn a palm plus two fingers into a swipe.
			if !s.Confident {
				return bad()
			}
			a.contacts[a.active] = s.Contact
			a.active++
		}
	}
	if a.seen != a.expect {
		return nil, false, nil
	}
	out := append([]model.TouchpadContact{}, a.contacts[:a.active]...)
	a.reset()
	return out, true, nil
}
