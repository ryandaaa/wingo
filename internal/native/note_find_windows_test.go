//go:build windows && amd64

package native

import (
	"runtime"
	"strings"
	"testing"
	"unicode/utf16"
	"unsafe"

	"golang.org/x/sys/windows"
)

func TestRichEditUnicodeFindPreservesNote(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	cls, _ := windows.UTF16PtrFromString("STATIC")
	parent, _, e := pCreate.Call(0, uintptr(unsafe.Pointer(cls)), 0, 0x00CF0000, 0, 0, 400, 300, 0, 0, 0, 0)
	if parent == 0 {
		t.Fatalf("create hidden parent: %v", e)
	}
	defer pDestroyWindow.Call(parent)
	body, err := createRichNoteBody(parent, 29)
	if err != nil {
		t.Fatal(err)
	}
	defer body.close()
	defer pDestroyWindow.Call(body.hwnd)
	if e := body.load("Alpha 😀 alpha ALPHA", ""); e != nil {
		t.Fatal(e)
	}
	before := body.plain()
	length := body.findLength()
	first, ok := body.findRange("alpha", 0, -1, true)
	if !ok || first.A != 0 || first.B != 5 {
		t.Fatalf("first range %+v %v", first, ok)
	}
	second, ok := body.findRange("ALPHA", first.B, -1, true)
	if !ok || second.A <= first.B || second.B > length {
		t.Fatalf("next range %+v", second)
	}
	third, ok := body.findRange("alpha", length, 0, false)
	if !ok || third.A <= second.A || third.B > length {
		t.Fatalf("previous range %+v", third)
	}
	units := body.textUnits()
	for _, r := range []richRange{first, second, third} {
		if int(r.B) > len(units) || !strings.EqualFold(string(utf16.Decode(units[r.A:r.B])), "alpha") {
			t.Fatalf("UTF16 range %+v", r)
		}
	}
	body.selectRange(second)
	if got := body.selection(); got != second || body.plain() != before {
		t.Fatalf("selection changed note: %+v", got)
	}
	if _, ok := body.findRange("not present", 0, -1, true); ok {
		t.Fatal("false match")
	}
}
