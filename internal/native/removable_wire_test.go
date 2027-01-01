package native

import (
	"encoding/binary"
	"testing"
)

func TestVolumeDiskExtentsWire(t *testing.T) {
	b := make([]byte, 8+24*3)
	binary.LittleEndian.PutUint32(b, 3)
	for i, d := range []uint32{2, 0, 2} {
		o := 8 + 24*i
		binary.LittleEndian.PutUint32(b[o:], d)
		binary.LittleEndian.PutUint64(b[o+8:], uint64(i)*4096)
		binary.LittleEndian.PutUint64(b[o+16:], 4096)
	}
	if disks, ok := decodeVolumeDiskExtents(b); !ok || len(disks) != 2 || disks[0] != 0 || disks[1] != 2 {
		t.Fatal(disks, ok)
	}
	for _, raw := range [][]byte{b[:7], b[:len(b)-1]} {
		if _, ok := decodeVolumeDiskExtents(raw); ok {
			t.Fatal("truncated extents accepted")
		}
	}
	binary.LittleEndian.PutUint32(b, 129)
	if _, ok := decodeVolumeDiskExtents(b); ok {
		t.Fatal("excessive extent count accepted")
	}
	binary.LittleEndian.PutUint32(b, 3)
	binary.LittleEndian.PutUint64(b[8+16:], 0)
	if _, ok := decodeVolumeDiskExtents(b); ok {
		t.Fatal("zero extent accepted")
	}
	s := make([]byte, 12)
	binary.LittleEndian.PutUint32(s, 7)
	if n, ok := decodeStorageDiskNumber(s); !ok || n != 0 {
		t.Fatal("disk zero refused")
	}
	binary.LittleEndian.PutUint32(s, 2)
	if _, ok := decodeStorageDiskNumber(s); ok {
		t.Fatal("non-disk accepted")
	}
}
