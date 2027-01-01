//go:build windows

package native

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
	"unsafe"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// Restricted machine-wide lease; never changes Winlogon Shell, startup,
// services, other registry settings, or starts arbitrary elevated commands.
const shellRestartPath = `SOFTWARE\Microsoft\Windows NT\CurrentVersion\Winlogon`
const shellRestartName = "AutoRestartShell"
const shellRecoveryPath = `SOFTWARE\WinGoBloomRecovery`
const shellRecoveryName = "PendingAutoRestartShell"
const shellRecoveryMutex = `Global\WinGoBloomRecoveryLease-v1`

var pRecoveryFlush = windows.NewLazySystemDLL("advapi32.dll").NewProc("RegFlushKey")

type restartRegistryStore struct{ setting registry.Key }

func openRestartRegistryStore(write bool) (restartRegistryStore, error) {
	access := uint32(registry.QUERY_VALUE | registry.WOW64_64KEY)
	if write {
		access |= registry.SET_VALUE
	}
	k, e := registry.OpenKey(registry.LOCAL_MACHINE, shellRestartPath, access)
	return restartRegistryStore{k}, e
}
func flushRecoveryKey(k registry.Key) error {
	r, _, _ := pRecoveryFlush.Call(uintptr(k))
	if r != 0 {
		return windows.Errno(r)
	}
	return nil
}
func (s restartRegistryStore) ReadSetting() (model.ShellRestartValue, error) {
	n, typ, e := s.setting.GetIntegerValue(shellRestartName)
	if errors.Is(e, registry.ErrNotExist) {
		return model.ShellRestartValue{}, nil
	}
	if e != nil {
		return model.ShellRestartValue{}, e
	}
	if typ != registry.DWORD || n > 0xffffffff {
		return model.ShellRestartValue{}, errors.New("AutoRestartShell is not a DWORD; no changes made")
	}
	return model.ShellRestartValue{Present: true, DWORD: uint32(n)}, nil
}
func (s restartRegistryStore) FlushSetting() error { return flushRecoveryKey(s.setting) }
func (s restartRegistryStore) WriteSetting(v model.ShellRestartValue) error {
	var e error
	if v.Present {
		e = s.setting.SetDWordValue(shellRestartName, v.DWORD)
	} else {
		e = s.setting.DeleteValue(shellRestartName)
		if errors.Is(e, registry.ErrNotExist) {
			e = nil
		}
	}
	if e != nil {
		return e
	}
	return s.FlushSetting()
}
func (s restartRegistryStore) ReadBackup() (model.ShellRestartValue, bool, error) {
	k, e := registry.OpenKey(registry.LOCAL_MACHINE, shellRecoveryPath, registry.QUERY_VALUE|registry.WOW64_64KEY)
	if errors.Is(e, registry.ErrNotExist) {
		return model.ShellRestartValue{}, false, nil
	}
	if e != nil {
		return model.ShellRestartValue{}, false, e
	}
	defer k.Close()
	b, _, e := k.GetBinaryValue(shellRecoveryName)
	if errors.Is(e, registry.ErrNotExist) {
		return model.ShellRestartValue{}, false, nil
	}
	if e != nil {
		return model.ShellRestartValue{}, false, e
	}
	v, e := model.DecodeShellRestartBackup(b)
	return v, true, e
}
func (s restartRegistryStore) SaveBackup(v model.ShellRestartValue) error {
	k, _, e := registry.CreateKey(registry.LOCAL_MACHINE, shellRecoveryPath, registry.QUERY_VALUE|registry.SET_VALUE|registry.WOW64_64KEY)
	if e != nil {
		return e
	}
	defer k.Close()
	// Never overwrite a previous restore point. The global mutex serializes
	// WinGo processes; this recheck also guards against independently added data.
	if _, _, e := k.GetBinaryValue(shellRecoveryName); !errors.Is(e, registry.ErrNotExist) {
		return errors.New("WinGo recovery backup already exists; restore first")
	}
	if e = k.SetBinaryValue(shellRecoveryName, model.EncodeShellRestartBackup(v)); e != nil {
		return e
	}
	return flushRecoveryKey(k)
}
func (s restartRegistryStore) ClearBackup() error {
	k, e := registry.OpenKey(registry.LOCAL_MACHINE, shellRecoveryPath, registry.QUERY_VALUE|registry.SET_VALUE|registry.WOW64_64KEY)
	if errors.Is(e, registry.ErrNotExist) {
		return nil
	}
	if e != nil {
		return e
	}
	defer k.Close()
	if e = k.DeleteValue(shellRecoveryName); e != nil && !errors.Is(e, registry.ErrNotExist) {
		return e
	}
	// Retain the empty dedicated journal key; never delete unknown keys/values.
	return flushRecoveryKey(k)
}
func acquireShellRecoveryMutex() (windows.Handle, error) {
	n, _ := windows.UTF16PtrFromString(shellRecoveryMutex)
	h, e := windows.CreateMutex(nil, false, n)
	if e != nil {
		if h != 0 {
			windows.CloseHandle(h)
		}
		return 0, fmt.Errorf("Another WinGo registry recovery may be active: %w", e)
	}
	return h, nil
}

