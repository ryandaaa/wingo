package native

import (
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"strings"
	"unicode"

	"github.com/ryandaaa/wingo/internal/model"
)

var errTrayAuthentication = errors.New("tray sender not independently authenticated")
var errTrayCallback = errors.New("tray callback outside supported range")
var errTrayBitmap = errors.New("tray icon copy unavailable")

// This dormant adapter is deliberately separate from the active shell host.
// ownerProbe establishes the current OS owner of a claimed window, but does
// NOT authenticate the sender of WM_COPYDATA. Apply requires a separate,
// authenticated process token from a trusted transport. No such transport is
// wired into WinGo yet. Never fill that argument from ownerProbe or wParam.
type trayOwnerProbe func(uint32) (model.VerifiedTrayOwner, string, bool)
type trayIconCopy func(uint32) image.Image

type trayAdapter struct {
	registry model.TrayRegistry
	probe    trayOwnerProbe
	copyIcon trayIconCopy
	rows     map[trayIdentity]trayAdapterRow
	nextKey  uint64
}
type trayIdentity struct {
	Process    model.TrayProcessToken
	GUID       [16]byte
	Window, ID uint32
}

func trayIdentityOf(e model.TrayEntry) trayIdentity {
	id := trayIdentity{Process: e.Owner.Process, GUID: e.GUID}
	if e.GUID == ([16]byte{}) {
		id.Window, id.ID = e.Owner.Window, e.ID
	}
	return id
}
func trayRequestIdentity(r model.TrayRequest, o model.VerifiedTrayOwner) trayIdentity {
	return trayIdentityOf(model.TrayEntry{Owner: o, GUID: r.GUID, ID: r.ID})
}

type trayAdapterRow struct {
	key    uint64
	entry  model.TrayEntry
	name   string
	bitmap image.Image
}

// This read-only UI projection does not expose process/window/icon handles,
// callback numbers or wire keys. The monotonic key is scoped to this adapter.
type trayViewItem struct {
	Key                 uint64
	Name, Tooltip       string
	Bitmap              image.Image
	Hidden, Interactive bool
}

// An immutable wrapper prevents a UI consumer from editing the cached bitmap.
type trayBitmap struct{ im image.Image }

func (b trayBitmap) Bounds() image.Rectangle { return b.im.Bounds() }
func (b trayBitmap) ColorModel() color.Model { return b.im.ColorModel() }
func (b trayBitmap) At(x, y int) color.Color { return b.im.At(x, y) }

func trayWireHandle(v uint32) uintptr { return uintptr(int64(int32(v))) }
func validTrayCallback(v uint32) bool { return v >= 0x400 && v <= 0xbfff }

func traySafeName(s string) string {
	var b strings.Builder
	n := 0
	for _, r := range s {
		if n >= 128 {
			break
		}
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			continue
		}
		if unicode.IsSpace(r) {
			r = ' '
		}
		b.WriteRune(r)
		n++
	}
	if s = strings.TrimSpace(b.String()); s != "" {
		return s
	}
	return "Application"
}

