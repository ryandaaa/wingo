package native

import (
	"errors"
	"image"

	"github.com/ryandaaa/wingo/internal/model"
)

var (
	errLegacyTrayTarget = errors.New("legacy unverified tray target does not match a live ordinary-user window")
	errLegacyTrayRebind = errors.New("legacy unverified tray registration cannot be rebound")
)

// legacyTrayAdapter implements the explicitly opt-in compatibility boundary
// for unmodified same-desktop Shell_NotifyIcon clients. WM_COPYDATA does NOT
// authenticate its sender. Matching wParam, the wire HWND, and that HWND's
// live ordinary-user owner is only target consistency, not sender proof.
// Another same-integrity process may impersonate an icon, change tooltip or
// callback data, or remove registrations.
//
// Keep this ledger and its click plans separate from the authenticated
// trayAdapter and model.TrayRegistry. Never turn an owner lookup into a
// sender token, or pass one into the strict adapter. The native compatibility
// host must use probeWindowsTrayOwner (medium integrity, ordinary same-user
// same-session token plus live creation identity) and copyWindowsTrayBitmap
// (owned local bitmap). The ledger is owned by one native host event loop.
type legacyTrayAdapter struct {
	probe    trayOwnerProbe
	copyIcon trayIconCopy
	rows     []legacyTrayRow
	nextKey  uint64
}

// Target is the live OS-verified owner of the claimed callback window, NOT
// an authenticated message sender. No raw foreign HICON or wire is stored.
type legacyTrayRow struct {
	key                   uint64
	target                model.VerifiedTrayOwner
	id, callback, version uint32
	guid                  [16]byte
	name, tip             string
	bitmap                image.Image
	hidden, standardTip   bool
}

// The UI receives no native handles, icon IDs, or callback message numbers.
// Any row produced by this adapter explicitly indicates the weaker sender
// guarantee. A blank icon bitmap may be a genuine blink-off frame.
type legacyTrayViewItem struct {
	trayViewItem
	UnverifiedSender bool
}

// Even a plan from an actual user click is not an authentication result.
// It is separate from trayDispatch so a native host cannot accidentally
// pass it as a strict authenticated tray dispatch. The host must re-probe
// the exact target immediately before EACH proposed callback event; it
// must not send messages based on registration input or on a timer.
type legacyTrayDispatch struct {
	Owner            model.VerifiedTrayOwner
	Message          uint32
	Events           []trayCallbackEvent
	UnverifiedSender bool
}

func validLegacyTrayTarget(target model.VerifiedTrayOwner, window uint32) bool {
	return window != 0 && target.Window == window && target.Process.PID != 0 && target.Process.Instance != 0
}

func (a *legacyTrayAdapter) matchingRegistration(r model.TrayRequest, target model.VerifiedTrayOwner) (int, error) {
	for i, row := range a.rows {
		if r.GUID != ([16]byte{}) {
			if row.guid != r.GUID {
				continue
			}
		} else if row.guid != ([16]byte{}) || row.target.Window != r.Window || row.id != r.ID {
			continue
		}
		// Never follow a reused HWND, a different PID/creation instance,
		// a recreated callback window, or a different ID in a GUID
		// registration. Explicit prune/delete and a fresh add are required.
		if row.target != target || row.id != r.ID {
			return -1, errLegacyTrayRebind
		}
		return i, nil
	}
	return -1, nil
}

func (a *legacyTrayAdapter) probeTarget(window uint32) (model.VerifiedTrayOwner, string, bool) {
	if a.probe == nil || window == 0 {
		return model.VerifiedTrayOwner{}, "", false
	}
	target, name, ok := a.probe(window)
	return target, name, ok && validLegacyTrayTarget(target, window)
}

func (a *legacyTrayAdapter) stillOwnsTarget(target model.VerifiedTrayOwner) bool {
	fresh, _, ok := a.probeTarget(target.Window)
	return ok && fresh == target
}