// UAC starts only this exact same executable with fixed internal arguments.
// The actual WinGo shell and its apps always remain unelevated.
func launchElevatedRecovery(args ...string) (windows.Handle, error) {
	exe, e := os.Executable()
	if e != nil {
		return 0, e
	}
	verb, _ := windows.UTF16PtrFromString("runas")
	file, e := windows.UTF16PtrFromString(exe)
	if e != nil {
		return 0, e
	}
	dir, e := windows.UTF16PtrFromString(filepath.Dir(exe))
	if e != nil {
		return 0, e
	}
	escaped := make([]string, len(args))
	for i, a := range args {
		escaped[i] = windows.EscapeArg(a)
	}
	params, e := windows.UTF16PtrFromString(strings.Join(escaped, " "))
	if e != nil {
		return 0, e
	}
	x := shellExecuteInfo{Mask: 0x40 | 0x100, Verb: verb, File: file, Parameters: params, Directory: dir, Show: 1}
	x.Size = uint32(unsafe.Sizeof(x))
	r, _, callErr := pExecuteEx.Call(uintptr(unsafe.Pointer(&x)))
	runtime.KeepAlive(verb)
	runtime.KeepAlive(file)
	runtime.KeepAlive(dir)
	runtime.KeepAlive(params)
	if r == 0 || x.Process == 0 {
		return 0, fmt.Errorf("Administrator consent was canceled or unavailable: %v", callErr)
	}
	return windows.Handle(x.Process), nil
}
func verifyRecoveryParentUser(parent windows.Handle) error {
	var token windows.Token
	if e := windows.OpenProcessToken(parent, windows.TOKEN_QUERY, &token); e != nil {
		return e
	}
	defer token.Close()
	a, e := token.GetTokenUser()
	if e != nil {
		return e
	}
	b, e := windows.GetCurrentProcessToken().GetTokenUser()
	if e != nil {
		return e
	}
	if token.IsElevated() || !windows.EqualSid(a.User.Sid, b.User.Sid) {
		return errors.New("Use the same Windows user for UAC; no changes made")
	}
	return nil
}

