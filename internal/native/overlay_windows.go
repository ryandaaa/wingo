//go:build windows

package native

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
)

// Default Overlay never terminates or modifies a stock Windows window.
// Explicit experimental Brutal temporarily stops only the verified Explorer
// process after recovery preflight; neither mode changes services or registry.
const overlayEventPrefix = `Local\WinGoBloomOverlay-`

func sameSession(pid uint32) bool {
	var a, b uint32
	return windows.ProcessIdToSessionId(windows.GetCurrentProcessId(), &a) == nil && windows.ProcessIdToSessionId(pid, &b) == nil && a == b
}
func requireStockExplorer() (uint32, windowProcessIdentity, error) {
	if stageTraySessionActive() {
		obs := stageAwareStockTray()
		if obs.State == stockTrayIdentityPresent {
			return obs.PID, obs.Identity, nil
		}
		return 0, windowProcessIdentity{}, errors.New("Verified stock Explorer shell unavailable")
	}
	shell := uintptr(windows.GetShellWindow())
	tray, pid := stockShellSnapshot()
	if shell == 0 || tray == 0 || pid == 0 || !sameSession(pid) {
		return 0, windowProcessIdentity{}, errors.New("Windows Explorer desktop or taskbar is unavailable")
	}
	var shellPID uint32
	pWindowPID.Call(shell, uintptr(unsafe.Pointer(&shellPID)))
	id := processWindowIdentity(pid)
	expected, e := stockExplorerPath()
	if e != nil || shellPID != pid || id.Started == 0 || !strings.EqualFold(filepath.Clean(id.Path), filepath.Clean(expected)) {
		return 0, windowProcessIdentity{}, errors.New("Could not verify stock Windows Explorer; overlay not started")
	}
	return pid, id, nil
}
func overlayMutex(kind, device string) (windows.Handle, error) {
	name, _ := windows.UTF16PtrFromString(`Local\WinGoBloom` + kind + "-" + hex.EncodeToString([]byte(device)))
	h, err := windows.CreateMutex(nil, false, name)
	if err != nil {
		if h != 0 {
			windows.CloseHandle(h)
		}
		return 0, fmt.Errorf("WinGo %s already running or lock unavailable: %w", kind, err)
	}
	return h, nil
}
func newOverlayEvent() (string, windows.Handle, error) {
	var nonce [16]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return "", 0, err
	}
	name := overlayEventPrefix + hex.EncodeToString(nonce[:])
	p, _ := windows.UTF16PtrFromString(name)
	h, err := windows.CreateEvent(nil, 1, 0, p)
	if err != nil && h != 0 {
		windows.CloseHandle(h)
		h = 0
	}
	return name, h, err
}
func validOverlayEvent(name string) bool {
	if !strings.HasPrefix(name, overlayEventPrefix) {
		return false
	}
	suffix := strings.TrimPrefix(name, overlayEventPrefix)
	if len(suffix) != 32 {
		return false
	}
	_, err := hex.DecodeString(suffix)
	return err == nil
}

