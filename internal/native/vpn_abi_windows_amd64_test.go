//go:build windows && amd64

package native

import (
	"testing"
	"unsafe"
)

var _ [6724 - int(unsafe.Sizeof(rasEntryProperties{}))]byte
var _ [int(unsafe.Sizeof(rasEntryProperties{})) - 6724]byte
var _ [608 - int(unsafe.Sizeof(rasStatus{}))]byte
var _ [int(unsafe.Sizeof(rasStatus{})) - 608]byte
var _ [48 - int(unsafe.Sizeof(rasDialDialog{}))]byte
var _ [int(unsafe.Sizeof(rasDialDialog{})) - 48]byte
var _ [1388 - int(unsafe.Sizeof(rasConnection{}))]byte
var _ [int(unsafe.Sizeof(rasConnection{})) - 1388]byte
var _ [1048 - int(unsafe.Sizeof(rasEntryName{}))]byte
var _ [int(unsafe.Sizeof(rasEntryName{})) - 1048]byte

func TestRASLayouts(t *testing.T) {
	for _, v := range []struct {
		name      string
		got, want uintptr
	}{
		{"RASENTRYNAMEW", unsafe.Sizeof(rasEntryName{}), 1048},
		{"RASCONNW", unsafe.Sizeof(rasConnection{}), 1388},
		{"RASDIALDLG", unsafe.Sizeof(rasDialDialog{}), 48},
		{"RASCONNSTATUSW", unsafe.Sizeof(rasStatus{}), 608},
		{"RASENTRYW", unsafe.Sizeof(rasEntryProperties{}), 6724},
		{"RASENTRYW.Type offset", unsafe.Offsetof(rasEntryProperties{}.Type), 3496},
	} {
		if v.got != v.want {
			t.Fatalf("%s: got %d want %d", v.name, v.got, v.want)
		}
	}
	p := rasPtr(uintptr(0x123456789abcdef0))
	if p.value() != uintptr(0x123456789abcdef0) {
		t.Fatal("packed pointer")
	}
}
