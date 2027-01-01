package native

import (
	"encoding/binary"
	"errors"
)

const (
	rawTouchpadMaxPacket  = 65536
	rawTouchpadMaxReport  = 4096
	rawTouchpadMaxReports = 64
)

// A packet owns one bounded buffer returned by the OS. It must not be saved,
// logged or passed to unrelated components. The decoder is intentionally
// dormant until explicit device/session setup and a validated descriptor.
type rawTouchpadPacket struct {
	Device            uint64
	InputCode         uint64
	ReportSize, Count int
	Data              []byte
}

func (p rawTouchpadPacket) Report(i int) []byte {
	if i < 0 || i >= p.Count || p.ReportSize <= 0 || p.Count <= 0 {
		return nil
	}
	if p.Count > len(p.Data)/p.ReportSize {
		return nil
	}
	return p.Data[i*p.ReportSize : (i+1)*p.ReportSize]
}

// RAWINPUTHEADER and RAWHID on Windows amd64 are 24 and 8 bytes before
// bRawData. Use explicit little-endian fields, not unchecked unsafe casts.
// A zero/missing device handle cannot support descriptor validation.
func decodeRawTouchpadPacketAMD64(buf []byte) (rawTouchpadPacket, error) {
	const header = 32
	bad := func() (rawTouchpadPacket, error) {
		return rawTouchpadPacket{}, errors.New("invalid or unsupported raw HID packet")
	}
	if len(buf) < header || len(buf) > rawTouchpadMaxPacket || binary.LittleEndian.Uint32(buf[0:4]) != 2 || binary.LittleEndian.Uint32(buf[4:8]) != uint32(len(buf)) {
		return bad()
	}
	device := binary.LittleEndian.Uint64(buf[8:16])
	code := binary.LittleEndian.Uint64(buf[16:24])
	size := binary.LittleEndian.Uint32(buf[24:28])
	count := binary.LittleEndian.Uint32(buf[28:32])
	if device == 0 || code > 1 || size == 0 || size > rawTouchpadMaxReport || count == 0 || count > rawTouchpadMaxReports {
		return bad()
	}
	n := uint64(size) * uint64(count)
	if n != uint64(len(buf)-header) {
		return bad()
	}
	return rawTouchpadPacket{Device: device, InputCode: code, ReportSize: int(size), Count: int(count), Data: buf[header:]}, nil
}