// The supervisor only owns its WinGo surfaces (two per selected display).
// Parent death or any intentional/failed child exit asks all others to close. Do not use
// a kill-on-close Job: programs opened from the dock must stay alive.
func RunOverlay(index int, dark bool) error {
	return runOverlayMode(index, dark, false, false, false, false)
}
func RunOverlayAll(dark bool) error { return runOverlayMode(0, dark, false, true, false, false) }
func RunBrutal(index int, dark bool) error {
	return runOverlayMode(index, dark, true, false, false, false)
}
func RunBrutalGuarded(index int, dark bool) error {
	return runOverlayMode(index, dark, true, false, true, false)
}
func RunBrutalGuardedAll(dark bool) error { return runOverlayMode(0, dark, true, true, true, false) }
func RunBrutalWithGestures(index int, dark, registryGuarded bool) error {
	return runOverlayMode(index, dark, true, false, registryGuarded, true)
}
func RunStagingTray(dark, gestures bool) error {
	return runOverlayMode(0, dark, true, false, true, gestures, true, true)
}
func RunStaging(dark, gestures bool) error {
	return runOverlayMode(0, dark, true, false, true, gestures, true)
}
func runOverlayMode(index int, dark, brutal, all, registryGuarded, gestureOpt bool, stagingOpt ...bool) (result error) {
	staging := len(stagingOpt) >= 1 && stagingOpt[0]
	trayCompat := staging && len(stagingOpt) == 2 && stagingOpt[1]
	if staging && (!brutal || all || !registryGuarded || index != 0) {
		return errors.New("Staging requires single-display guarded temporary shell")
	}

	if brutal && pDPIAwareness.Find() == nil {
		pDPIAwareness.Call(^uintptr(3))
	}
	if brutal && all && (!registryGuarded || gestureOpt) {
		return errors.New("Multi-display temporary shell requires the separate guarded mode without gestures")
	}
	if windows.GetCurrentProcessToken().IsElevated() {
		return errors.New("Run WinGo Overlay as your normal Windows user, not administrator")
	}
	shellPID, shellID, err := requireStockExplorer()
	if err != nil {
		return err
	}
	var brutalDisplays []monitorChoice
	if brutal {
		var e error
		brutalDisplays, _, e = readBrutalDisplayTopology(true)
		if e != nil || index != 0 || (!all && len(brutalDisplays) != 1) || (all && len(brutalDisplays) < 2) {
			return errors.New("Temporary shell requires verified scale/work area and the correct display count (one for ordinary Brutal, two to four for guarded all-displays)")
		}
		if e := verifyNoPendingBrutalRecovery(); e != nil {
			return e
		}
	}
	if brutal && !askBrutalConsent(registryGuarded, gestureOpt, all, staging, trayCompat) {
		return nil
	}
	sessionLock, err := overlayMutex("ShellSession", "current-session")
	if err != nil {
		return err
	}
	defer windows.CloseHandle(sessionLock)
	if gestureOpt {
		ok, e := runTouchpadPhysicalPreflight()
		if e != nil {
			return e
		}
		if !ok {
			return nil
		}
	}
	monitors := listMonitors()
	displays := make([]model.OverlayDisplay, 0, len(monitors))
	for _, m := range monitors {
		displays = append(displays, model.OverlayDisplay{Device: m.Device, Primary: m.Info.Flags&1 != 0})
	}
	if brutal && !sameBrutalDisplays(brutalDisplays) {
		return errors.New("Display configuration changed; Windows Explorer was not stopped")
	}
	targets, err := model.PlanOverlayDisplays(displays, index, all)
	if err != nil {
		return err
	}
	multi := len(targets) > 1
	if brutal && len(targets) != len(brutalDisplays) {
		return errors.New("Temporary shell would leave an active display uncovered")
	}
	var pixels int64
	for _, target := range targets {
		a := monitors[target.Index].Info.Monitor
		w, h := int64(a.R)-int64(a.L), int64(a.B)-int64(a.T)
		if w <= 0 || h <= 0 || w > 16384 || h > 16384 || w*h > 48_000_000 {
			return errors.New("Display size unsupported")
		}
		pixels += w * h
	}
	if multi && pixels > 48_000_000 {
		return errors.New("Combined display size exceeds this preview's safe limit")
	}
	for _, target := range targets {
		lock, e := overlayMutex("Overlay", target.Device)
		if e != nil {
			return e
		}
		defer windows.CloseHandle(lock)
	}
	stopName, stopEvent, err := newOverlayEvent()
	if err != nil {
		return err
	}
	defer windows.CloseHandle(stopEvent)
	defer windows.SetEvent(stopEvent)
	pid := windows.GetCurrentProcessId()
	self := processWindowIdentity(pid)
	if self.Started == 0 {
		return errors.New("Could not identify overlay supervisor")
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	var stage *stagingSupervisor
	activeExe := exe
	stageHash := ""
	if staging {
		stage, err = newStagingSupervisor(exe, stopName, pid, self.Started, shellPID, shellID.Started, trayCompat)
		if err != nil {
			return err
		}
		defer stage.close()
		setStageTraySession(stage.Session)
		stageHash, err = stageFileHash(exe)
		if err != nil {
			return err
		}
	}
	var armName, transitionName, topBarHiddenName string
	var arm, transitionDone, topBarHidden windows.Handle
	var beatNames, runReadyNames, desktopReadyNames []string
	var runReadyHandles []windows.Handle
	var gestureReadyName string
	var gestureReady windows.Handle
	var watchDone chan error
	var surfaceRefs []model.SurfaceProcessRef
	var workLease topBarWorkLeaseSet
	var surfaceHandles []windows.Handle
	var trayHandle windows.Handle
	var trayDone chan error
	var trayActivated windows.Handle
	var trayActivatedName string
	defer func() {
		for _, h := range surfaceHandles {
			windows.CloseHandle(h)
		}
		if trayHandle != 0 {
			windows.CloseHandle(trayHandle)
		}
	}()
	watchConsumed := false
	if brutal {
		originalArrange, metricsOK := readMinimizedArrange()
		workLease = newTopBarWorkLeaseSet(brutalDisplays)
		if !workLease.valid() {
			return errors.New("Could not verify original display work area; Explorer was not stopped")
		}
		armName, arm, err = newOverlayEvent()
		if err != nil {
			return err
		}
		defer windows.CloseHandle(arm)
		for range targets {
			name, beat, e := newOverlayEvent()
			if e != nil {
				return e
			}
			defer windows.CloseHandle(beat)
			beatNames = append(beatNames, name)
			name, runReady, e := newOverlayEvent()
			if e != nil {
				return e
			}
			defer windows.CloseHandle(runReady)
			runReadyNames = append(runReadyNames, name)
			runReadyHandles = append(runReadyHandles, runReady)
			name, desktopReady, e := newOverlayEvent()
			if e != nil {
				return e
			}
			defer windows.CloseHandle(desktopReady)
			desktopReadyNames = append(desktopReadyNames, name)
			runReadyHandles = append(runReadyHandles, desktopReady)
		}
		transitionName, transitionDone, err = newOverlayEvent()
		if err != nil {
			return err
		}
		defer windows.CloseHandle(transitionDone)
		topBarHiddenName, topBarHidden, err = newOverlayEvent()
		if err != nil {
			return err
		}
		defer windows.CloseHandle(topBarHidden)
		if gestureOpt {
			gestureReadyName, gestureReady, err = newOverlayEvent()
			if err != nil {
				return err
			}
			defer windows.CloseHandle(gestureReady)
		}
		// If the watchdog failed, the still-live supervisor also restores Explorer.
		// A successful armed run waits for the independent process before exiting.
		defer func() {
			windows.SetEvent(transitionDone)
			windows.SetEvent(stopEvent)
			if gestureOpt {
				_ = windows.ResetEvent(gestureReady)
			}
			if watchDone != nil && !watchConsumed {
				select {
				case e := <-watchDone:
					if e != nil {
						// Preserve the specific recovery cause even if a surface
						// exited first because the watchdog signaled stop.
						if result == nil {
							result = e
						} else {
							result = fmt.Errorf("%v; %w", result, e)
						}
					}
				case <-time.After(15 * time.Second):
				}
			}
			if gestureOpt {
				_ = recoverPendingTouchpad(false)
			} // restore values first, keep journal
			if eventIsSet(arm) {
				// Independent stable handles are a bounded exit barrier even
				// if the watcher itself stopped. Never delay emergency recovery
				// indefinitely or terminate a foreign process.
				if e := waitShellSurfacesGone(surfaceHandles, 3500); e != nil {
					if result == nil {
						result = e
					} else {
						result = fmt.Errorf("%v; %w", result, e)
					}
				}
				if trayHandle != 0 {
					if status, e := windows.WaitForSingleObject(trayHandle, 3500); e != nil || status != windows.WAIT_OBJECT_0 {
						if result == nil {
							result = errors.New("Experimental tray host exit not confirmed")
						}
					}
				}
				// Supervisor duplicates recovery of the session-only flag
				// if the independent watchdog closed unexpectedly.
				if metricsOK {
					setMinimizedHidden(originalArrange&model.MinimizedHideFlag != 0)
				}
				workLease.restore()
				if e := restoreStockExplorer(); e != nil {
					if result == nil {
						result = e
					} else {
						result = fmt.Errorf("%v; %w", result, e)
					}
				} else if e := workLease.verifyRestored(); e != nil && result == nil {
					result = e
				}
			}
			if gestureOpt {
				if e := recoverPendingTouchpad(true); e != nil {
					if result == nil {
						result = e
					} else {
						result = fmt.Errorf("%v; gesture recovery pending: %w", result, e)
					}
				}
			}
		}()
	}
	exits := make(chan error, 2*len(targets))
	launch := func(mode string, target model.OverlayDisplayTarget, slot int) error {
		readyName, ready, err := newOverlayEvent()
		if err != nil {
			return err
		}
		defer windows.CloseHandle(ready)
		args := []string{mode, "-monitor", strconv.Itoa(target.Index), "-overlay-device", target.Device, "-overlay-parent", strconv.FormatUint(uint64(pid), 10), "-overlay-started", strconv.FormatUint(self.Started, 10), "-overlay-ready", readyName, "-overlay-stop", stopName}
		if multi {
			args = append(args, "-overlay-multi")
			if target.Primary {
				args = append(args, "-overlay-primary")
			}
		}
		if brutal {
			activationReady := runReadyNames[slot]
			if mode == "-overlay-desktop" {
				activationReady = desktopReadyNames[slot]
			}
			args = append(args, "-overlay-brutal", "-brutal-arm", armName, "-brutal-beat", beatNames[slot], "-brutal-run-ready", activationReady, "-brutal-topbar-hidden", topBarHiddenName)
			if gestureOpt && mode == "-dock" {
				args = append(args, "-brutal-touchpad-ready", gestureReadyName)
			}
		}
		if stage != nil {
			args = append(args, "-staging-session", stage.Session.Dir, "-staging-generation-stop", stage.GenName)
			if stage.Generation > 1 {
				args = append(args, "-staging-replacement", "-staging-sha", stageHash)
			}
		}
		if dark {
			args = append(args, "-dark")
		}
		cmd := exec.Command(activeExe, args...)
		if err = cmd.Start(); err != nil {
			return err
		}
		channel := exits
		go func() { channel <- cmd.Wait() }()
		if brutal {
			childPID := uint32(cmd.Process.Pid)
			id := processWindowIdentity(childPID)
			role := model.ShellSurfaceRole(mode == "-dock", slot, len(targets))
			ref := model.SurfaceProcessRef{Role: role, PID: childPID, Started: id.Started}
			handle, e := openShellSurfacePath(ref, pid, self.Started, activeExe)
			if e != nil {
				return e
			}
			surfaceRefs = append(surfaceRefs, ref)
			surfaceHandles = append(surfaceHandles, handle)
			if trayCompat && mode == "-dock" {
				if e = stageWrite(stageTrayDockFile(stage.Session), trayHostRef{Ref: ref, Generation: stage.Generation, SHA256: stageHash}); e != nil {
					return e
				}
			}
			if stage != nil && stage.Generation > 1 {
				// Announce every newly verified child before waiting on its GUI.
				if e = stageWrite(filepath.Join(stage.Session.Dir, "booting.json"), surfaceRefs); e != nil {
					return e
				}
			}
		}
		until := time.Now().Add(20 * time.Second)
		for time.Now().Before(until) {
			if eventIsSet(stopEvent) {
				return errors.New("Overlay canceled")
			}
			select {
			case err := <-exits:
				if err == nil {
					return errors.New("Overlay surface closed before startup")
				}
				return fmt.Errorf("Overlay surface stopped: %w", err)
			default:
			}
			status, e := windows.WaitForSingleObject(ready, 100)
			if e != nil {
				return e
			}
			if status == 0 {
				return nil
			}
			if status != 0x102 {
				return fmt.Errorf("Unexpected readiness wait status %d", status)
			}
		}
		return errors.New("Overlay surface did not become ready; normal Windows remains available")
	}
	// Recovery tray must exist before the desktop can become visible.
	for slot, target := range targets {
		if err = launch("-dock", target, slot); err != nil {
			return err
		}
	}
	for slot, target := range targets {
		if err = launch("-overlay-desktop", target, slot); err != nil {
			return err
		}
	}
	if !brutal {
		// Fail open; stock Explorer is untouched.
		return <-exits
	}
	// The optional ordinary-user tray host is a pinned third process,
	// independent of replaceable dock/desktop generations. It has no
	// Shell_TrayWnd until the recovery arm and verified Explorer absence.
	if trayCompat {
		if !ordinaryTrayToken(windows.GetCurrentProcessToken()) {
			return errors.New("Experimental tray requires the normal medium user")
		}
		name, ready, e := newOverlayEvent()
		if e != nil {
			return e
		}
		defer windows.CloseHandle(ready)
		trayActivatedName, trayActivated, e = newOverlayEvent()
		if e != nil {
			return e
		}
		defer windows.CloseHandle(trayActivated)
		cmd := exec.Command(exe, "-staging-tray-host", "-staging-session", stage.Session.Dir, "-overlay-ready", name, "-brutal-arm", armName, "-staging-tray-activated", trayActivatedName)
		if e = cmd.Start(); e != nil {
			return e
		}
		trayDone = make(chan error, 1)
		go func() { trayDone <- cmd.Wait() }()
		p := uint32(cmd.Process.Pid)
		identity := processWindowIdentity(p)
		ref := model.SurfaceProcessRef{Role: "tray", PID: p, Started: identity.Started}
		trayHandle, e = openShellSurfacePath(ref, pid, self.Started, exe)
		if e != nil {
			return e
		}
		if e = stageWrite(stageTrayHostFile(stage.Session), trayHostRef{Ref: ref, Generation: 1, SHA256: stageHash}); e != nil {
			return e
		}
		until := time.Now().Add(5 * time.Second)
		for !eventIsSet(ready) {
			if eventIsSet(stopEvent) || time.Now().After(until) {
				return errors.New("Experimental tray host preflight timed out")
			}
			select {
			case e := <-trayDone:
				if e == nil {
					e = errors.New("Experimental tray host closed")
				}
				return e
			case <-exits:
				return errors.New("Initial shell surface closed")
			case <-time.After(50 * time.Millisecond):
			}
		}
	}
	// Both surfaces and emergency hotkeys are ready. Start an independent
	// watchdog and wait for verified readiness before touching Explorer.
	watchName, watchReady, e := newOverlayEvent()
	if e != nil {
		return e
	}
	defer windows.CloseHandle(watchReady)
	encodedSurfaces, e := model.EncodeShellSurfaces(surfaceRefs)
	if e != nil || !allShellSurfacesAlive(surfaceHandles) {
		return errors.New("Temporary shell surfaces did not remain ready")
	}
	watchArgs := []string{"-brutal-watch", "-overlay-parent", strconv.FormatUint(uint64(pid), 10), "-overlay-started", strconv.FormatUint(self.Started, 10), "-overlay-ready", watchName, "-overlay-stop", stopName, "-brutal-arm", armName, "-brutal-beat", strings.Join(beatNames, ","), "-brutal-transition", transitionName, "-brutal-shell-pid", strconv.FormatUint(uint64(shellPID), 10), "-brutal-shell-started", strconv.FormatUint(shellID.Started, 10), "-overlay-device", targets[0].Device, "-brutal-topbar-hidden", topBarHiddenName, "-brutal-surfaces", encodedSurfaces, "-brutal-workarea", workLease.fingerprint()}
	if e = verifyNoPendingBrutalRecovery(); e != nil {
		return e
	}
	if gestureOpt {
		watchArgs = append(watchArgs, "-brutal-touchpad-ready", gestureReadyName)
	}
	if stage != nil {
		watchArgs = append(watchArgs, "-staging-session", stage.Session.Dir)
	}
	watcher := exec.Command(exe, watchArgs...)
	var watchDiagnostic bytes.Buffer
	watcher.Stderr = &watchDiagnostic
	if e = watcher.Start(); e != nil {
		return e
	}
	watchDone = make(chan error, 1)
	go func() {
		e := watcher.Wait()
		if detail := strings.TrimSpace(watchDiagnostic.String()); e != nil && detail != "" {
			e = fmt.Errorf("Recovery: %s", detail)
		}
		watchDone <- e
	}()
	// Explicit cancellation or any process failure prevents the transition.
	waitForReady := func(event windows.Handle, timeout time.Duration) error {
		until := time.Now().Add(timeout)
		for time.Now().Before(until) {
			select {
			case e := <-exits:
				if e == nil {
					e = errors.New("WinGo surface closed")
				}
				return e
			case e := <-trayDone:
				if e == nil {
					e = errors.New("Experimental tray host closed")
				}
				return e
			case e := <-watchDone:
				watchConsumed = true
				if e == nil {
					e = errors.New("Temporary shell canceled during recovery preflight or startup")
				}
				return e
			default:
			}
			if eventIsSet(stopEvent) {
				// The worker signals stop before restoring Explorer; allow it
				// to finish, so the user receives the reason rather than a
				// generic cancellation. Restoration remains independently
				// guarded by the deferred supervisor cleanup.
				_ = windows.SetEvent(transitionDone)
				select {
				case e := <-watchDone:
					watchConsumed = true
					if e != nil {
						return e
					}
				case <-time.After(15 * time.Second):
				}
				return errors.New("Temporary shell canceled; returning to Windows")
			}
			status, e := windows.WaitForSingleObject(event, 100)
			if e != nil {
				return e
			}
			if status == windows.WAIT_OBJECT_0 {
				return nil
			}
			if status != uint32(windows.WAIT_TIMEOUT) {
				return errors.New("Unexpected temporary shell wait result")
			}
		}
		return errors.New("Temporary shell readiness timed out; Windows will be restored")
	}
	waitTime := 8 * time.Second
	if gestureOpt {
		waitTime = 20 * time.Second
	}
	if e = waitForReady(watchReady, waitTime); e != nil {
		return e
	}
	// The opted-in watchdog owns its own touchpad journal by now; require
	// its verified readiness, and independently refuse an old shell journal.
	if gestureOpt {
		if !eventIsSet(gestureReady) {
			return errors.New("Touchpad lease was not ready")
		}
		if _, pending, e := (restartRegistryStore{}).ReadBackup(); e != nil || pending {
			return errors.New("Pending Windows shell recovery; restore first")
		}
	} else if e = verifyNoPendingBrutalRecovery(); e != nil {
		return e
	}

	// Opt-in WinRust-style temporary setting lease. The normal guardian
	// is already ready before the separate elevated worker can write zero.
	var registryGuard *shellRegistryGuardian
	if registryGuarded {
		registryGuard, e = startBrutalRegistryGuard(pid, self.Started, stopName, stopEvent)
		if e != nil {
			return e
		}
		defer func() {
			if e := registryGuard.finish(); e != nil {
				if result == nil {
					result = e
				} else {
					result = fmt.Errorf("%v; %w", result, e)
				}
			}
		}()
	}
	// Stable handle, exact shell desktop/taskbar/process identity, current user,
	// no elevation. Only the single verified Explorer shell process is stopped.
	explorer, e := verifyExplorerHandle(shellPID, shellID.Started)
	if e != nil {
		return e
	}
	defer windows.CloseHandle(explorer)
	if eventIsSet(stopEvent) {
		return errors.New("Temporary shell canceled")
	}
	select {
	case e := <-watchDone:
		watchConsumed = true
		if e == nil {
			e = errors.New("Temporary shell canceled during recovery preflight or startup")
		}
		return e
	default:
	}
	if registryGuarded {
		if e = checkShellRegistryGuard(registryGuard); e != nil {
			return e
		}
		if eventIsSet(stopEvent) {
			return errors.New("Temporary shell canceled")
		}
	}
	if !allShellSurfacesAlive(surfaceHandles) {
		return errors.New("A WinGo surface exited; Windows Explorer was not stopped")
	}
	if !sameBrutalDisplays(brutalDisplays) || newTopBarWorkLeaseSet(brutalDisplays).fingerprint() != workLease.fingerprint() {
		return errors.New("Display or original work area changed; Windows Explorer was not stopped")
	}
	if e = windows.SetEvent(arm); e != nil {
		return e
	}
	if eventIsSet(stopEvent) {
		return errors.New("Temporary shell canceled")
	}
	select {
	case e := <-watchDone:
		watchConsumed = true
		if e == nil {
			e = errors.New("Temporary shell canceled during recovery preflight or startup")
		}
		return e
	default:
	}
	if !allShellSurfacesAlive(surfaceHandles) || !sameBrutalDisplays(brutalDisplays) {
		return errors.New("Display or surface changed during activation; Explorer was not stopped")
	}
	// This is the only stock process termination path, after explicit consent
	// and readiness. Never repeat it even if Windows restarts Explorer.
	if e = windows.TerminateProcess(explorer, 0); e != nil {
		return e
	}
	status, e := windows.WaitForSingleObject(explorer, 5000)
	_ = windows.SetEvent(transitionDone)
	if e != nil {
		return e
	}
	if status != windows.WAIT_OBJECT_0 {
		return errors.New("Explorer did not stop; returning to Windows")
	}
	// Require the actual Win+R registration; fallback was registered before
	// the stop. If Windows reserves Win+R, abort and recover.
	deadline := time.Now().Add(8 * time.Second)
	for _, ready := range runReadyHandles {
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return errors.New("A WinGo display did not finish activation")
		}
		if e = waitForReady(ready, remaining); e != nil {
			return e
		}
	}
	if trayCompat {
		if e = waitForReady(trayActivated, 5*time.Second); e != nil {
			return e
		}
	}
	if stage == nil {
		select {
		case e := <-exits:
			return e
		case e := <-watchDone:
			watchConsumed = true
			return e
		}
	}
	if err = stage.active(stageHash); err != nil {
		return err
	}
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case e := <-exits:
			return e
		case e := <-trayDone:
			if e == nil {
				e = errors.New("Experimental tray host closed")
			}
			return e
		case e := <-watchDone:
			watchConsumed = true
			return e
		case <-ticker.C:
			if eventIsSet(stopEvent) {
				return nil
			}
			request, pending, e := stage.request()
			if e != nil {
				go ReportStartupError(e)
				continue
			}
			if !pending {
				continue
			}
			candidate, e := stage.Session.candidate(request.SHA256)
			if e == nil {
				e = stageProbe(candidate, trayCompat)
			}
			if e != nil {
				go ReportStartupError(e)
				continue
			}
			if eventIsSet(topBarHidden) {
				go ReportStartupError(errors.New("Reveal the top bar with Win+F11 before staging update"))
				continue
			}
			if !allShellSurfacesAlive(surfaceHandles) || !stockShellAbsent() || !sameBrutalDisplays(brutalDisplays) {
				return errors.New("Staging safety preflight failed")
			}
			// Only the stable watcher can approve an expected old-surface exit.
			request.Phase = "prepare"
			if e = stageWrite(filepath.Join(stage.Session.Dir, "status.json"), model.StagingMessage{Generation: stage.Generation, Phase: "updating", SHA256: stageHash}); e != nil {
				return e
			}
			if e = stage.writePhase(request); e != nil {
				return e
			}
			until := time.Now().Add(3 * time.Second)
			for !stage.ack(request.Generation, request.SHA256, "prepared") {
				if eventIsSet(stopEvent) || time.Now().After(until) {
					return errors.New("Staging watchdog did not acknowledge the handoff")
				}
				select {
				case e := <-watchDone:
					watchConsumed = true
					return e
				case <-exits:
					return errors.New("Old staging surface exited before acknowledgment")
				case <-time.After(50 * time.Millisecond):
				}
			}
			// The global stop event remains untouched. Only the current
			// generation's surfaces are asked to close; utility apps stay open.
			if e = windows.SetEvent(stage.GenStop); e != nil {
				return e
			}
			if e = waitShellSurfacesGone(surfaceHandles, 3500); e != nil {
				return e
			}
			for _, h := range surfaceHandles {
				windows.CloseHandle(h)
			}
			surfaceHandles = nil
			surfaceRefs = nil
			if e = stage.nextStop(); e != nil {
				return e
			}
			stage.Generation = request.Generation
			stageHash = request.SHA256
			activeExe = candidate
			exits = make(chan error, 2*len(targets))
			for _, h := range runReadyHandles {
				if e = windows.ResetEvent(h); e != nil {
					return e
				}
			}
			_ = os.Remove(filepath.Join(stage.Session.Dir, "booting.json"))
			for slot, target := range targets {
				if e = launch("-dock", target, slot); e != nil {
					return e
				}
			}
			for slot, target := range targets {
				if e = launch("-overlay-desktop", target, slot); e != nil {
					return e
				}
			}
			deadline := time.Now().Add(6 * time.Second)
			for _, ready := range runReadyHandles {
				if e = waitForReady(ready, time.Until(deadline)); e != nil {
					return e
				}
			}
			if !allShellSurfacesAlive(surfaceHandles) || !stockShellAbsent() {
				return errors.New("Replacement staging surfaces not ready")
			}
			encoded, e := model.EncodeShellSurfaces(surfaceRefs)
			if e != nil {
				return e
			}
			request.Phase = "launched"
			request.Surfaces = encoded
			if e = stage.writePhase(request); e != nil {
				return e
			}
			until = time.Now().Add(3 * time.Second)
			for !stage.ack(request.Generation, request.SHA256, "committed") {
				if eventIsSet(stopEvent) || time.Now().After(until) {
					return errors.New("Staging watchdog did not commit new surfaces")
				}
				select {
				case e := <-watchDone:
					watchConsumed = true
					return e
				case <-exits:
					return errors.New("Replacement staging surface exited")
				case <-time.After(50 * time.Millisecond):
				}
			}
			if e = stage.active(stageHash); e != nil {
				return e
			}
		}
	}
}

