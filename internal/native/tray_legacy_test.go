package native

import (
	"encoding/binary"
	"errors"
	"image"
	"strings"
	"testing"
	"unicode/utf16"

	"github.com/ryandaaa/wingo/internal/model"
)

func legacyFixtureOwner(window, pid uint32, started uint64) model.VerifiedTrayOwner {
	return model.VerifiedTrayOwner{Window: window, Process: model.TrayProcessToken{PID: pid, Instance: started}}
}

func legacyFixtureBitmap() image.Image {
	return image.NewRGBA(image.Rect(0, 0, 48, 48))
}

func legacyFixtureWriteUTF16(b []byte, offset, maxBytes int, s string) {
	for i, u := range utf16.Encode([]rune(s)) {
		if i*2+2 > maxBytes {
			break
		}
		binary.LittleEndian.PutUint16(b[offset+i*2:offset+i*2+2], u)
	}
}

func legacyFixtureApply(t *testing.T, a *legacyTrayAdapter, w []byte, window uint32, changed bool) {
	t.Helper()
	got, err := a.apply(model.TrayCopyDataKind, trayWireHandle(window), w)
	if err != nil || got != changed {
		t.Fatalf("changed=%t err=%v want changed=%t", got, err, changed)
	}
}

func TestLegacyTrayUnverifiedTargetAndBitmap(t *testing.T) {
	target := legacyFixtureOwner(9, 40, 2)
	live := target
	copies := 0
	a := &legacyTrayAdapter{
		probe: func(w uint32) (model.VerifiedTrayOwner, string, bool) {
			return live, "  app\u202e.exe ", w == live.Window
		},
		copyIcon: func(raw uint32) image.Image {
			copies++
			if raw != 77 {
				t.Fatal(raw)
			}
			return legacyFixtureBitmap()
		},
	}
	add := adapterWire(model.TrayAdd, 9, 2, model.TrayFlagMessage|model.TrayFlagIcon|model.TrayFlagTip|model.TrayFlagInfo)
	adapterPut(add, 24, 0x8000)
	adapterPut(add, 28, 77)
	legacyFixtureWriteUTF16(add, 32, 256, "Legit\u202e tooltip")
	legacyFixtureWriteUTF16(add, 296, 512, "Fake system balloon warning")
	legacyFixtureWriteUTF16(add, 812, 128, "Fake system balloon title")
	for _, wParam := range []uintptr{0, 1, 10} {
		if changed, err := a.apply(1, wParam, add); changed || !errors.Is(err, errLegacyTrayTarget) {
			t.Fatalf("inconsistent HWND accepted: %t %v", changed, err)
		}
	}
	for _, bad := range []model.VerifiedTrayOwner{
		{}, {Window: 9}, {Window: 9, Process: model.TrayProcessToken{PID: 40}},
		{Window: 9, Process: model.TrayProcessToken{Instance: 2}},
		{Window: 10, Process: target.Process},
	} {
		live = bad
		if changed, err := a.apply(1, 9, add); changed || !errors.Is(err, errLegacyTrayTarget) {
			t.Fatalf("invalid live owner accepted: %t %v", changed, err)
		}
	}
	live = target
	for _, bad := range []uint32{0, 0x3ff, 0xc000, 0xffffffff} {
		adapterPut(add, 24, bad)
		if changed, err := a.apply(1, 9, add); changed || !errors.Is(err, errTrayCallback) {
			t.Fatalf("invalid callback accepted: %t %v", changed, err)
		}
	}
	if copies != 0 || len(a.snapshot()) != 0 {
		t.Fatal("unverified/invalid target caused copy or row")
	}
	adapterPut(add, 24, 0x8000)
	legacyFixtureApply(t, a, add, 9, true)
	row := a.snapshot()[0]
	if copies != 1 || row.Key == 0 || row.Name != "app.exe" || row.Tooltip != "Legit tooltip" ||
		!row.UnverifiedSender || !row.Interactive || row.Hidden || row.Bitmap == nil {
		t.Fatalf("legacy row: %+v", row)
	}
	if strings.Contains(row.Tooltip, "Fake system") || strings.Contains(row.Name, "Fake system") {
		t.Fatal("NIF_INFO balloon leaked into projection")
	}
	if _, ok := row.Bitmap.(*image.RGBA); ok {
		t.Fatal("mutable bitmap exposed")
	}
	if binary.LittleEndian.Uint32(add[28:32]) != 77 {
		t.Fatal("caller wire changed")
	}

	// NIF_INFO-only Modify is ignored: no toast data, no new row, no new key.
	info := adapterWire(model.TrayModify, 9, 2, model.TrayFlagInfo)
	legacyFixtureWriteUTF16(info, 296, 512, "another fake balloon")
	legacyFixtureApply(t, a, info, 9, false)
	if got := a.snapshot()[0]; got.Key != row.Key || got.Tooltip != row.Tooltip {
		t.Fatal("NIF_INFO-only modify changed projection")
	}
	// An accepted target consistency check is intentionally NOT sufficient
	// for strict authentication.
	strict := &trayAdapter{probe: a.probe, copyIcon: a.copyIcon}
	if changed, err := strict.apply(1, 9, add, model.TrayProcessToken{}); changed || !errors.Is(err, errTrayAuthentication) {
		t.Fatalf("legacy acceptance weakened strict adapter: %t %v", changed, err)
	}
}

