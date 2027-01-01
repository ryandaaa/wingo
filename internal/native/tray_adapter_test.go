package native

import (
	"encoding/binary"
	"errors"
	"image"
	"testing"

	"github.com/ryandaaa/wingo/internal/model"
)

func adapterWire(op model.TrayOperation, window, id, flags uint32) []byte {
	b := make([]byte, model.TrayWireSize)
	put := func(offset int, v uint32) { binary.LittleEndian.PutUint32(b[offset:offset+4], v) }
	put(0, 0x34753423)
	put(4, uint32(op))
	put(8, 956)
	put(12, window)
	put(16, id)
	put(20, flags)
	return b
}
func adapterPut(b []byte, o int, v uint32) { binary.LittleEndian.PutUint32(b[o:o+4], v) }
func TestTrayAdapterProofAndLocalBitmap(t *testing.T) {
	owner := model.VerifiedTrayOwner{Window: 1, Process: model.TrayProcessToken{PID: 40, Instance: 2}}
	live := owner
	copies := 0
	a := &trayAdapter{
		probe: func(w uint32) (model.VerifiedTrayOwner, string, bool) {
			return live, " app\u202e.exe ", w == live.Window
		},
		copyIcon: func(raw uint32) image.Image {
			copies++
			if raw != 77 {
				t.Fatalf("copy %d", raw)
			}
			return image.NewRGBA(image.Rect(0, 0, 48, 48))
		},
	}
	wire := adapterWire(model.TrayAdd, 1, 2, model.TrayFlagMessage|model.TrayFlagIcon|model.TrayFlagGUID)
	wire[944] = 1
	adapterPut(wire, 24, 0x8000)
	adapterPut(wire, 28, 77)
	for _, bad := range []model.TrayProcessToken{{}, {PID: 40, Instance: 3}, {PID: 41, Instance: 2}} {
		if _, err := a.apply(1, 1, wire, bad); !errors.Is(err, errTrayAuthentication) {
			t.Fatal(err)
		}
	}
	if _, err := a.apply(1, 2, wire, owner.Process); !errors.Is(err, errTrayAuthentication) {
		t.Fatal(err)
	}
	if copies != 0 || len(a.snapshot()) != 0 {
		t.Fatal("unauthenticated copy")
	}
	for _, bad := range []uint32{0, 0x3ff, 0xc000, 0xffffffff} {
		adapterPut(wire, 24, bad)
		if _, err := a.apply(1, 1, wire, owner.Process); !errors.Is(err, errTrayCallback) {
			t.Fatal(err)
		}
	}
	adapterPut(wire, 24, 0x400)
	if changed, err := a.apply(1, 1, wire, owner.Process); !changed || err != nil {
		t.Fatal(changed, err)
	}
	row := a.snapshot()[0]
	if copies != 1 || row.Bitmap == nil || row.Name != "app.exe" || !row.Interactive || row.Key == 0 {
		t.Fatalf("%+v", row)
	}
	if a.registry.Snapshot()[0].Icon != 0 || binary.LittleEndian.Uint32(wire[28:32]) != 77 {
		t.Fatal("foreign handle retained or input edited")
	}
	if _, ok := row.Bitmap.(*image.RGBA); ok {
		t.Fatal("mutable snapshot")
	}
	mod := adapterWire(model.TrayModify, 1, 2, model.TrayFlagIcon|model.TrayFlagGUID)
	mod[944] = 1
	if changed, err := a.apply(1, 1, mod, owner.Process); !changed || err != nil || a.snapshot()[0].Bitmap != nil {
		t.Fatal(changed, err)
	}
	zero := adapterWire(model.TrayDelete, 0, 2, model.TrayFlagGUID)
	zero[944] = 1
	if _, err := a.apply(1, 0, zero, owner.Process); !errors.Is(err, errTrayAuthentication) {
		t.Fatal(err)
	}
	if p, ok := a.planClick(row.Key, trayPrimary, 1, 2); !ok || p.Owner != owner || p.Message != 0x400 || len(p.Events) != 2 {
		t.Fatal(p, ok)
	}
	ver := adapterWire(model.TraySetVersion, 1, 2, model.TrayFlagGUID)
	ver[944] = 1
	adapterPut(ver, 808, 4)
	if changed, err := a.apply(1, 1, ver, owner.Process); !changed || err != nil {
		t.Fatal(changed, err)
	}
	if _, ok := a.planClick(row.Key, trayPrimary, 1, 2); ok {
		t.Fatal("stale click key")
	}
	next := a.snapshot()[0].Key
	if next == row.Key {
		t.Fatal("key not rotated")
	}
	if p, ok := a.planClick(next, traySecondary, -8, 9); !ok || len(p.Events) != 3 || p.Events[2].WParam != 0x9fff8 || p.Events[2].LParam != 0x2007b {
		t.Fatal(p, ok)
	}
	live.Process.Instance = 3
	if _, ok := a.planClick(next, trayPrimary, 1, 2); ok {
		t.Fatal("owner reused")
	}
	if a.prune() != 1 || len(a.snapshot()) != 0 {
		t.Fatal("stale row retained")
	}
}
func TestTrayAdapterFailedIconAndRaceAreAtomic(t *testing.T) {
	o := model.VerifiedTrayOwner{Window: 8, Process: model.TrayProcessToken{PID: 3, Instance: 4}}
	alive := true
	a := &trayAdapter{probe: func(w uint32) (model.VerifiedTrayOwner, string, bool) { return o, "app", alive }, copyIcon: func(uint32) image.Image { return nil }}
	b := adapterWire(model.TrayAdd, 8, 1, model.TrayFlagIcon)
	adapterPut(b, 28, 9)
	if _, err := a.apply(1, 8, b, o.Process); !errors.Is(err, errTrayBitmap) {
		t.Fatal(err)
	}
	a.copyIcon = func(uint32) image.Image { alive = false; return image.NewRGBA(image.Rect(0, 0, 48, 48)) }
	if _, err := a.apply(1, 8, b, o.Process); !errors.Is(err, errTrayAuthentication) {
		t.Fatal(err)
	}
	if len(a.snapshot()) != 0 || len(a.registry.Snapshot()) != 0 {
		t.Fatal("failed op retained")
	}
}
func TestTrayCallbackABIs(t *testing.T) {
	for _, v := range []uint32{0, 3, 4} {
		ev, ok := trayCallbackEvents(23, v, traySecondary, -32768, 32767)
		if !ok {
			t.Fatal(v)
		}
		if v != 4 {
			if ev[0] != (trayCallbackEvent{23, 0x204}) || ev[1] != (trayCallbackEvent{23, 0x205}) {
				t.Fatal(ev)
			}
			if (v == 0 && len(ev) != 2) || (v == 3 && (len(ev) != 3 || ev[2].LParam != 0x7b)) {
				t.Fatal(ev)
			}
		} else if len(ev) != 3 || ev[2] != (trayCallbackEvent{0x7fff8000, 23<<16 | 0x7b}) {
			t.Fatal(ev)
		}
	}
	for _, bad := range []struct {
		id, v uint32
		click trayClick
		x, y  int
	}{
		{65536, 4, trayPrimary, 0, 0}, {1, 4, trayPrimary, 32768, 0}, {1, 4, trayPrimary, 0, -32769}, {1, 5, trayPrimary, 0, 0}, {1, 0, 0, 0, 0},
	} {
		if _, ok := trayCallbackEvents(bad.id, bad.v, bad.click, bad.x, bad.y); ok {
			t.Fatal(bad)
		}
	}
}
