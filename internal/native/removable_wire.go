package native

import (
	"encoding/binary"
	"math"
	"sort"
)

// Documented Windows x64 VOLUME_DISK_EXTENTS layout: 8-byte aligned header,
// 24-byte DISK_EXTENT rows (number, 64-bit offset, 64-bit length).
func decodeVolumeDiskExtents(raw []byte) ([]uint32, bool) {
	if len(raw) < 32 {
		return nil, false
	}
	n := binary.LittleEndian.Uint32(raw[:4])
	if n == 0 || n > 128 || uint64(len(raw)) < 8+24*uint64(n) {
		return nil, false
	}
	seen := map[uint32]bool{}
	var disks []uint32
	for i := 0; i < int(n); i++ {
		row := raw[8+24*i : 8+24*(i+1)]
		d := binary.LittleEndian.Uint32(row[:4])
		off, length := binary.LittleEndian.Uint64(row[8:16]), binary.LittleEndian.Uint64(row[16:24])
		if d == math.MaxUint32 || off > math.MaxInt64 || length == 0 || length > uint64(math.MaxInt64)-off {
			return nil, false
		}
		if !seen[d] {
			seen[d] = true
			disks = append(disks, d)
		}
	}
	sort.Slice(disks, func(i, j int) bool { return disks[i] < disks[j] })
	return disks, true
}
func decodeStorageDiskNumber(raw []byte) (uint32, bool) {
	if len(raw) < 12 || binary.LittleEndian.Uint32(raw[:4]) != 7 {
		return 0, false
	} // FILE_DEVICE_DISK
	n := binary.LittleEndian.Uint32(raw[4:8])
	return n, n != math.MaxUint32
}
