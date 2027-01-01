//go:build windows

package native

import (
	"github.com/ryandaaa/wingo/internal/model"
	"testing"
)

func TestForegroundCloseExactWindowOnly(t *testing.T) {
	id := model.WindowIdentity{PID: 1, TID: 2, ProcessStarted: 3, Class: "ApplicationWindow", Path: `C:\apps\example.exe`}
	w := windowApp{Handle: 10, Title: "Example", Identity: id}
	w.Token = id.Token(10, w.Title)
	other := w
	other.Handle = 11
	other.Token = id.Token(11, other.Title)
	if raw, ok := foregroundCloseTarget(10, 99, []windowApp{other, w}); !ok || raw != model.WindowActionTarget(10, w.Token) {
		t.Fatal("exact foreground target unavailable")
	}
	for _, fg := range []uintptr{0, 99, 12} {
		if _, ok := foregroundCloseTarget(fg, 99, []windowApp{w, other}); ok {
			t.Fatal("guessed target", fg)
		}
	}
	stale := w
	stale.Title = "Changed"
	if _, ok := foregroundCloseTarget(10, 99, []windowApp{stale}); ok {
		t.Fatal("stale title accepted")
	}
	for _, class := range []string{"Shell_TrayWnd", "Shell_SecondaryTrayWnd", "Progman", "WorkerW", "#32768"} {
		v := w
		v.Identity.Class = class
		v.Token = v.Identity.Token(10, v.Title)
		if _, ok := foregroundCloseTarget(10, 99, []windowApp{v}); ok {
			t.Fatal("protected surface accepted", class)
		}
	}
}
