package model

import (
	"encoding/binary"
	"errors"
	"fmt"
)

// Fixed scope: three-finger set, Left, Up, Right, Down. Never includes
// two-finger settings, four-finger settings, taps, services or Winlogon.
type TouchpadDWORD struct {
	Present bool
	Value   uint32
}
type TouchpadThreeSettings [5]TouchpadDWORD

const TouchpadThreeBackupSize = 33

func ThreeGestureDisabledSettings() TouchpadThreeSettings {
	return TouchpadThreeSettings{{true, 0xffff}, {true, 0}, {true, 0}, {true, 0}, {true, 0}}
}

type TouchpadThreeStore interface {
	ReadValue(index int) (TouchpadDWORD, error)
	WriteValue(index int, value TouchpadDWORD) error
	FlushValues() error
	Backup() (TouchpadThreeSettings, bool, error)
	SaveBackup(TouchpadThreeSettings) error // exact, durable, refuses overwrite
	ClearBackup() error
}

func ReadTouchpadThreeSettings(s TouchpadThreeStore) (TouchpadThreeSettings, error) {
	var v TouchpadThreeSettings
	for i := range v {
		var err error
		v[i], err = s.ReadValue(i)
		if err != nil {
			return v, err
		}
		if !v[i].Present && v[i].Value != 0 {
			return v, errors.New("invalid absent gesture value")
		}
	}
	return v, nil
}
func EncodeTouchpadThreeBackup(v TouchpadThreeSettings) []byte {
	b := make([]byte, TouchpadThreeBackupSize)
	copy(b, "WGTP3-01")
	for i, x := range v {
		p := 8 + 5*i
		if x.Present {
			b[p] = 1
			binary.LittleEndian.PutUint32(b[p+1:p+5], x.Value)
		}
	}
	return b
}
func DecodeTouchpadThreeBackup(b []byte) (TouchpadThreeSettings, error) {
	var v TouchpadThreeSettings
	bad := func() (TouchpadThreeSettings, error) {
		return TouchpadThreeSettings{}, errors.New("invalid three-finger recovery record")
	}
	if len(b) != TouchpadThreeBackupSize || string(b[:8]) != "WGTP3-01" {
		return bad()
	}
	for i := range v {
		p := 8 + 5*i
		n := binary.LittleEndian.Uint32(b[p+1 : p+5])
		if b[p] > 1 || (b[p] == 0 && n != 0) {
			return bad()
		}
		v[i] = TouchpadDWORD{b[p] == 1, n}
	}
	return v, nil
}

// Begin under the per-user lease mutex. The caller must first verify the OS
// build/cache mapping, get explicit session consent, and capture the exact
// original values. A durable, verified backup precedes any change.
func BeginTouchpadThreeLease(s TouchpadThreeStore, expected TouchpadThreeSettings) error {
	if _, present, err := s.Backup(); err != nil {
		return err
	} else if present {
		return errors.New("pending gesture recovery; restore first")
	}
	old, err := ReadTouchpadThreeSettings(s)
	if err != nil {
		return err
	}
	if old != expected {
		return errors.New("gesture settings changed before takeover")
	}
	if err = s.SaveBackup(old); err != nil {
		return err
	}
	saved, present, err := s.Backup()
	if err != nil || !present || saved != old {
		return errors.New("gesture backup verification failed; no write attempted")
	}
	target := ThreeGestureDisabledSettings()
	fail := func(cause error) error {
		if outcome, _, e := restoreTouchpadThreeValues(s); e != nil {
			return fmt.Errorf("%v; gesture recovery pending: %w", cause, e)
		} else if outcome.ExternalMask != 0 {
			return fmt.Errorf("%v; external gesture changes preserved", cause)
		}
		return cause
	}
	// First write each custom direction, then switch to custom preset.
	// Every write checks the original value and reads it back.
	for _, i := range []int{1, 2, 3, 4, 0} {
		now, e := s.ReadValue(i)
		if e != nil {
			return fail(e)
		}
		if now != old[i] {
			return fail(errors.New("gesture setting changed during takeover"))
		}
		if now == target[i] {
			continue
		}
		if e = s.WriteValue(i, target[i]); e != nil {
			return fail(e)
		}
		if e = s.FlushValues(); e != nil {
			return fail(e)
		}
		if got, e := s.ReadValue(i); e != nil || got != target[i] {
			return fail(errors.New("gesture write did not verify"))
		}
	}
	if now, e := ReadTouchpadThreeSettings(s); e != nil || now != target {
		return fail(errors.New("gesture takeover did not verify"))
	}
	return nil
}

