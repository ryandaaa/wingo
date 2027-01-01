package model

import (
	"encoding/binary"
	"errors"
	"strings"
	"unicode"
	"unicode/utf16"
)

// The full, platform-neutral, 32-bit-handle tray notification envelope.
// This is intentionally not a native NOTIFYICONDATA memory cast. Older/other
// envelope revisions are not supported by this parser.
const (
	TrayCopyDataKind uint64 = 1
	TrayWireSize            = 964
	trayWireMagic    uint32 = 0x34753423
	trayWireNIDSize  uint32 = 956

	TrayMaxEntries        = 256
	TrayMaxProcessEntries = 32
)

type TrayOperation uint32

const (
	TrayAdd        TrayOperation = 0
	TrayModify     TrayOperation = 1
	TrayDelete     TrayOperation = 2
	TraySetVersion TrayOperation = 4
)

const (
	TrayFlagMessage uint32 = 1 << iota
	TrayFlagIcon
	TrayFlagTip
	TrayFlagState
	TrayFlagInfo
	TrayFlagGUID
	TrayFlagRealtime
	TrayFlagShowTip
	trayKnownFlags  = 0xff
	trayStateHidden = 1
)

// A wire handle is opaque. A consumer must not dereference, copy, send to or
// otherwise use it until checked by its native boundary.
type TrayRequest struct {
	Operation                         TrayOperation
	Window, ID, Flags, Callback, Icon uint32
	State, StateMask, Version         uint32
	GUID                              [16]byte
	Tip                               string
}

var (
	ErrTrayEnvelope  = errors.New("invalid tray envelope")
	ErrTrayOperation = errors.New("unsupported tray operation")
	ErrTrayOwnership = errors.New("tray owner not verified")
	ErrTrayMissing   = errors.New("tray icon not registered")
	ErrTrayCapacity  = errors.New("tray icon limit reached")
)

// ParseTrayCopyData accepts only the canonical full wire envelope, never
// reads beyond it, and never interprets NIF_INFO as a notification.
func ParseTrayCopyData(kind uint64, wire []byte) (TrayRequest, error) {
	if kind != TrayCopyDataKind || len(wire) != TrayWireSize {
		return TrayRequest{}, ErrTrayEnvelope
	}
	u32 := func(offset int) uint32 { return binary.LittleEndian.Uint32(wire[offset : offset+4]) }
	if u32(0) != trayWireMagic || u32(8) != trayWireNIDSize {
		return TrayRequest{}, ErrTrayEnvelope
	}
	r := TrayRequest{Operation: TrayOperation(u32(4)), Window: u32(12), ID: u32(16), Flags: u32(20)}
	if r.Flags&^trayKnownFlags != 0 {
		return TrayRequest{}, ErrTrayEnvelope
	}
	switch r.Operation {
	case TrayAdd, TrayModify, TrayDelete, TraySetVersion:
	default:
		return TrayRequest{}, ErrTrayOperation
	}
	if r.Flags&TrayFlagGUID != 0 {
		copy(r.GUID[:], wire[944:960])
		if r.GUID == ([16]byte{}) {
			return TrayRequest{}, ErrTrayEnvelope
		}
	}
	if r.Window == 0 && (r.Operation == TrayAdd || r.GUID == ([16]byte{})) {
		return TrayRequest{}, ErrTrayEnvelope
	}
	switch r.Operation {
	case TrayAdd, TrayModify:
		if r.Flags&TrayFlagMessage != 0 {
			r.Callback = u32(24)
		}
		if r.Flags&TrayFlagIcon != 0 {
			r.Icon = u32(28)
		}
		if r.Flags&TrayFlagTip != 0 {
			r.Tip = trayPlainTip(wire[32:288])
		}
		if r.Flags&TrayFlagState != 0 {
			r.State, r.StateMask = u32(288), u32(292)
		}
	case TraySetVersion:
		r.Version = u32(808)
		// The tested callback formats are legacy, NOTIFYICON_VERSION (3)
		// and NOTIFYICON_VERSION_4 (4).
		if r.Version != 0 && r.Version != 3 && r.Version != 4 {
			return TrayRequest{}, ErrTrayOperation
		}
	}
	return r, nil
}

func trayPlainTip(b []byte) string {
	var words [128]uint16
	n := 0
	for n < len(words) && n*2+1 < len(b) {
		v := binary.LittleEndian.Uint16(b[n*2 : n*2+2])
		if v == 0 {
			break
		}
		words[n] = v
		n++
	}
	var out strings.Builder
	for _, r := range utf16.Decode(words[:n]) {
		switch {
		case unicode.IsSpace(r):
			out.WriteByte(' ')
		case unicode.IsControl(r), unicode.Is(unicode.Cf, r), unicode.Is(unicode.Zl, r), unicode.Is(unicode.Zp, r):
			// No control or directional formatting in a shell tooltip.
		default:
			out.WriteRune(r)
		}
	}
	return strings.TrimSpace(out.String())
}

// TrayProcessToken represents independently verified process identity, not
// claims from WM_COPYDATA. Instance must distinguish a reused PID (for
// example using the process creation timestamp).
type TrayProcessToken struct {
	PID      uint32
	Instance uint64
}

