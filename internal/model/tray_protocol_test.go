package model

import (
	"encoding/binary"
	"errors"
	"fmt"
	"strings"
	"testing"
	"unicode/utf16"
)

func trayWire(op TrayOperation, window, id, flags uint32) []byte {
	b := make([]byte, TrayWireSize)
	trayPut(b, 0, trayWireMagic)
	trayPut(b, 4, uint32(op))
	trayPut(b, 8, trayWireNIDSize)
	trayPut(b, 12, window)
	trayPut(b, 16, id)
	trayPut(b, 20, flags)
	return b
}
func trayPut(b []byte, offset int, v uint32) { binary.LittleEndian.PutUint32(b[offset:offset+4], v) }
func trayTip(b []byte, s string) {
	for i, w := range utf16.Encode([]rune(s)) {
		if i >= 128 {
			break
		}
		binary.LittleEndian.PutUint16(b[32+2*i:34+2*i], w)
	}
}
func trayOwner(pid, window uint32, instance uint64) VerifiedTrayOwner {
	return VerifiedTrayOwner{TrayProcessToken{pid, instance}, window}
}

func TestTrayParseEnvelope(t *testing.T) {
	b := trayWire(TrayAdd, 31, 4, TrayFlagTip|TrayFlagMessage|TrayFlagIcon|TrayFlagState)
	trayTip(b, "  A\n\x00ignored")
	trayPut(b, 24, 0x8001)
	trayPut(b, 28, 0xabcd)
	trayPut(b, 288, 1)
	trayPut(b, 292, 1)
	r, err := ParseTrayCopyData(1, b)
	if err != nil || r.Tip != "A" || r.Window != 31 || r.ID != 4 || r.Callback != 0x8001 || r.Icon != 0xabcd || r.State != 1 || r.StateMask != 1 {
		t.Fatalf("parse: %+v %v", r, err)
	}
	for n := 0; n < len(b); n++ {
		if _, err := ParseTrayCopyData(1, b[:n]); !errors.Is(err, ErrTrayEnvelope) {
			t.Fatalf("length %d: %v", n, err)
		}
	}
	if _, err := ParseTrayCopyData(1, append(b, 1)); !errors.Is(err, ErrTrayEnvelope) {
		t.Fatal(err)
	}
	if _, err := ParseTrayCopyData(3, b); !errors.Is(err, ErrTrayEnvelope) {
		t.Fatal(err)
	}
	for _, bad := range []struct {
		offset int
		v      uint32
		want   error
	}{
		{0, 0, ErrTrayEnvelope}, {8, 976, ErrTrayEnvelope}, {4, 3, ErrTrayOperation}, {4, 5, ErrTrayOperation}, {20, 0x100, ErrTrayEnvelope}, {12, 0, ErrTrayEnvelope}, {20, TrayFlagGUID, ErrTrayEnvelope},
	} {
		c := append([]byte(nil), b...)
		trayPut(c, bad.offset, bad.v)
		if _, err := ParseTrayCopyData(1, c); !errors.Is(err, bad.want) {
			t.Errorf("%+v: %v", bad, err)
		}
	}
	for _, v := range []uint32{0, 3, 4, 1, 2, 5, 0xffffffff} {
		c := trayWire(TraySetVersion, 31, 4, 0)
		trayPut(c, 808, v)
		_, err := ParseTrayCopyData(1, c)
		valid := v == 0 || v == 3 || v == 4
		if (err == nil) != valid {
			t.Fatalf("version %d: %v", v, err)
		}
	}
}