// apply accepts only the canonical bounded notification-icon envelope; it
// does not inspect NIF_INFO balloon text/title. WM_COPYDATA's wParam is
// caller-controlled. Its equality with the wire HWND is a consistency
// check only. There is no GUID-only (NULL HWND) update or delete, and
// no GUID registration rebind, even within the same process.
func (a *legacyTrayAdapter) apply(kind uint64, claimedHWND uintptr, wire []byte) (bool, error) {
	r, err := model.ParseTrayCopyData(kind, wire)
	if err != nil {
		return false, err
	}
	if r.Window == 0 || claimedHWND != trayWireHandle(r.Window) {
		return false, errLegacyTrayTarget
	}
	target, name, ok := a.probeTarget(r.Window)
	if !ok {
		return false, errLegacyTrayTarget
	}

	if (r.Operation == model.TrayAdd || r.Operation == model.TrayModify) &&
		r.Flags&model.TrayFlagMessage != 0 && !validTrayCallback(r.Callback) {
		return false, errTrayCallback
	}
	pos, err := a.matchingRegistration(r, target)
	if err != nil {
		return false, err
	}
	exists := pos >= 0
	if !exists && (r.Operation == model.TrayModify || r.Operation == model.TraySetVersion) {
		return false, model.ErrTrayMissing
	}
	if !exists && r.Operation == model.TrayAdd {
		processCount := 0
		for _, row := range a.rows {
			if row.target.Process == target.Process {
				processCount++
			}
		}
		if len(a.rows) >= model.TrayMaxEntries || processCount >= model.TrayMaxProcessEntries {
			return false, model.ErrTrayCapacity
		}
	}

	if r.Operation == model.TrayDelete {
		if !a.stillOwnsTarget(target) {
			return false, errLegacyTrayTarget
		}
		if !exists {
			return false, nil // registered target consistency was still checked
		}
		copy(a.rows[pos:], a.rows[pos+1:])
		a.rows[len(a.rows)-1] = legacyTrayRow{}
		a.rows = a.rows[:len(a.rows)-1]
		return true, nil
	}

	var before legacyTrayRow
	if exists {
		before = a.rows[pos]
	}
	row := before
	row.target, row.id, row.guid = target, r.ID, r.GUID
	row.name = traySafeName(name)
	iconUpdate := false

	switch r.Operation {
	case model.TraySetVersion:
		// Versions 0/3/4 are allowed by the parser. The v4 event ABI
		// carries only a 16-bit icon ID.
		if r.Version == 4 && row.id > 0xffff {
			return false, errTrayCallback
		}
		row.version = r.Version
	case model.TrayAdd, model.TrayModify:
		if r.Operation == model.TrayAdd {
			row.version = 0 // a new registration begins in legacy v0
		}
		if r.Flags&model.TrayFlagMessage != 0 {
			row.callback = r.Callback
		}
		if r.Flags&model.TrayFlagTip != 0 {
			row.tip = r.Tip // parser already scrubbed control/bidi text
		}
		if r.Operation == model.TrayAdd || r.Flags&(model.TrayFlagTip|model.TrayFlagShowTip) != 0 {
			row.standardTip = r.Flags&model.TrayFlagShowTip != 0
		}
		if r.Flags&model.TrayFlagState != 0 && r.StateMask&1 != 0 {
			row.hidden = r.State&1 != 0 // NIS_HIDDEN
		}
		iconUpdate = r.Flags&model.TrayFlagIcon != 0
		// No code path handles NIF_INFO as a toast or a string.
	default:
		return false, model.ErrTrayOperation
	}

	// No reused UI key after a delete, re-add, visible-data change,
	// hidden-state change or changed callback ABI. Never rotate a key on
	// a no-op so clients that resend the same state do not cause churn.
	// A nonzero HICON update is always treated as changed because a
	// borrowed HICON is not a stable bitmap identity.
	iconChanged := iconUpdate && (r.Icon != 0 || before.bitmap != nil)
	changed := !exists || r.Operation == model.TrayAdd ||
		before.name != row.name || before.tip != row.tip ||
		before.callback != row.callback || before.version != row.version ||
		before.hidden != row.hidden || before.standardTip != row.standardTip ||
		iconChanged
	if changed && a.nextKey == ^uint64(0) {
		return false, model.ErrTrayCapacity
	}
	if iconUpdate {
		row.bitmap = nil
		if r.Icon != 0 {
			if a.copyIcon == nil {
				return false, errTrayBitmap
			}
			im := a.copyIcon(r.Icon)
			if im == nil || im.Bounds().Dx() != 48 || im.Bounds().Dy() != 48 {
				return false, errTrayBitmap
			}
			row.bitmap = trayBitmap{im} // only the local copy is retained
		}
	}

	// The icon-copy API can take time; the claimed HWND must still map to
	// the same live ordinary-user process/creation instance afterward.
	// Neither the failed copy nor any failed probe mutates the ledger.
	if !a.stillOwnsTarget(target) {
		return false, errLegacyTrayTarget
	}
	if !changed {
		return false, nil
	}
	a.nextKey++
	row.key = a.nextKey
	if exists {
		a.rows[pos] = row
	} else {
		a.rows = append(a.rows, row)
	}
	return true, nil
}

func (a *legacyTrayAdapter) snapshot() []legacyTrayViewItem {
	var out []legacyTrayViewItem
	for _, row := range a.rows {
		out = append(out, legacyTrayViewItem{
			trayViewItem: trayViewItem{
				Key:         row.key,
				Name:        row.name,
				Tooltip:     row.tip,
				Bitmap:      row.bitmap,
				Hidden:      row.hidden,
				Interactive: !row.hidden && a.probe != nil && validTrayCallback(row.callback),
			},
			UnverifiedSender: true,
		})
	}
	return out
}

// Only an actual live owner check may prune a stale identity. A new wire
// registration cannot evict another process's row by claiming it is stale.
func (a *legacyTrayAdapter) prune() int {
	dst := a.rows[:0]
	for _, row := range a.rows {
		if a.stillOwnsTarget(row.target) {
			dst = append(dst, row)
		}
	}
	n := len(a.rows) - len(dst)
	clear(a.rows[len(dst):])
	a.rows = dst
	return n
}

// planClick is called only by the compatibility host on an explicit user's
// click of a displayed row. It does not send messages, activate an app, or
// grant foreground permissions. A fresh owner check is mandatory even for a
// still-visible UI key. Re-probe the live owner before each event at dispatch.
func (a *legacyTrayAdapter) planClick(key uint64, click trayClick, x, y int) (legacyTrayDispatch, bool) {
	if key == 0 {
		return legacyTrayDispatch{}, false
	}
	for _, row := range a.rows {
		if row.key != key {
			continue
		}
		if row.hidden || !validTrayCallback(row.callback) || !a.stillOwnsTarget(row.target) {
			return legacyTrayDispatch{}, false
		}
		events, ok := trayCallbackEvents(row.id, row.version, click, x, y)
		if !ok {
			return legacyTrayDispatch{}, false
		}
		return legacyTrayDispatch{Owner: row.target, Message: row.callback, Events: events, UnverifiedSender: true}, true
	}
	return legacyTrayDispatch{}, false
}
