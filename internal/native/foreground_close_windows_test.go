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

func TestBrutalSearchAndCloseMaskHonorsRegistrationsAndOverrides(t *testing.T) {
	s := model.New(t.TempDir())
	h := &host{state: s, shortcutRegs: map[int]hotkeyChoice{}}
	if got := h.brutalShortcutMask(); got&(model.ShellChordSearch|model.ShellChordClose) != 0 {
		t.Fatal("disabled shortcut mask includes search or close")
	}
	s.ShortcutsEnabled = true
	mask := h.brutalShortcutMask()
	if mask&model.ShellChordSearch == 0 || mask&model.ShellChordClose == 0 {
		t.Fatal("default aliases missing")
	}
	var closeIndex, filesIndex int
	for i, v := range winGoHotkeys {
		if v.action == "close-window" {
			closeIndex = i
		}
		if v.action == "files" {
			filesIndex = i
		}
	}
	h.shortcutRegs[closeIndex] = hotkeyChoice{"Win + Q", hkWin, 'Q'}
	h.shortcutRegs[filesIndex] = hotkeyChoice{"Win + S", hkWin, 'S'}
	if got := h.brutalShortcutMask(); got&(model.ShellChordSearch|model.ShellChordClose) != 0 {
		t.Fatal("native chord intercepted")
	}
	h.shortcutRegs = map[int]hotkeyChoice{}
	s.ShortcutOverrides = map[string]model.ShortcutChord{"Search": {Mods: 3, Key: 'J'}, "Close window": {Mods: 3, Key: 'K'}}
	if got := h.brutalShortcutMask(); got&(model.ShellChordSearch|model.ShellChordClose) != 0 {
		t.Fatal("custom shortcut overwritten")
	}
}
