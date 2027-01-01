//go:build windows

package native

import (
	"os"
	"runtime"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
)

const testStockExplorerPath = `C:\Windows\explorer.exe`
const testWinGoTrayPath = `C:\Users\tester\WinGo\WinGo-stage-0123456789abcdef.exe`

func stockTrayFixture(hwnd uintptr, class string, pid uint32, started uint64, path string) stockTrayObservedWindow {
	return stockTrayObservedWindow{HWND: hwnd, Class: class, PID: pid, Identity: windowProcessIdentity{Started: started, Path: path}, Verified: true, Medium: true}
}

func TestStockTrayIdentityClassification(t *testing.T) {
	explorer := stockTrayFixture(101, stockTrayClassPrimary, 10, 500, testStockExplorerPath)
	secondary := stockTrayFixture(102, stockTrayClassSecondary, 10, 500, testStockExplorerPath)
	shell := stockTrayFixture(99, "progman", 10, 500, testStockExplorerPath)
	winGo := stockTrayFixture(303, stockTrayClassPrimary, 45, 800, testWinGoTrayPath)
	own := &stockTrayHostIdentity{HWND: winGo.HWND, PID: winGo.PID, Identity: winGo.Identity}
	cases := []struct {
		name     string
		shell    stockTrayObservedWindow
		trays    []stockTrayObservedWindow
		pin      *stockTrayHostIdentity
		state    stockTrayIdentityState
		hostSeen bool
	}{
		{"nothing is absent", stockTrayObservedWindow{}, nil, nil, stockTrayIdentityAbsent, false},
		{"stock exact shell and two trays", shell, []stockTrayObservedWindow{secondary, explorer}, nil, stockTrayIdentityPresent, false},
		{"own only is stock absent", stockTrayObservedWindow{}, []stockTrayObservedWindow{winGo}, own, stockTrayIdentityAbsent, true},
		{"stock restarted while own present", shell, []stockTrayObservedWindow{winGo, secondary, explorer}, own, stockTrayIdentityPresent, true},
		{"own gone before restore", stockTrayObservedWindow{}, nil, own, stockTrayIdentityAbsent, false},
		{"unregistered own lookalike", stockTrayObservedWindow{}, []stockTrayObservedWindow{winGo}, nil, stockTrayIdentityUnknown, false},
		{"lookalike alongside stock", shell, []stockTrayObservedWindow{winGo, explorer}, nil, stockTrayIdentityUnknown, false},
		{"secondary without primary", stockTrayObservedWindow{}, []stockTrayObservedWindow{secondary}, nil, stockTrayIdentityUnknown, false},
		{"taskbar without shell", stockTrayObservedWindow{}, []stockTrayObservedWindow{explorer}, nil, stockTrayIdentityUnknown, false},
		{"shell without taskbar", shell, nil, nil, stockTrayIdentityUnknown, false},
		{"shell points to fake host", winGo, []stockTrayObservedWindow{winGo}, own, stockTrayIdentityUnknown, true},
		{"shell distinct process same image", stockTrayFixture(99, "progman", 11, 500, testStockExplorerPath), []stockTrayObservedWindow{explorer}, nil, stockTrayIdentityUnknown, false},
		{"shell reused PID", stockTrayFixture(99, "progman", 10, 501, testStockExplorerPath), []stockTrayObservedWindow{explorer}, nil, stockTrayIdentityUnknown, false},
		{"secondary different process", shell, []stockTrayObservedWindow{explorer, stockTrayFixture(105, stockTrayClassSecondary, 11, 500, testStockExplorerPath)}, nil, stockTrayIdentityUnknown, false},
		{"two stock primaries", shell, []stockTrayObservedWindow{explorer, stockTrayFixture(103, stockTrayClassPrimary, 10, 500, testStockExplorerPath)}, nil, stockTrayIdentityUnknown, false},
		{"duplicate HWND", shell, []stockTrayObservedWindow{explorer, explorer}, nil, stockTrayIdentityUnknown, false},
		{"attempt to pin stock", shell, []stockTrayObservedWindow{explorer}, &stockTrayHostIdentity{HWND: explorer.HWND, PID: explorer.PID, Identity: explorer.Identity}, stockTrayIdentityUnknown, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := classifyStockTrayIdentity(testStockExplorerPath, c.shell, c.trays, c.pin)
			if got.State != c.state || got.HostSeen != c.hostSeen {
				t.Fatalf("state=%v hostSeen=%v; want %v %v", got.State, got.HostSeen, c.state, c.hostSeen)
			}
			if c.state == stockTrayIdentityPresent {
				if got.Tray != explorer.HWND || got.Shell != shell.HWND || got.PID != explorer.PID || got.Identity != explorer.Identity {
					t.Fatalf("wrong stock identity: %+v", got)
				}
			} else if got.Tray != 0 || got.PID != 0 || got.Shell != 0 || got.Identity != (windowProcessIdentity{}) {
				t.Fatalf("non-present result exposed a stock identity: %+v", got)
			}
		})
	}
}

