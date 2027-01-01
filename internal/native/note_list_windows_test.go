//go:build windows && amd64

package native

import (
	"golang.org/x/sys/windows"
	"runtime"
	"strings"
	"testing"
	"unsafe"
)

func TestRichEditOrderedListMixedBreaksPreservesText(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	cls, _ := windows.UTF16PtrFromString("STATIC")
	parent, _, e := pCreate.Call(0, uintptr(unsafe.Pointer(cls)), 0, 0x00CF0000, 0, 0, 400, 300, 0, 0, 0, 0)
	if parent == 0 {
		t.Fatalf("create hidden parent: %v", e)
	}
	defer pDestroyWindow.Call(parent)
	r, e2 := createRichNoteBody(parent, 29)
	if e2 != nil {
		t.Fatal(e2)
	}
	defer r.close()
	defer pDestroyWindow.Call(r.hwnd)
	// Mixed hard and explicit soft paragraph breaks, plus a bold marker and
	// deliberately bold visible text which must not be cleared.
	fixture := "{\\rtf1\\ansi \\b Heading\\b0\\par Pekanbaru\\b\\par\\b0 Samarinda\\line Jakarta\\par \\b Padang\\b0\\par Outside}"
	if e := r.load("", fixture); e != nil {
		t.Fatal(e)
	}
	before := r.plain()
	first, ok := r.findRange("Pekanbaru", 0, -1, true)
	if !ok {
		t.Fatal("first")
	}
	last, ok := r.findRange("Padang", 0, -1, true)
	if !ok {
		t.Fatal("last")
	}
	sel := richRange{first.A, last.B}
	r.selectRange(sel)
	if !r.toggleList(2) {
		t.Fatalf("format failed: raw %v", r.readTextUnits(4))
	}
	if r.selection() != sel {
		t.Fatal("selection changed", r.selection())
	}
	// Only line break representation may change.
	normalize := func(v string) string { return strings.ReplaceAll(strings.ReplaceAll(v, "\v", "\n"), "\u2028", "\n") }
	if normalize(r.plain()) != normalize(before) {
		t.Fatal("text changed", r.plain(), before)
	}
	for _, name := range []string{"Pekanbaru", "Samarinda", "Jakarta", "Padang"} {
		at, ok := r.findRange(name, 0, -1, true)
		if !ok {
			t.Fatal(name)
		}
		r.selectRange(at)
		p := r.paragraph()
		if p.Numbering != 2 || p.Mask&pfmNumbering == 0 {
			t.Fatalf("%s not numbered: %+v", name, p)
		}
		cf := r.format()
		if (cf.Effects&cfmBold != 0) != (name == "Padang") {
			t.Fatalf("%s style changed %+v", name, cf)
		}
	}
	for _, name := range []string{"Heading", "Outside"} {
		at, _ := r.findRange(name, 0, -1, true)
		r.selectRange(at)
		if r.paragraph().Numbering != 0 {
			t.Fatal("unselected paragraph changed", name)
		}
	}
	if _, e := r.readRTF(); e != nil {
		t.Fatal("list does not serialize", e)
	}
	r.selectRange(sel)
	if !r.toggleList(2) {
		t.Fatal("cannot remove list")
	}
}