func TestLegacyTrayRejectsRebindAndGUIDOnlyClaims(t *testing.T) {
	owners := map[uint32]model.VerifiedTrayOwner{
		1: legacyFixtureOwner(1, 40, 2),
		2: legacyFixtureOwner(2, 40, 2), // another HWND, same real process instance
		3: legacyFixtureOwner(3, 41, 3),
	}
	a := &legacyTrayAdapter{probe: func(w uint32) (model.VerifiedTrayOwner, string, bool) {
		o, ok := owners[w]
		return o, "app", ok
	}}
	add := adapterWire(model.TrayAdd, 1, 4, model.TrayFlagGUID|model.TrayFlagMessage)
	add[944] = 9
	adapterPut(add, 24, 0x400)
	legacyFixtureApply(t, a, add, 1, true)
	old := a.snapshot()[0].Key
	for _, op := range []model.TrayOperation{model.TrayModify, model.TrayDelete, model.TraySetVersion} {
		guidOnly := adapterWire(op, 0, 4, model.TrayFlagGUID)
		guidOnly[944] = 9
		if changed, err := a.apply(1, 0, guidOnly); changed || !errors.Is(err, errLegacyTrayTarget) {
			t.Fatalf("GUID-only request accepted: %v %t %v", op, changed, err)
		}
	}
	for _, bad := range []struct{ window, id uint32 }{{2, 4}, {3, 4}, {1, 5}} {
		for _, op := range []model.TrayOperation{model.TrayAdd, model.TrayModify, model.TraySetVersion, model.TrayDelete} {
			w := adapterWire(op, bad.window, bad.id, model.TrayFlagGUID|model.TrayFlagMessage)
			w[944] = 9
			adapterPut(w, 24, 0x401)
			if changed, err := a.apply(1, trayWireHandle(bad.window), w); changed || !errors.Is(err, errLegacyTrayRebind) {
				t.Fatalf("GUID rebind accepted: %v %+v %t %v", op, bad, changed, err)
			}
		}
	}
	if p, ok := a.planClick(old, trayPrimary, 0, 0); !ok || p.Owner != owners[1] || p.Message != 0x400 || !p.UnverifiedSender {
		t.Fatalf("registration altered by rejected claim: %+v %t", p, ok)
	}
	// Non-GUID identity is also scoped to an exact creation instance.
	legacyAdd := adapterWire(model.TrayAdd, 3, 4, model.TrayFlagMessage)
	adapterPut(legacyAdd, 24, 0x400)
	legacyFixtureApply(t, a, legacyAdd, 3, true)
	before := a.snapshot()[1].Key
	owners[3] = legacyFixtureOwner(3, 41, 4)
	if changed, err := a.apply(1, 3, legacyAdd); changed || !errors.Is(err, errLegacyTrayRebind) {
		t.Fatal("reused HWND silently rebound")
	}
	if _, ok := a.planClick(before, trayPrimary, 0, 0); ok {
		t.Fatal("stale HWND click accepted")
	}
	if n := a.prune(); n != 1 {
		t.Fatalf("pruned %d", n)
	}
	legacyFixtureApply(t, a, legacyAdd, 3, true)
	if now := a.snapshot()[1].Key; now <= before {
		t.Fatal("new registration reused old key")
	}
}

