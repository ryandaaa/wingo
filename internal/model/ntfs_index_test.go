package model

import (
	"context"
	"encoding/binary"
	"path/filepath"
	"testing"
	"unicode/utf16"
)

func TestNTFSParserAndResolution(t *testing.T) {
	u := binary.LittleEndian
	buf := make([]byte, 8)
	u.PutUint64(buf, 123)
	name := func(id, parent uint64, attr uint32, n string) {
		units := utf16.Encode([]rune(n))
		size := (60 + len(units)*2 + 7) &^ 7
		r := make([]byte, size)
		u.PutUint32(r, uint32(size))
		u.PutUint16(r[4:], 2)
		u.PutUint64(r[8:], id)
		u.PutUint64(r[16:], parent)
		u.PutUint32(r[52:], attr)
		u.PutUint16(r[56:], uint16(len(units)*2))
		u.PutUint16(r[58:], 60)
		for i, x := range units {
			u.PutUint16(r[60+i*2:], x)
		}
		buf = append(buf, r...)
	}
	name(10, 5, 16, "Documents")
	name(11, 10, 0, "report.pdf")
	name(12, 10, 0x400, "link")
	name(13, 12, 0, "secret.txt")
	name(14, 15, 16, "Loop")
	name(15, 14, 16, "Loop2")
	next, items, e := ParseNTFSNames(buf)
	if next != 123 || e != nil || len(items) != 6 {
		t.Fatal(next, items, e)
	}
	records := map[uint64]NTFSName{}
	for _, v := range items {
		records[v.ID] = v
	}
	idx := ResolveNTFSIndex(context.Background(), t.TempDir(), records, nil, 100, nil)
	if len(idx.Entries) != 2 || len(idx.Query("*.pdf", 10)) != 1 {
		t.Fatal(idx)
	}
	if len(ResolveNTFSIndex(context.Background(), t.TempDir(), records, IndexExcludeRules("Documents"), 100, nil).Entries) != 0 {
		t.Fatal("excluded base escaped")
	}
	if _, _, e := ParseNTFSNames(buf[:len(buf)-1]); e == nil {
		t.Fatal("truncated record accepted")
	}
	if !IndexExcluded(filepath.Join("C:", "Windows", "$Recycle.Bin", "a"), nil) {
		t.Fatal("private metadata path escaped")
	}
}

func TestNTFSChangesRemoveOldNames(t *testing.T) {
	m := map[uint64]NTFSName{10: {ID: 10, Name: "old.txt"}, 20: {ID: 20, Name: "delete.txt"}}
	ApplyNTFSChanges(m, []NTFSName{{ID: 10, Name: "old.txt", Reason: 0x1000}, {ID: 10, Name: "new.txt", Parent: 5, Reason: 0x2000}, {ID: 20, Name: "delete.txt", Reason: 0x200}})
	if len(m) != 1 || m[10].Name != "new.txt" {
		t.Fatal(m)
	}
}
