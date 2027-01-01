//go:build windows

package native

import (
	"errors"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
	"testing"
)

func TestFixedRecoveryRecordBounds(t *testing.T) {
	for _, size := range []int{12, 33} {
		_, pending, e := fixedRecoveryRecord(size, func(b []byte) (int, uint32, error) {
			if len(b) != size {
				t.Fatal("wrong fixed allocation")
			}
			return 10 << 20, registry.BINARY, windows.ERROR_MORE_DATA
		})
		if !pending || e == nil {
			t.Fatal("oversized journal accepted", pending, e)
		}
		_, pending, e = fixedRecoveryRecord(size, func([]byte) (int, uint32, error) { return size, registry.SZ, nil })
		if !pending || e == nil {
			t.Fatal("wrong registry type accepted")
		}
		_, pending, e = fixedRecoveryRecord(size, func([]byte) (int, uint32, error) { return 0, 0, registry.ErrNotExist })
		if pending || e != nil {
			t.Fatal("missing journal not recognized")
		}
		got, pending, e := fixedRecoveryRecord(size, func(b []byte) (int, uint32, error) { b[0] = 7; return len(b), registry.BINARY, nil })
		if !pending || e != nil || len(got) != size || got[0] != 7 {
			t.Fatal("exact record rejected")
		}
	}
	if _, _, e := fixedRecoveryRecord(1000, func([]byte) (int, uint32, error) {
		t.Fatal("unbounded allocation")
		return 0, 0, errors.New("unexpected")
	}); e == nil {
		t.Fatal("oversized expected read accepted")
	}
}
