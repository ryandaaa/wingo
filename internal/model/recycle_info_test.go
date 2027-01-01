package model

import (
	"encoding/binary"
	"testing"
	"time"
	"unicode/utf16"
)

func TestRecycleInfoVersionsAndMalformed(t *testing.T) {
	for _, version := range []uint64{1, 2} {
		chars := append(utf16.Encode([]rune(`C:\Users\Example\Dokumen 😃.txt`)), 0)
		start, n := 24, 260
		if version == 2 {
			start, n = 28, len(chars)
		}
		buf := make([]byte, start+n*2)
		binary.LittleEndian.PutUint64(buf, version)
		binary.LittleEndian.PutUint64(buf[8:], 123)
		binary.LittleEndian.PutUint64(buf[16:], 116444736000000000+1700000000*10000000)
		if version == 2 {
			binary.LittleEndian.PutUint32(buf[24:], uint32(n))
		}
		for i, v := range chars {
			binary.LittleEndian.PutUint16(buf[start+i*2:], v)
		}
		got, err := ParseRecycleInfo(buf)
		if err != nil || got.Size != 123 || got.Original != `C:\Users\Example\Dokumen 😃.txt` || !got.Deleted.Equal(time.Unix(1700000000, 0)) {
			t.Fatal(got, err)
		}
		if _, err := ParseRecycleInfo(buf[:len(buf)-1]); err == nil {
			t.Fatal("accepted truncated metadata")
		}
	}
	for _, b := range [][]byte{nil, make([]byte, 30), make([]byte, 24)} {
		if _, err := ParseRecycleInfo(b); err == nil {
			t.Fatal("accepted malformed metadata")
		}
	}
}