func TestLegacyTrayLocalBitmapAtomicityAndClickABI(t *testing.T) {
	target := legacyFixtureOwner(8, 3, 4)
	alive := true
	copies := 0
	a := &legacyTrayAdapter{
		probe: func(w uint32) (model.VerifiedTrayOwner, string, bool) { return target, "app", alive && w == 8 },
		copyIcon: func(uint32) image.Image {
			copies++
			return nil
		},
	}
	add := adapterWire(model.TrayAdd, 8, 23, model.TrayFlagIcon|model.TrayFlagMessage)
	adapterPut(add, 28, 9)
	adapterPut(add, 24, 0x500)
	if changed, err := a.apply(1, 8, add); changed || !errors.Is(err, errTrayBitmap) || len(a.snapshot()) != 0 {
		t.Fatalf("bad icon copy retained: %t %v", changed, err)
	}
	a.copyIcon = func(uint32) image.Image { alive = false; return legacyFixtureBitmap() }
	if changed, err := a.apply(1, 8, add); changed || !errors.Is(err, errLegacyTrayTarget) || len(a.snapshot()) != 0 {
		t.Fatalf("target race retained: %t %v", changed, err)
	}
	alive = true
	a.copyIcon = func(uint32) image.Image { return legacyFixtureBitmap() }
	legacyFixtureApply(t, a, add, 8, true)
	live := a.snapshot()[0]
	// Failed Modify must not change the existing key, tooltip, bitmap or
	// callback even after prospective parsed fields have been filled.
	failed := adapterWire(model.TrayModify, 8, 23, model.TrayFlagTip|model.TrayFlagIcon|model.TrayFlagMessage)
	adapterPut(failed, 24, 0x700)
	adapterPut(failed, 28, 99)
	legacyFixtureWriteUTF16(failed, 32, 256, "failed")
	a.copyIcon = func(uint32) image.Image { return image.NewRGBA(image.Rect(0, 0, 10, 10)) }
	if changed, err := a.apply(1, 8, failed); changed || !errors.Is(err, errTrayBitmap) {
		t.Fatalf("invalid replacement bitmap accepted: %t %v", changed, err)
	}
	if p, ok := a.planClick(live.Key, trayPrimary, 0, 0); !ok || p.Message != 0x500 || len(p.Events) != 2 {
		t.Fatal("failed modify mutated old row")
	}
	if got := a.snapshot()[0]; got.Key != live.Key || got.Tooltip != live.Tooltip || got.Bitmap == nil {
		t.Fatalf("failed modify leaked fields: %+v", got)
	}

	// NIF_ICON=0 is the blink-off half, not an instruction to dereference a
	// handle. It must clear only the local image.
	blink := adapterWire(model.TrayModify, 8, 23, model.TrayFlagIcon)
	legacyFixtureApply(t, a, blink, 8, true)
	if _, ok := a.planClick(live.Key, trayPrimary, 0, 0); ok {
		t.Fatal("old visual key retained")
	}
	if got := a.snapshot()[0]; got.Bitmap != nil || !got.Interactive {
		t.Fatal("blink-off did not clear image or modified callback")
	}
	legacyFixtureApply(t, a, blink, 8, false)

	for _, ver := range []uint32{0, 3, 4} {
		key := a.snapshot()[0].Key
		v := adapterWire(model.TraySetVersion, 8, 23, 0)
		adapterPut(v, 808, ver)
		legacyFixtureApply(t, a, v, 8, ver != 0)
		if ver != 0 {
			if _, ok := a.planClick(key, trayPrimary, 0, 0); ok {
				t.Fatalf("version %d retained old key", ver)
			}
		}
		key = a.snapshot()[0].Key
		for _, click := range []trayClick{trayPrimary, traySecondary} {
			p, ok := a.planClick(key, click, -8, 9)
			expected, expectedOK := trayCallbackEvents(23, ver, click, -8, 9)
			if !ok || !expectedOK || p.Owner != target || p.Message != 0x500 ||
				!p.UnverifiedSender || len(p.Events) != len(expected) {
				t.Fatalf("click ABI %d: %+v %t", ver, p, ok)
			}
			for i := range expected {
				if p.Events[i] != expected[i] {
					t.Fatalf("wrong event ABI %d: %+v", ver, p.Events)
				}
			}
		}
	}
	key := a.snapshot()[0].Key
	if _, ok := a.planClick(key, trayPrimary, 32768, 0); ok {
		t.Fatal("v4 out-of-range coordinate accepted")
	}
	if _, ok := a.planClick(key, 0, 0, 0); ok {
		t.Fatal("invalid click accepted")
	}
	// NIS_HIDDEN is applied only when its mask is set. Hiding revokes the
	// displayed key even if the process and callback survive.
	hidden := adapterWire(model.TrayModify, 8, 23, model.TrayFlagState)
	adapterPut(hidden, 288, 1)
	legacyFixtureApply(t, a, hidden, 8, false)
	adapterPut(hidden, 292, 1)
	legacyFixtureApply(t, a, hidden, 8, true)
	got := a.snapshot()[0]
	if !got.Hidden || got.Interactive || got.Key == key {
		t.Fatal("hidden state did not revoke interaction")
	}
	for _, k := range []uint64{key, got.Key} {
		if _, ok := a.planClick(k, traySecondary, 0, 0); ok {
			t.Fatal("hidden or old key clicked")
		}
	}
	adapterPut(hidden, 288, 0)
	legacyFixtureApply(t, a, hidden, 8, true)
	if p, ok := a.planClick(a.snapshot()[0].Key, traySecondary, 0, 0); !ok || p.Message != 0x500 {
		t.Fatal("unhidden registration not interactive")
	}
	end := a.snapshot()[0].Key
	del := adapterWire(model.TrayDelete, 8, 23, 0)
	legacyFixtureApply(t, a, del, 8, true)
	legacyFixtureApply(t, a, del, 8, false)
	if _, ok := a.planClick(end, trayPrimary, 0, 0); ok {
		t.Fatal("deleted key retained")
	}
	a.copyIcon = func(uint32) image.Image { return legacyFixtureBitmap() }
	legacyFixtureApply(t, a, add, 8, true)
	if next := a.snapshot()[0].Key; next <= end {
		t.Fatal("delete/re-add reused key")
	}
}

