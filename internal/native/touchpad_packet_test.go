package native

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func makeRawTouchpadFixture() []byte {
	b := make([]byte, 38)
	binary.LittleEndian.PutUint32(b, 2)
	binary.LittleEndian.PutUint32(b[4:8], uint32(len(b)))
	binary.LittleEndian.PutUint64(b[8:16], 7)
	binary.LittleEndian.PutUint64(b[16:24], 1)
	binary.LittleEndian.PutUint32(b[24:28], 3)
	binary.LittleEndian.PutUint32(b[28:32], 2)
	copy(b[32:], []byte{1, 2, 3, 4, 5, 6})
	return b
}
func TestRawTouchpadPacketBoundedReports(t *testing.T) {
	buf := makeRawTouchpadFixture()
	r, err := decodeRawTouchpadPacketAMD64(buf)
	if err != nil || r.Device != 7 || r.InputCode != 1 || r.Count != 2 || !bytes.Equal(r.Report(0), []byte{1, 2, 3}) || !bytes.Equal(r.Report(1), []byte{4, 5, 6}) || r.Report(-1) != nil || r.Report(2) != nil {
		t.Fatal(r, err)
	}
	bad := []func([]byte){
		func(b []byte) { binary.LittleEndian.PutUint32(b, 1) },       // not HID
		func(b []byte) { binary.LittleEndian.PutUint32(b[4:], 999) }, // lying size
		func(b []byte) { binary.LittleEndian.PutUint64(b[8:], 0) },   // cannot verify device
		func(b []byte) { binary.LittleEndian.PutUint64(b[16:], 2) },
		func(b []byte) { binary.LittleEndian.PutUint32(b[24:], 0) },
		func(b []byte) { binary.LittleEndian.PutUint32(b[24:], 0xffffffff) },
		func(b []byte) { binary.LittleEndian.PutUint32(b[28:], 0xffffffff) },
		func(b []byte) { binary.LittleEndian.PutUint32(b[28:], 1) }, // inconsistent report bytes
	}
	for i, f := range bad {
		b := makeRawTouchpadFixture()
		f(b)
		if _, err := decodeRawTouchpadPacketAMD64(b); err == nil {
			t.Fatal("malformed fixture accepted", i)
		}
	}
	for n := 0; n < 32; n++ {
		if _, err := decodeRawTouchpadPacketAMD64(makeRawTouchpadFixture()[:n]); err == nil {
			t.Fatal("truncated header accepted", n)
		}
	}
}