func (a *trayAdapter) apply(kind uint64, claimedHWND uintptr, wire []byte, authenticated model.TrayProcessToken) (bool, error) {
	r, err := model.ParseTrayCopyData(kind, wire)
	if err != nil {
		return false, err
	}
	if a.probe == nil || r.Window == 0 || claimedHWND != trayWireHandle(r.Window) || authenticated.PID == 0 || authenticated.Instance == 0 {
		return false, errTrayAuthentication
	}
	owner, name, ok := a.probe(r.Window)
	if !ok || owner.Window != r.Window || owner.Process != authenticated {
		return false, errTrayAuthentication
	}
	if (r.Operation == model.TrayAdd || r.Operation == model.TrayModify) && r.Flags&model.TrayFlagMessage != 0 && !validTrayCallback(r.Callback) {
		return false, errTrayCallback
	}
	identity := trayRequestIdentity(r, owner)
	before, exists := a.rows[identity]
	// Reject competing claims and unregistered modifications before any
	// native icon copy. A new callback window must explicitly register its
	// callback number, rather than inherit one from a different window.
	for _, e := range a.registry.Snapshot() {
		sameGUID := r.GUID != ([16]byte{}) && e.GUID == r.GUID
		sameLegacy := r.GUID == ([16]byte{}) && e.GUID == ([16]byte{}) && e.Owner.Window == r.Window && e.ID == r.ID
		if (sameGUID || sameLegacy) && e.Owner.Process != owner.Process {
			return false, model.ErrTrayOwnership
		}
	}
	if !exists && (r.Operation == model.TrayModify || r.Operation == model.TraySetVersion) {
		return false, model.ErrTrayMissing
	}
	if exists && before.entry.Owner != owner {
		if (r.Operation != model.TrayAdd && r.Operation != model.TrayModify) || r.Flags&model.TrayFlagMessage == 0 {
			return false, errTrayAuthentication
		}
	}
	// A stale UI token must not become a new icon's click target.
	if a.nextKey == ^uint64(0) {
		return false, model.ErrTrayCapacity
	}
	if r.Operation == model.TraySetVersion && r.Version == 4 && exists && before.entry.ID > 0xffff {
		return false, errTrayCallback
	}
	if r.Operation == model.TrayModify && exists && before.entry.Version == 4 && r.ID > 0xffff {
		return false, errTrayCallback
	}
	// Copy to local bitmap before retaining anything; the ledger receives
	// only a scrubbed wire copy. No foreign HICON ever survives this call.
	var im image.Image
	iconUpdate := (r.Operation == model.TrayAdd || r.Operation == model.TrayModify) && r.Flags&model.TrayFlagIcon != 0
	if iconUpdate && r.Icon != 0 {
		if a.copyIcon == nil {
			return false, errTrayBitmap
		}
		im = a.copyIcon(r.Icon)
		if im == nil || im.Bounds().Dx() != 48 || im.Bounds().Dy() != 48 {
			return false, errTrayBitmap
		}
		im = trayBitmap{im}
	}
	// Re-check after the local native copy; no asynchronous sender operations.
	if fresh, _, ok := a.probe(r.Window); !ok || fresh != owner {
		return false, errTrayAuthentication
	}
	scrubbed := append([]byte(nil), wire...)
	binary.LittleEndian.PutUint32(scrubbed[28:32], 0)
	changed, err := a.registry.Apply(kind, scrubbed, owner)
	if err != nil {
		return false, err
	}
	if a.rows == nil {
		a.rows = make(map[trayIdentity]trayAdapterRow)
	}
	if r.Operation == model.TrayDelete {
		delete(a.rows, identity)
		return changed, nil
	}
	for _, e := range a.registry.Snapshot() {
		if trayIdentityOf(e) != identity {
			continue
		}
		row := before
		if !exists || row.entry.Owner != e.Owner || row.entry.ID != e.ID || row.entry.Callback != e.Callback || row.entry.Version != e.Version || row.entry.Hidden != e.Hidden {
			a.nextKey++
			row.key = a.nextKey
		}
		row.entry = e
		row.name = traySafeName(name)
		if iconUpdate {
			row.bitmap = im
		}
		a.rows[identity] = row
		return changed || iconUpdate || before.name != row.name, nil
	}
	return changed, nil
}
func (a *trayAdapter) snapshot() []trayViewItem {
	var out []trayViewItem
	for _, e := range a.registry.Snapshot() {
		if row, ok := a.rows[trayIdentityOf(e)]; ok {
			out = append(out, trayViewItem{row.key, row.name, e.Tip, row.bitmap, e.Hidden, !e.Hidden && validTrayCallback(e.Callback)})
		}
	}
	return out
}
func (a *trayAdapter) prune() int {
	if a.probe == nil {
		return 0
	}
	n := a.registry.Prune(func(o model.VerifiedTrayOwner) bool {
		live, _, ok := a.probe(o.Window)
		return ok && live == o
	})
	retained := make(map[trayIdentity]bool)
	for _, e := range a.registry.Snapshot() {
		retained[trayIdentityOf(e)] = true
	}
	for id := range a.rows {
		if !retained[id] {
			delete(a.rows, id)
		}
	}
	return n
}

type trayClick uint8

const (
	trayPrimary trayClick = iota + 1
	traySecondary
)

type trayCallbackEvent struct{ WParam, LParam uintptr }

// Callback plan is native-host-only, not a UI action. No actual message is
// sent; the future call site must re-check identity just before each dispatch.
type trayDispatch struct {
	Owner   model.VerifiedTrayOwner
	Message uint32
	Events  []trayCallbackEvent
}

func trayCallbackEvents(id, version uint32, click trayClick, x, y int) ([]trayCallbackEvent, bool) {
	var ev []uint32
	switch click {
	case trayPrimary:
		ev = []uint32{0x201, 0x202}
		if version >= 3 {
			ev = append(ev, 0x400)
		}
	case traySecondary:
		ev = []uint32{0x204, 0x205}
		if version >= 3 {
			ev = append(ev, 0x7b)
		}
	default:
		return nil, false
	}
	if version != 0 && version != 3 && version != 4 {
		return nil, false
	}
	var out []trayCallbackEvent
	if version == 4 {
		if id > 0xffff || x < -32768 || x > 32767 || y < -32768 || y > 32767 {
			return nil, false
		}
		xy := uintptr(uint32(uint16(x)) | uint32(uint16(y))<<16)
		for _, v := range ev {
			out = append(out, trayCallbackEvent{xy, uintptr(v | id<<16)})
		}
	} else {
		for _, v := range ev {
			out = append(out, trayCallbackEvent{uintptr(id), uintptr(v)})
		}
	}
	return out, true
}

// planClick is only for an actual, trusted UI click on the displayed item,
// never for protocol input, synthetic notifications or timers.
func (a *trayAdapter) planClick(key uint64, click trayClick, x, y int) (trayDispatch, bool) {
	if key == 0 || a.probe == nil {
		return trayDispatch{}, false
	}
	for _, row := range a.rows {
		if row.key != key {
			continue
		}
		e := row.entry
		if e.Hidden || !validTrayCallback(e.Callback) {
			return trayDispatch{}, false
		}
		owner, _, ok := a.probe(e.Owner.Window)
		if !ok || owner != e.Owner {
			return trayDispatch{}, false
		}
		events, ok := trayCallbackEvents(e.ID, e.Version, click, x, y)
		if !ok {
			return trayDispatch{}, false
		}
		return trayDispatch{Owner: owner, Message: e.Callback, Events: events}, true
	}
	return trayDispatch{}, false
}