type overlayChildGuard struct{ parent, stop, ready, generation windows.Handle }

func openOverlayChildGuard(s *model.State) (overlayChildGuard, error) {
	if s.OverlayParent == 0 {
		return overlayChildGuard{}, nil
	}
	if s.OverlayBrutal {
		seen := map[string]bool{}
		names := []string{s.OverlayReady, s.OverlayStop, s.OverlayArm, s.OverlayBeat, s.OverlayRunReady, s.OverlayTopBarHidden}
		if s.OverlayTouchpadReady != "" {
			if !s.IndependentDock() {
				return overlayChildGuard{}, errors.New("Touchpad input requires the dock child")
			}
			names = append(names, s.OverlayTouchpadReady)
		}
		for _, name := range names {
			if !validOverlayEvent(name) || seen[name] {
				return overlayChildGuard{}, errors.New("Invalid temporary shell events")
			}
			seen[name] = true
		}
	}
	if !sameSession(s.OverlayParent) || !validOverlayEvent(s.OverlayReady) || !validOverlayEvent(s.OverlayStop) || s.OverlayReady == s.OverlayStop {
		return overlayChildGuard{}, errors.New("Invalid overlay supervisor")
	}
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION|windows.SYNCHRONIZE, false, s.OverlayParent)
	if err != nil {
		return overlayChildGuard{}, err
	}
	closeOnError := true
	defer func() {
		if closeOnError {
			windows.CloseHandle(h)
		}
	}()
	var creation, exit, kernel, user windows.Filetime
	if err = windows.GetProcessTimes(h, &creation, &exit, &kernel, &user); err != nil {
		return overlayChildGuard{}, err
	}
	identity := uint64(creation.HighDateTime)<<32 | uint64(creation.LowDateTime)
	buf := make([]uint16, 32768)
	n := uint32(len(buf))
	if err = windows.QueryFullProcessImageName(h, 0, &buf[0], &n); err != nil {
		return overlayChildGuard{}, err
	}
	exe, err := os.Executable()
	expected := exe
	var gen windows.Handle
	if s.StagingSession != "" {
		st, e := readStagingSession(s.StagingSession)
		if e != nil || st.Parent != s.OverlayParent || st.Started != s.OverlayStarted || st.Stop != s.OverlayStop || !validOverlayEvent(s.StagingGenerationStop) || s.StagingGenerationStop == s.OverlayStop {
			return overlayChildGuard{}, errors.New("staging child session mismatch")
		}
		expected = st.BaseExe
		setStageTraySession(st)
		if s.StagingReplacement {
			candidate, e := st.candidate(s.StagingSHA)
			if e != nil || !stageSamePath(candidate, exe) || !brutalArmed(s) || !stockShellAbsent() {
				return overlayChildGuard{}, errors.New("staging replacement identity not ready")
			}
		} else if !stageSamePath(exe, expected) {
			return overlayChildGuard{}, errors.New("initial staging child path mismatch")
		}
		for _, name := range []string{s.OverlayReady, s.OverlayStop, s.OverlayArm, s.OverlayBeat, s.OverlayRunReady, s.OverlayTopBarHidden, s.OverlayTouchpadReady} {
			if s.StagingGenerationStop == name {
				return overlayChildGuard{}, errors.New("staging generation event aliases recovery")
			}
		}
		gen, e = openBrutalEvent(s.StagingGenerationStop, windows.SYNCHRONIZE)
		if e != nil {
			return overlayChildGuard{}, e
		}
		defer func() {
			if closeOnError && gen != 0 {
				windows.CloseHandle(gen)
			}
		}()
	}
	if err != nil || identity != s.OverlayStarted || !strings.EqualFold(filepath.Clean(expected), filepath.Clean(windows.UTF16ToString(buf[:n]))) {
		return overlayChildGuard{}, errors.New("Overlay supervisor identity changed")
	}
	if status, e := windows.WaitForSingleObject(h, 0); e != nil || status != 0x102 {
		return overlayChildGuard{}, errors.New("Overlay supervisor is not running")
	}
	rn, _ := windows.UTF16PtrFromString(s.OverlayReady)
	sn, _ := windows.UTF16PtrFromString(s.OverlayStop)
	ready, err := windows.OpenEvent(windows.EVENT_MODIFY_STATE, false, rn)
	if err != nil {
		return overlayChildGuard{}, err
	}
	stop, err := windows.OpenEvent(windows.SYNCHRONIZE, false, sn)
	if err != nil {
		windows.CloseHandle(ready)
		return overlayChildGuard{}, err
	}
	closeOnError = false
	return overlayChildGuard{parent: h, ready: ready, stop: stop, generation: gen}, nil
}
func (g overlayChildGuard) arm(hwnd uintptr) {
	if g.parent == 0 {
		return
	}
	// Closing these handles is deferred until the wait itself completes.
	go func() {
		wait := []windows.Handle{g.parent, g.stop}
		if g.generation != 0 {
			wait = append(wait, g.generation)
		}
		_, _ = windows.WaitForMultipleObjects(wait, false, windows.INFINITE)
		if g.generation != 0 {
			windows.CloseHandle(g.generation)
		}
		windows.CloseHandle(g.parent)
		windows.CloseHandle(g.stop)
		pPostMessage.Call(hwnd, 0x0010, 0, 0)
		// A hung *WinGo overlay* may exit itself; this never terminates Explorer
		// or any application opened by the user.
		time.Sleep(2500 * time.Millisecond)
		os.Exit(0)
	}()
}
func (g overlayChildGuard) markReady() error {
	if g.ready == 0 {
		return nil
	}
	defer windows.CloseHandle(g.ready)
	return windows.SetEvent(g.ready)
}