// Only this narrow worker runs elevated. A global named mutex prevents
// multiple leases, and the original DWORD (or absence) is flushed to HKLM
// before writing zero. Never executes external programs or launches Explorer.
func RunBrutalRegistryGuard(parent uint32, started uint64, ready, stop string) (result error) {
	if !windows.GetCurrentProcessToken().IsElevated() {
		return errors.New("Recovery guard needs administrator consent")
	}
	g, e := openOverlayChildGuard(&model.State{OverlayParent: parent, OverlayStarted: started, OverlayReady: ready, OverlayStop: stop})
	if e != nil {
		return e
	}
	defer windows.CloseHandle(g.parent)
	defer windows.CloseHandle(g.stop)
	defer windows.CloseHandle(g.ready)
	if e = verifyRecoveryParentUser(g.parent); e != nil {
		return e
	}
	lock, e := acquireShellRecoveryMutex()
	if e != nil {
		return e
	}
	defer windows.CloseHandle(lock)
	if eventIsSet(g.parent) || eventIsSet(g.stop) {
		return errors.New("WinGo canceled before registry change")
	}
	// Keep stock Explorer verification as a separate fail-closed precondition.
	if _, _, e = requireStockExplorer(); e != nil {
		return e
	}
	s, e := openRestartRegistryStore(true)
	if e != nil {
		return e
	}
	defer s.setting.Close()
	if e = model.BeginShellRestartLease(s); e != nil {
		return e
	}
	defer func() {
		if e := model.RestoreShellRestartLease(s); e != nil {
			if result != nil {
				result = fmt.Errorf("%v; recovery backup retained: %w", result, e)
			} else {
				result = fmt.Errorf("Recovery backup retained: %w; run Restore WinGo settings", e)
			}
		}
	}()
	if eventIsSet(g.parent) || eventIsSet(g.stop) {
		return nil
	}
	if e = windows.SetEvent(g.ready); e != nil {
		return e
	}
	// If Windows shuts down unexpectedly the snapshot stays durable; manual
	// Restore launcher is intentionally independent of the main WinGo session.
	for {
		status, e := windows.WaitForMultipleObjects([]windows.Handle{g.parent, g.stop}, false, 500)
		if e != nil {
			return e
		}
		if status == windows.WAIT_OBJECT_0 || status == windows.WAIT_OBJECT_0+1 {
			return nil
		}
		if status != uint32(windows.WAIT_TIMEOUT) {
			return fmt.Errorf("Unexpected recovery wait status %d", status)
		}
		if v, e := s.ReadSetting(); e != nil || v != model.ShellRestartDisabled {
			return errors.New("AutoRestartShell changed while WinGo was active")
		}
	}
}

type shellRegistryGuardian struct {
	process     windows.Handle
	stop        windows.Handle
	done        chan struct{}
	monitorDone chan struct{}
}

func startBrutalRegistryGuard(pid uint32, started uint64, stopName string, stopEvent windows.Handle) (*shellRegistryGuardian, error) {
	name, ready, e := newOverlayEvent()
	if e != nil {
		return nil, e
	}
	defer windows.CloseHandle(ready)
	proc, e := launchElevatedRecovery("-brutal-registry-guard", "-overlay-parent", strconv.FormatUint(uint64(pid), 10), "-overlay-started", strconv.FormatUint(started, 10), "-overlay-ready", name, "-overlay-stop", stopName)
	if e != nil {
		return nil, e
	}
	g := &shellRegistryGuardian{process: proc, stop: stopEvent, done: make(chan struct{}), monitorDone: make(chan struct{})}
	go func() {
		defer close(g.monitorDone)
		for {
			select {
			case <-g.done:
				return
			default:
			}
			status, e := windows.WaitForSingleObject(proc, 250)
			if e != nil || status != uint32(windows.WAIT_TIMEOUT) {
				_ = windows.SetEvent(stopEvent)
				return
			}
		}
	}()
	until := time.Now().Add(20 * time.Second)
	for time.Now().Before(until) {
		if eventIsSet(stopEvent) || eventIsSet(proc) {
			break
		}
		r, e := windows.WaitForSingleObject(ready, 100)
		if e != nil {
			break
		}
		if r == windows.WAIT_OBJECT_0 {
			if e = checkShellRegistryGuard(g); e == nil {
				return g, nil
			}
			break
		}
	}
	if e = g.finish(); e != nil {
		return nil, e
	}
	return nil, errors.New("Registry recovery guard did not become ready; Explorer was not stopped")
}
func checkShellRegistryGuard(g *shellRegistryGuardian) error {
	if g == nil || eventIsSet(g.stop) {
		return errors.New("Registry recovery guard canceled")
	}
	if status, e := windows.WaitForSingleObject(g.process, 0); e != nil || status != uint32(windows.WAIT_TIMEOUT) {
		return errors.New("Registry recovery guard exited")
	}
	s, e := openRestartRegistryStore(false)
	if e != nil {
		return e
	}
	defer s.setting.Close()
	v, e := s.ReadSetting()
	if e != nil || v != model.ShellRestartDisabled {
		return errors.New("AutoRestartShell was not verified as disabled")
	}
	if _, exists, e := s.ReadBackup(); e != nil || !exists {
		return errors.New("Registry recovery backup unavailable")
	}
	return nil
}
func (g *shellRegistryGuardian) finish() error {
	_ = windows.SetEvent(g.stop)
	close(g.done)
	<-g.monitorDone
	defer windows.CloseHandle(g.process)
	r, e := windows.WaitForSingleObject(g.process, 20000)
	if e != nil || r != windows.WAIT_OBJECT_0 {
		return errors.New("Registry restoration was not confirmed. Run Restore WinGo settings after WinGo closes")
	}
	var code uint32
	if e = windows.GetExitCodeProcess(g.process, &code); e != nil || code != 0 {
		return errors.New("Registry restoration was not confirmed. Run Restore WinGo settings")
	}
	s, e := openRestartRegistryStore(false)
	if e != nil {
		return e
	}
	defer s.setting.Close()
	if _, pending, e := s.ReadBackup(); e != nil || pending {
		return errors.New("Pending registry backup remains. Run Restore WinGo settings")
	}
	return nil
}