// VerifiedTrayOwner is supplied by the trusted native boundary. It must
// authenticate the sender's process and its live ownership of Window. Merely
// looking up the PID of an untrusted message's HWND/wParam is NOT proof.
// A zero value is never accepted. GUID-only updates require this same proof
// for the registered callback window; GUID knowledge alone is not authority.
type VerifiedTrayOwner struct {
	Process TrayProcessToken
	Window  uint32
}

func (v VerifiedTrayOwner) valid() bool {
	return v.Process.PID != 0 && v.Process.Instance != 0 && v.Window != 0
}

type TrayEntry struct {
	Owner                   VerifiedTrayOwner
	ID                      uint32
	GUID                    [16]byte
	Callback, Icon, Version uint32
	Tip                     string
	Hidden, StandardTip     bool
}

// TrayRegistry is an in-memory bounded registry. Its zero value is usable;
// serialize all access on the model/host event loop. No native side effects.
type TrayRegistry struct {
	entries []TrayEntry
}

func (t *TrayRegistry) Snapshot() []TrayEntry {
	return append([]TrayEntry(nil), t.entries...)
}

// Prune removes entries whose verified process/window token is no longer
// live. The caller must independently check process instance and ownership;
// no untrusted wire data can itself mark an owner stale.
func (t *TrayRegistry) Prune(live func(VerifiedTrayOwner) bool) int {
	if live == nil {
		return 0
	}
	dst := t.entries[:0]
	for _, e := range t.entries {
		if live(e.Owner) {
			dst = append(dst, e)
		}
	}
	n := len(t.entries) - len(dst)
	clear(t.entries[len(dst):])
	t.entries = dst
	return n
}

// Apply validates a complete raw request and only then updates its registry.
// Returns whether the retained snapshot changed. Unknown modify/version fails;
// deleting a legitimately owned missing identity is an idempotent no-op.
func (t *TrayRegistry) Apply(kind uint64, wire []byte, owner VerifiedTrayOwner) (bool, error) {
	r, err := ParseTrayCopyData(kind, wire)
	if err != nil {
		return false, err
	}
	if !owner.valid() || (r.Window != 0 && r.Window != owner.Window) {
		return false, ErrTrayOwnership
	}
	pos := -1
	for i, e := range t.entries {
		if r.GUID != ([16]byte{}) {
			if e.GUID == r.GUID {
				pos = i
				break
			}
		} else if e.GUID == ([16]byte{}) && e.Owner.Window == r.Window && e.ID == r.ID {
			pos = i
			break
		}
	}
	if pos >= 0 {
		e := t.entries[pos]
		if e.Owner.Process != owner.Process || (r.Window == 0 && e.Owner.Window != owner.Window) {
			return false, ErrTrayOwnership
		}
	}
	if pos < 0 {
		switch r.Operation {
		case TrayModify, TraySetVersion:
			return false, ErrTrayMissing
		case TrayDelete:
			// A GUID-only identity cannot be authenticated if never registered.
			if r.Window == 0 {
				return false, ErrTrayMissing
			}
			return false, nil
		case TrayAdd:
			n := 0
			for _, e := range t.entries {
				if e.Owner.Process == owner.Process {
					n++
				}
			}
			if len(t.entries) >= TrayMaxEntries || n >= TrayMaxProcessEntries {
				return false, ErrTrayCapacity
			}
			e := TrayEntry{Owner: owner, ID: r.ID, GUID: r.GUID}
			applyTrayFields(&e, r)
			t.entries = append(t.entries, e)
			return true, nil
		}
	}
	switch r.Operation {
	case TrayDelete:
		copy(t.entries[pos:], t.entries[pos+1:])
		t.entries[len(t.entries)-1] = TrayEntry{}
		t.entries = t.entries[:len(t.entries)-1]
		return true, nil
	case TraySetVersion:
		old := t.entries[pos].Version
		t.entries[pos].Version = r.Version
		return old != r.Version, nil
	case TrayAdd, TrayModify:
		e := t.entries[pos]
		if r.Window != 0 {
			e.Owner, e.ID = owner, r.ID
		}
		// A fresh NIM_ADD starts from the legacy callback ABI.
		if r.Operation == TrayAdd {
			e.Version = 0
		}
		applyTrayFields(&e, r)
		changed := e != t.entries[pos]
		t.entries[pos] = e
		return changed, nil
	}
	return false, ErrTrayOperation
}

func applyTrayFields(e *TrayEntry, r TrayRequest) {
	if r.Flags&TrayFlagMessage != 0 {
		e.Callback = r.Callback
	}
	if r.Flags&TrayFlagIcon != 0 {
		e.Icon = r.Icon
	}
	if r.Flags&TrayFlagTip != 0 {
		e.Tip = r.Tip
	}
	if r.Operation == TrayAdd || r.Flags&(TrayFlagTip|TrayFlagShowTip) != 0 {
		e.StandardTip = r.Flags&TrayFlagShowTip != 0
	}
	if r.Flags&TrayFlagState != 0 && r.StateMask&trayStateHidden != 0 {
		e.Hidden = r.State&trayStateHidden != 0
	}
}