var overlayFindChild = user32.NewProc("FindWindowExW")
var overlayGetWindow = user32.NewProc("GetWindow")
var overlaySearch struct {
	pid  uint32
	hwnd uintptr
}
var overlayFindDesktopCallback = syscall.NewCallback(func(hwnd, data uintptr) uintptr {
	var pid uint32
	pWindowPID.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	if pid != overlaySearch.pid {
		return 1
	}
	cls := windowClass(hwnd)
	if cls != "WorkerW" && cls != "Progman" {
		return 1
	}
	if visible, _, _ := pVisible.Call(hwnd); visible == 0 {
		return 1
	}
	view, _ := windows.UTF16PtrFromString("SHELLDLL_DefView")
	child, _, _ := overlayFindChild.Call(hwnd, 0, uintptr(unsafe.Pointer(view)), 0)
	if child == 0 {
		return 1
	}
	overlaySearch.hwnd = hwnd
	return 0
})

func explorerDesktopAnchor(pid uint32) uintptr {
	overlaySearch.pid = pid
	overlaySearch.hwnd = 0
	pEnumWindows.Call(overlayFindDesktopCallback, 0)
	if overlaySearch.hwnd != 0 {
		return overlaySearch.hwnd
	}
	shell := uintptr(windows.GetShellWindow())
	var p uint32
	if shell != 0 {
		pWindowPID.Call(shell, uintptr(unsafe.Pointer(&p)))
		if v, _, _ := pVisible.Call(shell); p == pid && v != 0 {
			return shell
		}
	}
	return 0
}