func TestLegacyTrayCapacityAndCanonicalValidation(t *testing.T) {
	const perProcess = model.TrayMaxProcessEntries
	a := &legacyTrayAdapter{probe: func(w uint32) (model.VerifiedTrayOwner, string, bool) {
		if w == 0 {
			return model.VerifiedTrayOwner{}, "", false
		}
		return legacyFixtureOwner(w, w, 555), "app", true
	}}
	probe := adapterWire(model.TrayAdd, 1, 1, 0)
	for _, w := range [][]byte{probe[:len(probe)-1], append(append([]byte(nil), probe...), 0)} {
		if changed, err := a.apply(1, 1, w); changed || !errors.Is(err, model.ErrTrayEnvelope) {
			t.Fatal("non-canonical envelope accepted")
		}
	}
	if changed, err := a.apply(0, 1, probe); changed || !errors.Is(err, model.ErrTrayEnvelope) {
		t.Fatal("wrong COPYDATA kind accepted")
	}
	for i := 0; i < perProcess; i++ {
		legacyFixtureApply(t, a, adapterWire(model.TrayAdd, 1, uint32(i), 0), 1, true)
	}
	if changed, err := a.apply(1, 1, adapterWire(model.TrayAdd, 1, perProcess, 0)); changed || !errors.Is(err, model.ErrTrayCapacity) {
		t.Fatal("per-process capacity exceeded")
	}
	// Global capacity is independent of the claimed process count.
	for i := perProcess; i < model.TrayMaxEntries; i++ {
		w := uint32(i + 2)
		legacyFixtureApply(t, a, adapterWire(model.TrayAdd, w, 0, 0), w, true)
	}
	if changed, err := a.apply(1, 999, adapterWire(model.TrayAdd, 999, 1, 0)); changed || !errors.Is(err, model.ErrTrayCapacity) {
		t.Fatal("global capacity exceeded")
	}
	if len(a.snapshot()) != model.TrayMaxEntries {
		t.Fatal("capacity test did not fill ledger")
	}

	// The v4 callback can't represent an icon ID outside 16 bits.
	b := &legacyTrayAdapter{probe: a.probe}
	hi := adapterWire(model.TrayAdd, 2, 65536, model.TrayFlagMessage)
	adapterPut(hi, 24, 0x500)
	legacyFixtureApply(t, b, hi, 2, true)
	v4 := adapterWire(model.TraySetVersion, 2, 65536, 0)
	adapterPut(v4, 808, 4)
	if changed, err := b.apply(1, 2, v4); changed || !errors.Is(err, errTrayCallback) {
		t.Fatal("overflowing v4 icon ID accepted")
	}
	// A fresh missing Modify never implicitly creates.
	missing := adapterWire(model.TrayModify, 2, 17, 0)
	if changed, err := b.apply(1, 2, missing); changed || !errors.Is(err, model.ErrTrayMissing) {
		t.Fatal("missing Modify created registration")
	}
	b.nextKey = ^uint64(0)
	if changed, err := b.apply(1, 2, adapterWire(model.TrayAdd, 2, 17, 0)); changed || !errors.Is(err, model.ErrTrayCapacity) {
		t.Fatal("UI key overflow not bounded")
	}
	legacyFixtureApply(t, b, adapterWire(model.TrayDelete, 2, 65536, 0), 2, true)
	if len(b.snapshot()) != 0 {
		t.Fatal("key exhaustion prevented deleting a registration")
	}
}
