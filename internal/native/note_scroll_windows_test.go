//go:build windows && amd64

package native

import (
	"runtime"
	"strings"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
)

func TestRichEditNativeOneLineScrollKeepsSelection(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	cls, _ := windows.UTF16PtrFromString("STATIC")
	parent, _, e := pCreate.Call(0, uintptr(unsafe.Pointer(cls)), 0, 0x00cf0000, 0, 0, 400, 300, 0, 0, 0, 0)
	if parent == 0 {
		t.Fatal(e)
	}
	defer pDestroyWindow.Call(parent)
	body, err := createRichNoteBody(parent, 33)
	if err != nil {
		t.Fatal(err)
	}
	defer body.close()
	defer pDestroyWindow.Call(body.hwnd)
	pSetWindowPos.Call(body.hwnd, 0, 0, 0, 380, 240, 0x14)
	text := strings.Repeat("A long note line.\r\n", 90)
	if err := body.load(text, ""); err != nil {
		t.Fatal(err)
	}
	body.selectRange(richRange{A: 0, B: 4})
	before := body.plain()
	q := point{}
	pSendNote.Call(body.hwnd, 0x04de, 0, uintptr(unsafe.Pointer(&q)))
	line, _, _ := pSendNote.Call(body.hwnd, 0x00ce, 0, 0)
	pSendNote.Call(body.hwnd, 0x00b6, 0, 1)
	after, _, _ := pSendNote.Call(body.hwnd, 0x00ce, 0, 0)
	if after != line+1 {
		t.Fatalf("first visible line: %d -> %d", line, after)
	}
	if body.selection() != (richRange{A: 0, B: 4}) || body.plain() != before {
		t.Fatal("scroll changed text or selection")
	}
}