func (h *host) alignOverlayDesktop() error {
	pid, identity, err := requireStockExplorer()
	if err != nil {
		if h.state.OverlayBrutal && h.brutalIsArmed() && h.overlayShellPID != 0 {
			info, e := h.dockArea()
			if e != nil {
				return e
			}
			area := info.Monitor
			// HWND_BOTTOM beneath application windows; no restacking other windows.
			flags := uintptr(0x0010 | 0x0040 | 0x0200)
			if ok, _, e := pSetWindowPos.Call(h.hwnd, 1, uintptr(int64(area.L)), uintptr(int64(area.T)), uintptr(area.R-area.L), uintptr(area.B-area.T), flags); ok == 0 {
				return fmt.Errorf("Temporary desktop position: %w", e)
			}
			if !h.brutalDesktopReady && stockShellAbsent() {
				var current rect
				got, _, _ := pWindowRect.Call(h.hwnd, uintptr(unsafe.Pointer(&current)))
				visible, _, _ := pVisible.Call(h.hwnd)
				if got == 0 || current != area || visible == 0 {
					return errors.New("Temporary desktop geometry could not be verified")
				}
				ready, e := openBrutalEvent(h.state.OverlayRunReady, windows.EVENT_MODIFY_STATE)
				if e != nil {
					return e
				}
				e = windows.SetEvent(ready)
				windows.CloseHandle(ready)
				if e != nil {
					return e
				}
				h.brutalDesktopReady = true
			}
			return nil
		}
		return err
	}

	if h.overlayShellPID == 0 {
		h.overlayShellPID = pid
		h.overlayShellStarted = identity.Started
	}
	if pid != h.overlayShellPID || identity.Started != h.overlayShellStarted {
		return errors.New("Explorer restarted; stopping overlay safely")
	}
	anchor := explorerDesktopAnchor(pid)
	if anchor == 0 {
		return errors.New("Could not find visible Windows desktop")
	}
	info, err := h.dockArea()
	if err != nil {
		return err
	}
	area := info.Work
	// Insert immediately above Explorer's desktop, beneath other normal
	// windows. The stock desktop's own Z-order, parent and visibility are never
	// altered. The user retains the stock taskbar and task-switching shortcuts.
	above, _, _ := overlayGetWindow.Call(anchor, 3) // GW_HWNDPREV
	flags := uintptr(0x0010 | 0x0040 | 0x0200)      // NOACTIVATE | SHOWWINDOW | NOOWNERZORDER
	if above == h.hwnd || (h.state.OverlayMulti && h.ownsDesktopChain(above)) {
		var current rect
		if ok, _, _ := pWindowRect.Call(h.hwnd, uintptr(unsafe.Pointer(&current))); ok != 0 && current == area {
			if visible, _, _ := pVisible.Call(h.hwnd); visible != 0 {
				return nil
			}
		}
		above = 0
		flags |= 0x0004
	} // already anchored: NOZORDER
	if above != 0 {
		ex, _, _ := pGetWindowLong.Call(above, ^uintptr(19)) // GWL_EXSTYLE
		if ex&8 != 0 {
			above = ^uintptr(1)
		} // HWND_NOTOPMOST, never join topmost windows
	}
	ok, _, e := pSetWindowPos.Call(h.hwnd, above, uintptr(int64(area.L)), uintptr(int64(area.T)), uintptr(area.R-area.L), uintptr(area.B-area.T), flags)
	if ok == 0 {
		return fmt.Errorf("Could not position WinGo desktop: %w", e)
	}
	return nil
}

// Adjacent WinGo desktop surfaces on other non-overlapping displays may
// occupy the short Z-order chain above Explorer. Recognize only the same
// executable, normal session, verified tool-window class and exact title;
// do not alter any sibling or unrelated HWND.
func (h *host) ownsDesktopChain(start uintptr) bool {
	own, e := os.Executable()
	if e != nil {
		return false
	}
	for i, w := 0, start; i < 4 && w != 0; i++ {
		if w == h.hwnd {
			return true
		}
		if windowTitle(w) != "WinGo Bloom desktop" || windowClass(w) != "WinGoStandalonePreview" {
			return false
		}
		var pid uint32
		pWindowPID.Call(w, uintptr(unsafe.Pointer(&pid)))
		id := processWindowIdentity(pid)
		if id.Started == 0 || !sameSession(pid) || !strings.EqualFold(filepath.Clean(id.Path), filepath.Clean(own)) {
			return false
		}
		ex, _, _ := pGetWindowLong.Call(w, ^uintptr(19))
		if ex&0x80 == 0 || ex&0x08000000 == 0 {
			return false
		}
		w, _, _ = overlayGetWindow.Call(w, 3)
	}
	return false
}
