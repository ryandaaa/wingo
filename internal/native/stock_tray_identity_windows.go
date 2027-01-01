//go:build windows

package native

import (
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// stockTrayHostIdentity is a capability supplied by the caller's existing
// trusted launch/ownership bookkeeping, NOT by the tray wire protocol or a
// self-reported HWND/PID. A matching live ordinary-user process is required
// before the enumerator excludes even this single HWND. In particular,
// knowing an HWND, a PID or a path alone is not sufficient.
//
// Nil means that no non-Explorer tray host is authorized for exclusion.
type stockTrayHostIdentity struct {
	HWND     uintptr
	PID      uint32
	Identity windowProcessIdentity
}

type stockTrayIdentityState uint8

const (
	stockTrayIdentityUnknown stockTrayIdentityState = iota
	stockTrayIdentityAbsent
	stockTrayIdentityPresent
)

// Unknown is the fail-closed result (partial startup, suspicious lookalike,
// enumeration or identity failure). Never treat it as absent. HostSeen is
// useful for the explicit host release barrier: before starting stock
// Explorer, require Absent AND !HostSeen (and the trusted process-exit barrier
// where applicable). A Present result may still have HostSeen=true; callers
// can then distinguish an actual Explorer restart from their own host.
type stockTrayIdentitySnapshot struct {
	State    stockTrayIdentityState
	Tray     uintptr
	Shell    uintptr
	PID      uint32
	Identity windowProcessIdentity
	HostSeen bool
}

type stockTrayObservedWindow struct {
	HWND     uintptr
	Class    string
	PID      uint32
	Identity windowProcessIdentity
	Verified bool
	Medium   bool
}

const (
	stockTrayClassPrimary   = "shell_traywnd"
	stockTrayClassSecondary = "shell_secondarytraywnd"
	stockTrayMaxWindows     = 16
)

func stockTrayClass(class string) bool {
	return strings.EqualFold(class, stockTrayClassPrimary) || strings.EqualFold(class, stockTrayClassSecondary)
}

func stockTrayPathEqual(a, b string) bool {
	return a != "" && b != "" && filepath.IsAbs(a) && filepath.IsAbs(b) &&
		strings.EqualFold(filepath.Clean(a), filepath.Clean(b))
}

func stockTrayProcessEqual(a, b stockTrayObservedWindow) bool {
	return a.Verified && b.Verified && a.PID != 0 && a.PID == b.PID &&
		a.Identity.Started != 0 && a.Identity.Started == b.Identity.Started &&
		stockTrayPathEqual(a.Identity.Path, b.Identity.Path)
}

func validStockTrayObservation(w stockTrayObservedWindow) bool {
	return w.HWND != 0 && w.Verified && w.PID != 0 && w.Identity.Started != 0 &&
		filepath.IsAbs(w.Identity.Path)
}

func validExpectedTrayHost(expected *stockTrayHostIdentity, stockPath string) bool {
	return expected == nil || (expected.HWND != 0 && expected.PID != 0 &&
		expected.Identity.Started != 0 && filepath.IsAbs(expected.Identity.Path) &&
		!stockTrayPathEqual(expected.Identity.Path, stockPath))
}

func matchesExpectedTrayHost(w stockTrayObservedWindow, expected *stockTrayHostIdentity) bool {
	return expected != nil && w.Class == stockTrayClassPrimary && validStockTrayObservation(w) && w.Medium &&
		w.HWND == expected.HWND && w.PID == expected.PID && w.Identity.Started == expected.Identity.Started &&
		stockTrayPathEqual(w.Identity.Path, expected.Identity.Path)
}

// classifyStockTrayIdentity is a pure decision over native observations. No
// read of a caller's claimed PID can confer verification; Verified is set
// only by readStockTrayObservedWindow below. All non-pinned lookalikes
// (including a second primary or an isolated secondary, whether visible or
// hidden) make the result unknown.
func classifyStockTrayIdentity(stockPath string, shell stockTrayObservedWindow, trays []stockTrayObservedWindow, expected *stockTrayHostIdentity) stockTrayIdentitySnapshot {
	var out stockTrayIdentitySnapshot
	if !filepath.IsAbs(stockPath) || !validExpectedTrayHost(expected, stockPath) || len(trays) > stockTrayMaxWindows {
		return out
	}
	var primary stockTrayObservedWindow
	var secondaries []stockTrayObservedWindow
	seen := make(map[uintptr]bool, len(trays))
	unknown := false
	for _, w := range trays {
		w.Class = strings.ToLower(w.Class)
		if !stockTrayClass(w.Class) || !validStockTrayObservation(w) || seen[w.HWND] {
			unknown = true
			continue
		}
		seen[w.HWND] = true
		if matchesExpectedTrayHost(w, expected) {
			out.HostSeen = true
			continue
		}
		if !stockTrayPathEqual(w.Identity.Path, stockPath) {
			unknown = true
			continue
		}
		if w.Class == stockTrayClassPrimary {
			if primary.HWND != 0 {
				unknown = true
			} else {
				primary = w
			}
		} else {
			secondaries = append(secondaries, w)
		}
	}
	if unknown {
		return out
	}
	// GetShellWindow must actually be zero to conclude absent. A partial
	// Explorer startup or another shell's desktop is NOT absence.
	if shell.HWND == 0 && primary.HWND == 0 && len(secondaries) == 0 {
		out.State = stockTrayIdentityAbsent
		return out
	}
	// GetShellWindow is the OS's desktop window. Even a verified stock-looking
	// taskbar is insufficient unless that shell belongs to the same exact
	// Explorer process, including creation time and full executable path.
	if primary.HWND == 0 || shell.HWND == primary.HWND ||
		!validStockTrayObservation(shell) || !stockTrayPathEqual(shell.Identity.Path, stockPath) ||
		!stockTrayProcessEqual(primary, shell) ||
		(expected != nil && shell.HWND == expected.HWND) {
		return out
	}
	for _, secondary := range secondaries {
		if secondary.HWND == shell.HWND || !stockTrayProcessEqual(primary, secondary) {
			return out
		}
	}
	out.State, out.Tray, out.Shell, out.PID, out.Identity = stockTrayIdentityPresent, primary.HWND, shell.HWND, primary.PID, primary.Identity
	return out
}

type stockTrayWindowClaim struct {
	HWND  uintptr
	Class string
}
type stockTrayIdentityEnumeration struct {
	trays   []stockTrayWindowClaim
	visited int
	invalid bool
}

var stockTrayIdentityEnumerations callbackRegistry[stockTrayIdentityEnumeration]
var stockTrayIdentityEnumCallback = syscall.NewCallback(func(hwnd, token uintptr) uintptr {
	ctx, ok := stockTrayIdentityEnumerations.get(token)
	if !ok || ctx.invalid {
		return 0
	}
	ctx.visited++
	// Bounded read-only enumeration. An adversarial abundance of windows
	// cannot cause us to silently ignore unknown tray windows.
	if ctx.visited > 8192 {
		ctx.invalid = true
		return 0
	}
	class := strings.ToLower(windowClass(hwnd))
	if !stockTrayClass(class) {
		return 1
	}
	if len(ctx.trays) >= stockTrayMaxWindows {
		ctx.invalid = true
		return 0
	}
	ctx.trays = append(ctx.trays, stockTrayWindowClaim{HWND: hwnd, Class: class})
	return 1
})

// Query the live process using a stable read/synchronize-only handle. Recheck
// the claimed HWND, class, and the actual creating thread after inspecting
// the token and process identity. Nothing is terminated, modified or messaged.
func readStockTrayObservedWindow(hwnd uintptr, claimedClass string) stockTrayObservedWindow {
	w := stockTrayObservedWindow{HWND: hwnd, Class: strings.ToLower(claimedClass)}
	if hwnd == 0 || w.Class == "" {
		return w
	}
	var pid uint32
	tid, _, _ := pWindowPID.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	if tid == 0 || pid == 0 || !sameSession(pid) {
		return w
	}
	w.PID = pid
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION|windows.SYNCHRONIZE, false, pid)
	if err != nil {
		return w
	}
	defer windows.CloseHandle(h)
	var c, exit, k, u windows.Filetime
	if windows.GetProcessTimes(h, &c, &exit, &k, &u) != nil {
		return w
	}
	started := uint64(c.HighDateTime)<<32 | uint64(c.LowDateTime)
	if started == 0 {
		return w
	}
	buf := make([]uint16, 1024)
	n := uint32(len(buf))
	if err := windows.QueryFullProcessImageName(h, 0, &buf[0], &n); err != nil {
		if err != windows.ERROR_INSUFFICIENT_BUFFER {
			return w
		}
		buf = make([]uint16, 32768)
		n = uint32(len(buf))
		if windows.QueryFullProcessImageName(h, 0, &buf[0], &n) != nil {
			return w
		}
	}
	if n == 0 || int(n) > len(buf) {
		return w
	}
	path := windows.UTF16ToString(buf[:n])
	if !filepath.IsAbs(path) {
		return w
	}
	var token windows.Token
	if windows.OpenProcessToken(h, windows.TOKEN_QUERY, &token) != nil {
		return w
	}
	defer token.Close()
	user, e1 := token.GetTokenUser()
	self, e2 := windows.GetCurrentProcessToken().GetTokenUser()
	if e1 != nil || e2 != nil || user.User.Sid == nil || self.User.Sid == nil ||
		!windows.EqualSid(user.User.Sid, self.User.Sid) {
		return w
	}
	medium := ordinaryTrayToken(token)
	var livePID uint32
	liveTID, _, _ := pWindowPID.Call(hwnd, uintptr(unsafe.Pointer(&livePID)))
	exists, _, _ := pIsRealWindow.Call(hwnd)
	status, e := windows.WaitForSingleObject(h, 0)
	if exists == 0 || livePID != pid || liveTID != tid || e != nil || status != uint32(windows.WAIT_TIMEOUT) ||
		!strings.EqualFold(windowClass(hwnd), w.Class) || !sameSession(pid) {
		return w
	}
	w.Identity = windowProcessIdentity{Started: started, Path: filepath.Clean(path)}
	w.Verified, w.Medium = true, medium
	return w
}

