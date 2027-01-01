//go:build windows && amd64

package native

import (
	"testing"
	"unsafe"
)

func TestNativeDropABI(t *testing.T) {
	var f dropFormat
	var m dropMedium
	if unsafe.Sizeof(f) != 32 || unsafe.Offsetof(f.Target) != 8 || unsafe.Offsetof(f.Aspect) != 16 || unsafe.Offsetof(f.Index) != 20 || unsafe.Offsetof(f.Tymed) != 24 {
		t.Fatal("FORMATETC ABI")
	}
	if unsafe.Sizeof(m) != 24 || unsafe.Offsetof(m.Handle) != 8 || unsafe.Offsetof(m.Release) != 16 {
		t.Fatal("STGMEDIUM ABI")
	}
	if dropFormatHDROP().Format != 15 || dropFormatHDROP().Tymed != 1 {
		t.Fatal("CF_HDROP TYMED_HGLOBAL")
	}
}