func TestTrayRegistryLifecycle(t *testing.T) {
	var tr TrayRegistry
	o := trayOwner(13, 40, 7000)
	apply := func(w []byte, want bool, wantErr error) {
		t.Helper()
		changed, err := tr.Apply(1, w, o)
		if changed != want || !errors.Is(err, wantErr) {
			t.Fatalf("apply %v %v != %v %v", changed, err, want, wantErr)
		}
	}
	apply(trayWire(TrayModify, 40, 7, 0), false, ErrTrayMissing)
	apply(trayWire(TrayDelete, 40, 7, 0), false, nil)
	add := trayWire(TrayAdd, 40, 7, TrayFlagMessage|TrayFlagIcon|TrayFlagTip|TrayFlagShowTip|TrayFlagState|TrayFlagInfo)
	trayPut(add, 24, 0x8002)
	trayPut(add, 28, 77)
	trayPut(add, 288, 1)
	trayPut(add, 292, 1)
	trayTip(add, "Café 🚀\nabc\u202e\x01")
	// Fake balloon is never retained as content or notification.
	copy(add[296:808], []byte("balloon"))
	apply(add, true, nil)
	apply(add, false, nil)
	e := tr.Snapshot()[0]
	if e.Owner != o || e.ID != 7 || e.Tip != "Café 🚀 abc" || !e.Hidden || !e.StandardTip || e.Icon != 77 || e.Callback != 0x8002 || e.Version != 0 {
		t.Fatalf("%+v", e)
	}
	mod := trayWire(TrayModify, 40, 7, TrayFlagIcon|TrayFlagState)
	trayPut(mod, 292, 1)
	apply(mod, true, nil)
	e = tr.Snapshot()[0]
	if e.Hidden || e.Icon != 0 || !e.StandardTip || e.Callback != 0x8002 || e.Tip != "Café 🚀 abc" {
		t.Fatalf("%+v", e)
	}
	ver := trayWire(TraySetVersion, 40, 7, 0)
	trayPut(ver, 808, 4)
	apply(ver, true, nil)
	apply(ver, false, nil)
	if tr.Snapshot()[0].Version != 4 {
		t.Fatal("version lost")
	}
	s := tr.Snapshot()
	s[0].Tip = "changed"
	if tr.Snapshot()[0].Tip == "changed" {
		t.Fatal("snapshot aliased")
	}
	apply(add, true, nil)
	if tr.Snapshot()[0].Version != 0 {
		t.Fatal("re-add did not reset version")
	}
	apply(trayWire(TrayDelete, 40, 7, 0), true, nil)
	apply(trayWire(TrayDelete, 40, 7, 0), false, nil)
	if len(tr.Snapshot()) != 0 {
		t.Fatal("delete failed")
	}
}

func TestTrayRegistryOwnershipAndGUID(t *testing.T) {
	var tr TrayRegistry
	owner := trayOwner(10, 50, 100)
	other := trayOwner(20, 51, 101)
	reusedPID := trayOwner(10, 50, 999)
	newWindow := trayOwner(10, 52, 100)
	g := func(op TrayOperation, window uint32) []byte {
		b := trayWire(op, window, 5, TrayFlagGUID)
		b[944] = 7
		return b
	}
	apply := func(b []byte, o VerifiedTrayOwner, want bool, wantErr error) {
		t.Helper()
		c, err := tr.Apply(1, b, o)
		if c != want || !errors.Is(err, wantErr) {
			t.Fatalf("apply %v %v wanted %v %v", c, err, want, wantErr)
		}
	}
	apply(g(TrayAdd, 50), VerifiedTrayOwner{}, false, ErrTrayOwnership)
	apply(g(TrayAdd, 50), other, false, ErrTrayOwnership)
	apply(g(TrayAdd, 50), owner, true, nil)
	for _, op := range []TrayOperation{TrayAdd, TrayModify, TrayDelete, TraySetVersion} {
		apply(g(op, 51), other, false, ErrTrayOwnership)
		apply(g(op, 50), reusedPID, false, ErrTrayOwnership)
	}
	for _, op := range []TrayOperation{TrayModify, TrayDelete, TraySetVersion} {
		apply(g(op, 0), other, false, ErrTrayOwnership)
		apply(g(op, 0), newWindow, false, ErrTrayOwnership)
		apply(g(op, 0), VerifiedTrayOwner{}, false, ErrTrayOwnership)
	}
	apply(g(TrayModify, 52), newWindow, true, nil)
	apply(g(TrayDelete, 0), owner, false, ErrTrayOwnership)
	ver := g(TraySetVersion, 0)
	trayPut(ver, 808, 3)
	apply(ver, newWindow, true, nil)
	if len(tr.Snapshot()) != 1 || tr.Snapshot()[0].Owner != newWindow || tr.Snapshot()[0].Version != 3 {
		t.Fatal(tr.Snapshot())
	}
	apply(g(TrayDelete, 0), newWindow, true, nil)
	apply(g(TrayDelete, 0), newWindow, false, ErrTrayMissing)
	apply(g(TrayAdd, 51), other, true, nil)
	if tr.Prune(nil) != 0 || tr.Prune(func(o VerifiedTrayOwner) bool { return o != other }) != 1 {
		t.Fatal("prune")
	}
	apply(g(TrayAdd, 50), owner, true, nil)
	// Legacy identities protect reused window and ID until the stale owner is pruned.
	legacy := trayWire(TrayAdd, 50, 5, 0)
	apply(legacy, owner, true, nil)
	apply(legacy, reusedPID, false, ErrTrayOwnership)
	if tr.Prune(func(o VerifiedTrayOwner) bool { return o.Process.Instance != 100 }) != 2 {
		t.Fatal("legacy stale owner")
	}
	apply(legacy, reusedPID, true, nil)
}