type stockTrayIdentityObservation struct {
	shell stockTrayObservedWindow
	trays []stockTrayObservedWindow
}

func observeStockTrayIdentity(expected *stockTrayHostIdentity) (stockTrayIdentityObservation, bool) {
	var out stockTrayIdentityObservation
	shell := uintptr(windows.GetShellWindow())
	if shell != 0 {
		out.shell = readStockTrayObservedWindow(shell, windowClass(shell))
	}
	ctx := &stockTrayIdentityEnumeration{}
	t := stockTrayIdentityEnumerations.add(ctx)
	defer stockTrayIdentityEnumerations.remove(t)
	if ret, _, _ := pEnumWindows.Call(stockTrayIdentityEnumCallback, t); ret == 0 || ctx.invalid {
		return out, false
	}
	foundPin := false
	for _, claim := range ctx.trays {
		out.trays = append(out.trays, readStockTrayObservedWindow(claim.HWND, claim.Class))
		if expected != nil && claim.HWND == expected.HWND {
			foundPin = true
		}
	}
	// If the pinned tray is still a tray window, it must appear in the same
	// enumeration; don't claim it has gone while traversing a changing list.
	if expected != nil && !foundPin {
		if exists, _, _ := pIsRealWindow.Call(expected.HWND); exists != 0 {
			class := windowClass(expected.HWND)
			if class == "" || stockTrayClass(class) {
				return out, false
			}
		}
	}
	if uintptr(windows.GetShellWindow()) != shell {
		return out, false
	}
	sort.Slice(out.trays, func(i, j int) bool { return out.trays[i].HWND < out.trays[j].HWND })
	return out, true
}

func sameStockTrayIdentityObservation(a, b stockTrayIdentityObservation) bool {
	if a.shell != b.shell || len(a.trays) != len(b.trays) {
		return false
	}
	for i := range a.trays {
		if a.trays[i] != b.trays[i] {
			return false
		}
	}
	return true
}

// inspectStockTray observes the current interactive desktop twice. This is
// necessarily a snapshot, not an atomic OS lease: subsequent operations
// still need their existing stable process handles, readiness checks, and
// explicit host exit barrier. A changing or unverifiable list fails closed.
func inspectStockTray(expected *stockTrayHostIdentity) stockTrayIdentitySnapshot {
	stockPath, err := stockExplorerPath()
	if err != nil || !validExpectedTrayHost(expected, stockPath) {
		return stockTrayIdentitySnapshot{}
	}
	a, ok := observeStockTrayIdentity(expected)
	if !ok {
		return stockTrayIdentitySnapshot{}
	}
	b, ok := observeStockTrayIdentity(expected)
	if !ok || !sameStockTrayIdentityObservation(a, b) {
		return stockTrayIdentitySnapshot{}
	}
	return classifyStockTrayIdentity(stockPath, b.shell, b.trays, expected)
}
