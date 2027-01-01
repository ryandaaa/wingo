package model

import (
	"bytes"
	"encoding/binary"
	"image"
	"testing"
	"time"
)

func TestRecordingPlanAndClock(t *testing.T) {
	for _, v := range [][2]int{{1920, 1080}, {2560, 1440}, {641, 333}, {160, 160}} {
		w, h, ok := RecordingSize(v[0], v[1])
		if !ok || w%2 != 0 || h%2 != 0 || w > 1920 || h > 1080 || w > v[0] || h > v[1] {
			t.Fatal(v, w, h, ok)
		}
	}
	if _, _, ok := RecordingSize(50, 50); ok {
		t.Fatal("too small region")
	}
	var c RecordingClock
	if c.Advance(time.Second, false) != 10_000_000 || c.Advance(2*time.Second, true) != 10_000_000 || c.Advance(40*time.Second, false) != 10_000_000 || c.Advance(41*time.Second, false) != 20_000_000 {
		t.Fatal(c)
	}
	p := RecordingHUDPosition(image.Rect(-1500, 100, -300, 890), image.Rect(-1920, 0, 0, 1080), 380, 100, 12)
	if p.X < -1920 || p.Y < 0 || p.X+380 > 0 || p.Y+100 > 1080 {
		t.Fatal(p)
	}
}
func TestRecordingPCMAndContainer(t *testing.T) {
	a := []byte{0x30, 0x75, 0xd0, 0x8a}
	b := []byte{0x30, 0x75, 0xd0, 0x8a}
	got := MixRecordingPCM([][]byte{a, b}, 2)
	if binary.LittleEndian.Uint16(got[:2]) != 32767 || binary.LittleEndian.Uint16(got[2:4]) != 32768 || !bytes.Equal(got[4:], make([]byte, 4)) {
		t.Fatal(got)
	}
	var f bytes.Buffer
	for _, kind := range []string{"ftyp", "mdat", "moov"} {
		var h [8]byte
		binary.BigEndian.PutUint32(h[:4], 12)
		copy(h[4:], kind)
		f.Write(h[:])
		f.Write([]byte{1, 2, 3, 4})
	}
	if e := ValidateRecordingMP4(bytes.NewReader(f.Bytes()), int64(f.Len())); e != nil {
		t.Fatal(e)
	}
	if e := ValidateRecordingMP4(bytes.NewReader(f.Bytes()[:24]), 24); e == nil {
		t.Fatal("unfinalized recording accepted")
	}
}
