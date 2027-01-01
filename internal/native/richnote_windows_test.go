//go:build windows && amd64

package native

import (
	"testing"
	"unsafe"
)

func TestRichEditABISizes(t *testing.T) {
	if unsafe.Offsetof(richEditStream{}.Callback) != 12 || unsafe.Offsetof(richGetText{}.DefaultChar) != 12 {
		t.Fatal("RichEdit ABI requires packed x64 pointers")
	}
	if n := unsafe.Sizeof(richCharFormat{}); n != 116 {
		t.Fatalf("CHARFORMAT2W size=%d", n)
	}
	if n := unsafe.Sizeof(richParaFormat{}); n != 188 {
		t.Fatalf("PARAFORMAT2 size=%d", n)
	}
	if n := unsafe.Sizeof(richEditStream{}); n != 20 {
		t.Fatalf("EDITSTREAM size=%d", n)
	}
	if n := unsafe.Sizeof(richGetText{}); n != 28 {
		t.Fatalf("GETTEXTEX size=%d", n)
	}
}