// Explicit standalone emergency launcher. Never clears a backup belonging to
// a currently active guard; never starts arbitrary processes as administrator.
func RestoreBrutalRegistrySettings() error {
	if !windows.GetCurrentProcessToken().IsElevated() {
		h, e := launchElevatedRecovery("-restore-shell-settings")
		if e != nil {
			return e
		}
		windows.CloseHandle(h)
		return nil
	}
	lock, e := acquireShellRecoveryMutex()
	if e != nil {
		return e
	}
	defer windows.CloseHandle(lock)
	s, e := openRestartRegistryStore(true)
	if e != nil {
		return e
	}
	defer s.setting.Close()
	if e = model.RestoreShellRestartLease(s); e != nil {
		return e
	}
	title, _ := windows.UTF16PtrFromString("WinGo recovery")
	body, _ := windows.UTF16PtrFromString("Windows AutoRestartShell setting restored (or no pending backup). If Explorer is missing, use Ctrl+Shift+Esc > Run new task > explorer.exe as your normal user.")
	brutalMessageBox.Call(0, uintptr(unsafe.Pointer(body)), uintptr(unsafe.Pointer(title)), 0x40)
	runtime.KeepAlive(title)
	runtime.KeepAlive(body)
	return nil
}

// Read-only pre/postflight report, no administrator prompt or mutation.
func CheckBrutalRegistrySettings() error {
	s, e := openRestartRegistryStore(false)
	if e != nil {
		return e
	}
	defer s.setting.Close()
	current, e := s.ReadSetting()
	if e != nil {
		return e
	}
	old, pending, e := s.ReadBackup()
	if e != nil {
		return e
	}
	describe := func(v model.ShellRestartValue) string {
		if !v.Present {
			return "absent (Windows default)"
		}
		return fmt.Sprintf("DWORD %d", v.DWORD)
	}
	msg := "Current AutoRestartShell: " + describe(current) + "\r\n"
	if pending {
		msg += "Saved original: " + describe(old) + "\r\nRecovery backup present. After WinGo exits, run Restore WinGo settings if this remains."
	} else {
		msg += "No recovery backup pending."
	}
	title, _ := windows.UTF16PtrFromString("WinGo recovery check")
	body, _ := windows.UTF16PtrFromString(msg)
	brutalMessageBox.Call(0, uintptr(unsafe.Pointer(body)), uintptr(unsafe.Pointer(title)), 0x40)
	runtime.KeepAlive(title)
	runtime.KeepAlive(body)
	return nil
}