func TestTrayRegistryCapacity(t *testing.T) {
	var tr TrayRegistry
	for i := 0; i < TrayMaxEntries; i++ {
		o := trayOwner(uint32(i/TrayMaxProcessEntries+1), uint32(i+100), 1)
		if changed, err := tr.Apply(1, trayWire(TrayAdd, o.Window, 0, 0), o); !changed || err != nil {
			t.Fatal(i, changed, err)
		}
	}
	o := trayOwner(999, 999, 1)
	if _, err := tr.Apply(1, trayWire(TrayAdd, o.Window, 0, 0), o); !errors.Is(err, ErrTrayCapacity) {
		t.Fatal(err)
	}
	if removed := tr.Prune(func(o VerifiedTrayOwner) bool { return o.Process.PID != 1 }); removed != TrayMaxProcessEntries {
		t.Fatal(removed)
	}
	// Global capacity now exists, but a process still can't exceed its own cap.
	capped := trayOwner(2, 999, 1)
	if _, err := tr.Apply(1, trayWire(TrayAdd, capped.Window, 0, 0), capped); !errors.Is(err, ErrTrayCapacity) {
		t.Fatal(err)
	}
	if changed, err := tr.Apply(1, trayWire(TrayAdd, o.Window, 0, 0), o); !changed || err != nil {
		t.Fatal(changed, err)
	}
}

func TestTrayTipBounded(t *testing.T) {
	b := trayWire(TrayAdd, 9, 0, TrayFlagTip)
	trayTip(b, strings.Repeat("界", 200))
	r, err := ParseTrayCopyData(1, b)
	if err != nil || len([]rune(r.Tip)) != 128 {
		t.Fatalf("%d %v", len([]rune(r.Tip)), err)
	}
}

func FuzzTrayCopyData(f *testing.F) {
	f.Add(uint64(1), trayWire(TrayAdd, 9, 0, TrayFlagTip))
	f.Add(uint64(3), []byte{})
	f.Fuzz(func(t *testing.T, kind uint64, b []byte) {
		var tr TrayRegistry
		r, err := ParseTrayCopyData(kind, b)
		if err != nil {
			return
		}
		if len(b) != TrayWireSize || kind != 1 {
			t.Fatal(fmt.Sprint("invalid accepted: ", len(b), kind))
		}
		o := trayOwner(11, r.Window, 1)
		_, _ = tr.Apply(kind, b, o)
		if len(tr.Snapshot()) > 1 {
			t.Fatal("single request overflow")
		}
	})
}
