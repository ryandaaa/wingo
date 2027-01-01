package model

import (
	"bytes"
	"encoding/binary"
	"io"
)

// Minimal EXIF orientation reader. Reads only the bounded JPEG header.
func jpegOrientation(r io.Reader) (int, bool) {
	b, _ := io.ReadAll(io.LimitReader(r, 1<<20))
	if len(b) < 4 || b[0] != 0xff || b[1] != 0xd8 {
		return 0, false
	}
	at := 2
	for at+4 <= len(b) {
		if b[at] != 0xff {
			return 0, false
		}
		marker := b[at+1]
		at += 2
		if marker == 0xd9 || marker == 0xda {
			return 0, false
		}
		if marker == 0xff {
			at--
			continue
		}
		n := int(binary.BigEndian.Uint16(b[at : at+2]))
		if n < 2 || at+n > len(b) {
			return 0, false
		}
		data := b[at+2 : at+n]
		at += n
		if marker != 0xe1 || !bytes.HasPrefix(data, []byte("Exif\x00\x00")) {
			continue
		}
		t := data[6:]
		if len(t) < 8 {
			return 0, false
		}
		var order binary.ByteOrder
		if string(t[:2]) == "II" {
			order = binary.LittleEndian
		} else if string(t[:2]) == "MM" {
			order = binary.BigEndian
		} else {
			return 0, false
		}
		if order.Uint16(t[2:4]) != 42 {
			return 0, false
		}
		off := int(order.Uint32(t[4:8]))
		if off < 0 || off > len(t)-2 {
			return 0, false
		}
		count := int(order.Uint16(t[off : off+2]))
		off += 2
		for i := 0; i < count && off+12 <= len(t); i++ {
			e := t[off : off+12]
			off += 12
			if order.Uint16(e[:2]) != 0x0112 || order.Uint16(e[2:4]) != 3 || order.Uint32(e[4:8]) != 1 {
				continue
			}
			switch order.Uint16(e[8:10]) {
			case 2:
				return 0, true
			case 3:
				return 2, false
			case 4:
				return 2, true
			case 5:
				return 1, true
			case 6:
				return 1, false
			case 7:
				return 3, true
			case 8:
				return 3, false
			}
			return 0, false
		}
	}
	return 0, false
}