func TestStockTrayIdentityRejectsUnpinnedOrChangedHost(t *testing.T) {
	base := stockTrayFixture(303, stockTrayClassPrimary, 45, 800, testWinGoTrayPath)
	own := &stockTrayHostIdentity{HWND: base.HWND, PID: base.PID, Identity: base.Identity}
	for name, modify := range map[string]func(*stockTrayObservedWindow){
		"changed HWND":             func(w *stockTrayObservedWindow) { w.HWND++ },
		"changed PID":              func(w *stockTrayObservedWindow) { w.PID++ },
		"reused PID creation":      func(w *stockTrayObservedWindow) { w.Identity.Started++ },
		"different file same name": func(w *stockTrayObservedWindow) { w.Identity.Path = `C:\evil\WinGo-stage-0123456789abcdef.exe` },
		"secondary class":          func(w *stockTrayObservedWindow) { w.Class = stockTrayClassSecondary },
		"unverified PID":           func(w *stockTrayObservedWindow) { w.Verified = false },
		"not ordinary medium":      func(w *stockTrayObservedWindow) { w.Medium = false },
		"relative image path":      func(w *stockTrayObservedWindow) { w.Identity.Path = "WinGo.exe" },
	} {
		t.Run(name, func(t *testing.T) {
			mutated := base
			modify(&mutated)
			if got := classifyStockTrayIdentity(testStockExplorerPath, stockTrayObservedWindow{}, []stockTrayObservedWindow{mutated}, own); got.State != stockTrayIdentityUnknown || got.HostSeen {
				t.Fatalf("unexpected host exclusion: %+v", got)
			}
		})
	}
	// Another tray of the same process is not its exact pinned HWND.
	second := base
	second.HWND++
	got := classifyStockTrayIdentity(testStockExplorerPath, stockTrayObservedWindow{}, []stockTrayObservedWindow{base, second}, own)
	if got.State != stockTrayIdentityUnknown || !got.HostSeen {
		t.Fatalf("same-process lookalike must be unknown: %+v", got)
	}
}

func TestStockTrayIdentityReadOnlyWindowProbe(t *testing.T) {
	// The native probe itself can be tested with a disposable hidden STATIC
	// popup. Do not register "Shell_TrayWnd" in someone's desktop even in a
	// fixture: doing so could divert their actual Shell_NotifyIcon requests.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	cls, err := windows.UTF16PtrFromString("STATIC")
	if err != nil {
		t.Fatal(err)
	}
	hwnd, _, _ := pCreate.Call(0, uintptr(unsafe.Pointer(cls)), 0, 0x80000000, 0, 0, 1, 1, 0, 0, 0, 0)
	if hwnd == 0 {
		t.Skip("ordinary hidden test window unavailable")
	}
	defer func() {
		if hwnd != 0 {
			pDestroyWindow.Call(hwnd)
		}
	}()
	w := readStockTrayObservedWindow(hwnd, "static")
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if !w.Verified || w.PID != windows.GetCurrentProcessId() || w.Identity.Started == 0 || !stockTrayPathEqual(w.Identity.Path, exe) {
		t.Fatalf("live own-process identity not observed: %+v", w)
	}
	if w.Medium != ordinaryTrayToken(windows.GetCurrentProcessToken()) {
		t.Fatalf("medium classification inconsistent: %+v", w)
	}
	if got := readStockTrayObservedWindow(hwnd, stockTrayClassPrimary); got.Verified {
		t.Fatal("claimed class accepted without matching actual window")
	}
	old := hwnd
	if ret, _, _ := pDestroyWindow.Call(hwnd); ret == 0 {
		t.Fatal("fixture destroy failed")
	}
	hwnd = 0
	if got := readStockTrayObservedWindow(old, "static"); got.Verified {
		t.Fatal("destroyed HWND still verified")
	}
}

func TestStockTrayIdentitySameObservationRequiresExactSet(t *testing.T) {
	a := stockTrayIdentityObservation{shell: stockTrayFixture(99, "progman", 10, 500, testStockExplorerPath), trays: []stockTrayObservedWindow{
		stockTrayFixture(101, stockTrayClassPrimary, 10, 500, testStockExplorerPath),
	}}
	b := stockTrayIdentityObservation{shell: a.shell, trays: append([]stockTrayObservedWindow(nil), a.trays...)}
	if !sameStockTrayIdentityObservation(a, b) {
		t.Fatal("unchanged snapshot rejected")
	}
	b.trays[0].Identity.Started++
	if sameStockTrayIdentityObservation(a, b) {
		t.Fatal("reused handle/process accepted as unchanged")
	}
	b.trays = nil
	if sameStockTrayIdentityObservation(a, b) {
		t.Fatal("changed number of trays accepted")
	}
}