type TouchpadRestoreOutcome struct {
	HadBackup    bool
	ExternalMask uint8 // externally changed values retained, not silently overwritten
}

// Restore exact registry values without clearing the journal. Recovery accepts even an interrupted partial write. Values still exactly
// matching our temporary target are restored to their exact original
// presence/value. Changes made elsewhere are preserved. Failed verification
// retains the recovery record; no new lease may start.
func restoreTouchpadThreeValues(s TouchpadThreeStore) (TouchpadRestoreOutcome, TouchpadThreeSettings, error) {
	old, present, err := s.Backup()
	out := TouchpadRestoreOutcome{HadBackup: present}
	var expected TouchpadThreeSettings
	if err != nil || !present {
		return out, expected, err
	}
	target := ThreeGestureDisabledSettings()
	// Restore preset first; then the original custom values or absence.
	for _, i := range []int{0, 1, 2, 3, 4} {
		now, e := s.ReadValue(i)
		if e != nil {
			return out, expected, e
		}
		switch {
		case now == old[i]:
			expected[i] = old[i]
		case now == target[i]:
			if e = s.WriteValue(i, old[i]); e != nil {
				return out, expected, e
			}
			if e = s.FlushValues(); e != nil {
				return out, expected, e
			}
			expected[i] = old[i]
		default:
			out.ExternalMask |= 1 << uint(i)
			expected[i] = now
		}
		if got, e := s.ReadValue(i); e != nil || got != expected[i] {
			return out, expected, errors.New("gesture recovery value changed; backup retained")
		}
	}
	if got, e := ReadTouchpadThreeSettings(s); e != nil || got != expected {
		return out, expected, errors.New("gesture recovery verification failed; backup retained")
	}
	if err = s.FlushValues(); err != nil {
		return out, expected, err
	}
	return out, expected, nil
}

// RestoreTouchpadThreeLease completes recovery only after the caller has
// verified the matching live Windows cache. Keep the durable record if the
// Explorer session is missing, cache verification times out, or the registry
// changes during verification. A retry repeats the harmless restoration and
// re-verifies, even if all original DWORDs were already restored.
func RestoreTouchpadThreeLease(s TouchpadThreeStore, verifyCache func() error) (TouchpadRestoreOutcome, error) {
	out, expected, e := restoreTouchpadThreeValues(s)
	if e != nil || !out.HadBackup {
		return out, e
	}
	if verifyCache == nil {
		return out, errors.New("gesture cache verification missing; backup retained")
	}
	if e = verifyCache(); e != nil {
		return out, fmt.Errorf("gesture cache not verified; backup retained: %w", e)
	}
	if got, err := ReadTouchpadThreeSettings(s); err != nil || got != expected {
		return out, errors.New("gesture values changed during cache verification; backup retained")
	}
	return out, s.ClearBackup()
}

// RestoreTouchpadThreeRegistry performs the first recovery phase before
// Explorer relaunch. It intentionally keeps the journal until the second
// phase verifies the restored live Windows cache.
func RestoreTouchpadThreeRegistry(s TouchpadThreeStore) (TouchpadRestoreOutcome, error) {
	out, _, e := restoreTouchpadThreeValues(s)
	return out, e
}
