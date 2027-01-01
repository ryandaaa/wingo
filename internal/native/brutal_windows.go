//go:build windows

package native

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
	"unsafe"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
)

const brutalRunID = 1401
const brutalFallbackRunID = 1402
const brutalRestoreID = 1403
const brutalStartID = 1404
const brutalFilesID = 1405
const brutalStudioID = 1406
const brutalDesktopID = 1407
const brutalSwitchID = 1408
const brutalSwitchBackID = 1409
const brutalSwitchCommitID = 1410
const brutalVolumeMuteID = 1411
const brutalVolumeDownID = 1412
const brutalVolumeUpID = 1413
const brutalSwitchCancelID = 1414
const brutalTopBarID = 1415
const brutalWorkspacesID = 1416
const brutalSearchID = 1417
const brutalCloseID = 1418

var brutalMessageBox = user32.NewProc("MessageBoxW")

func stockExplorerPath() (string, error) {
	root, e := windows.GetWindowsDirectory()
	if e != nil || root == "" {
		return "", errors.New("Windows directory unavailable")
	}
	return filepath.Join(root, "explorer.exe"), nil
}

func askBrutalConsent(registryGuarded, gestureOpt, multi bool, stagingOpt ...bool) bool {
	title, _ := windows.UTF16PtrFromString("WinGo Bloom — temporary shell")
	text := "Temporarily stop the Windows Explorer desktop and taskbar?\r\n\r\nFinish or cancel any Explorer file transfers and close its folder windows first. WinGo will not change the logon shell, registry or startup settings. Other apps stay open. WinGo reserves the thin top bar area for this session; recovery restores the original work area.\r\n\r\nReturn with Win+R and explorer.exe, Ctrl+Alt+R, or Ctrl+Alt+Shift+F12. If WinGo fails, Ctrl+Shift+Esc > Run new task > explorer.exe. An independent recovery process watches WinGo. If Windows restarts Explorer automatically, WinGo returns to safe mode.\r\n\r\nThis experimental mode has not been tested on your machine. Continue?"
	if registryGuarded {
		text = strings.Replace(text, "logon shell, registry or startup settings", "logon shell or startup settings", 1)
		text = "WinGo will request administrator consent to temporarily set the machine-wide AutoRestartShell DWORD to 0. It saves the original value (or absence) to a protected recovery backup and restores it when WinGo exits. No sign-in shell or startup setting is changed. If power is lost or both guardians fail, run Restore WinGo settings.cmd to restore the saved value. Use only your own idle Windows session.\r\n\r\n" + text
	}
	if gestureOpt {
		text = strings.Replace(text, "logon shell, registry or startup settings", "logon shell or startup settings", 1)
		text = "The experimental gesture option may temporarily change only the current user's three-finger settings after a separate read-only physical test. Their original values and cache recovery are guarded by WinGo. Two- and four-finger settings stay unchanged; Restore WinGo gestures.cmd can recover a pending backup.\r\n\r\n" + text
	}
	if multi {
		text = "EXPERIMENTAL ALL-DISPLAY MODE: all active displays must be covered by WinGo. Any missing surface, heartbeat, work-area verification or display change returns the entire session to Windows. Three/four-finger takeover remains disabled. Use a spare machine or disposable account; physical multi-display behavior is not yet verified.\r\n\r\n" + text
	}
	if len(stagingOpt) >= 1 && stagingOpt[0] {
		text = "EXPERIMENTAL STAGING: the supervisor and recovery watcher remain pinned. Only deliberate checked side-by-side updates replace the dock and desktop. A failed or timed-out handoff returns to Windows. No permanent sign-in shell is installed.\r\n\r\n" + text
	}
	if len(stagingOpt) == 2 && stagingOpt[1] {
		text = "EXPERIMENTAL LEGACY TRAY: ordinary-user host only. The Windows notification-icon protocol cannot authenticate the message sender; another app in your session may spoof an icon. WinGo validates callback targets, does not relax elevation filters, and retires the host before Explorer recovery. Some apps or menus may not be compatible.\r\n\r\n" + text
	}
	body, _ := windows.UTF16PtrFromString(text)
	// YES/NO, warning icon, second/default No, foreground.
	v, _, _ := brutalMessageBox.Call(0, uintptr(unsafe.Pointer(body)), uintptr(unsafe.Pointer(title)), 0x4|0x30|0x100|0x10000)
	return v == 6
}

func verifyExplorerHandle(pid uint32, started uint64) (windows.Handle, error) {
	p, identity, e := requireStockExplorer()
	if e != nil || p != pid || identity.Started != started || pid == 0 || !sameSession(pid) {
		return 0, errors.New("Explorer changed before temporary stop")
	}
	h, e := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION|windows.SYNCHRONIZE|windows.PROCESS_TERMINATE, false, pid)
	if e != nil {
		return 0, e
	}
	valid := false
	defer func() {
		if !valid {
			windows.CloseHandle(h)
		}
	}()
	var c, x, k, u windows.Filetime
	if e = windows.GetProcessTimes(h, &c, &x, &k, &u); e != nil || started != uint64(c.HighDateTime)<<32|uint64(c.LowDateTime) {
		return 0, errors.New("Explorer process identity changed")
	}
	buf := make([]uint16, 32768)
	n := uint32(len(buf))
	if e = windows.QueryFullProcessImageName(h, 0, &buf[0], &n); e != nil || n == 0 {
		return 0, errors.New("Explorer executable unavailable")
	}
	expected, e := stockExplorerPath()
	if e != nil || !strings.EqualFold(filepath.Clean(windows.UTF16ToString(buf[:n])), filepath.Clean(expected)) {
		return 0, errors.New("Refusing to stop an unverified executable")
	}
	var token windows.Token
	if e = windows.OpenProcessToken(h, windows.TOKEN_QUERY, &token); e != nil {
		return 0, e
	}
	defer token.Close()
	target, e := token.GetTokenUser()
	if e != nil {
		return 0, e
	}
	current, e := windows.GetCurrentProcessToken().GetTokenUser()
	if e != nil || !windows.EqualSid(target.User.Sid, current.User.Sid) || token.IsElevated() {
		return 0, errors.New("Explorer is not an ordinary process for this Windows user")
	}
	if status, e := windows.WaitForSingleObject(h, 0); e != nil || status != uint32(windows.WAIT_TIMEOUT) {
		return 0, errors.New("Explorer exited before temporary stop")
	}
	// Recheck the shell and taskbar identities after opening the stable process handle.
	if now, id, e := requireStockExplorer(); e != nil || now != pid || id.Started != started {
		return 0, errors.New("Windows shell changed")
	}
	valid = true
	return h, nil
}

func openBrutalEvent(name string, access uint32) (windows.Handle, error) {
	if !validOverlayEvent(name) {
		return 0, errors.New("Invalid recovery event")
	}
	n, e := windows.UTF16PtrFromString(name)
	if e != nil {
		return 0, e
	}
	return windows.OpenEvent(access, false, n)
}
func eventIsSet(h windows.Handle) bool {
	if h == 0 {
		return false
	}
	status, e := windows.WaitForSingleObject(h, 0)
	return e == nil && status == windows.WAIT_OBJECT_0
}
func brutalArmed(s *model.State) bool {
	if !s.OverlayBrutal || s.OverlayArm == "" {
		return false
	}
	h, e := openBrutalEvent(s.OverlayArm, windows.SYNCHRONIZE)
	if e != nil {
		return false
	}
	defer windows.CloseHandle(h)
	return eventIsSet(h)
}
func (h *host) brutalIsArmed() bool {
	if h.brutalArmSeen {
		return true
	}
	if brutalArmed(h.state) {
		h.brutalArmSeen = true
	}
	return h.brutalArmSeen
}
func brutalSignalStop(s *model.State) error {
	if !s.OverlayBrutal {
		return errors.New("Temporary shell not active")
	}
	h, e := openBrutalEvent(s.OverlayStop, windows.EVENT_MODIFY_STATE)
	if e != nil {
		return e
	}
	defer windows.CloseHandle(h)
	return windows.SetEvent(h)
}
func stockShellAbsent() bool {
	if stageTraySessionActive() {
		return stageAwareStockTray().State == stockTrayIdentityAbsent
	}
	tray, _ := stockShellSnapshot()
	return windows.GetShellWindow() == 0 && tray == 0
}

// Recover only the verified Windows Explorer executable, as the same normal
// user. Never write Winlogon, AutoRestartShell, startup entries or services.
func recoveryExplorerReady() bool {
	if stageTraySessionActive() {
		obs := stageAwareStockTray()
		return obs.State == stockTrayIdentityPresent && !obs.HostSeen
	}
	_, _, e := requireStockExplorer()
	return e == nil
}
func restoreStockExplorer() error {
	if recoveryExplorerReady() {
		return nil
	}
	lock, e := overlayMutex("ExplorerRecovery", "current-session")
	if e != nil {
		// Another recovery process already owns the attempt; wait for its result.
		for i := 0; i < 45; i++ {
			if recoveryExplorerReady() {
				return nil
			}
			time.Sleep(250 * time.Millisecond)
		}
		return errors.New("Explorer recovery did not finish. Press Ctrl+Shift+Esc, Run new task, explorer.exe")
	}
	defer windows.CloseHandle(lock)
	// Give Windows' own shell restart a short chance; do not repeatedly kill or
	// spawn duplicates. Do not launch over a visible but unverified shell.
	absent := false
	for i := 0; i < 12; i++ {
		if recoveryExplorerReady() {
			return nil
		}
		absent = recoveryShellAbsent()
		if absent && i >= 2 {
			break
		}
		time.Sleep(250 * time.Millisecond)
	}
	if !absent {
		return errors.New("An unverified Windows shell is present; no duplicate Explorer started")
	}
	path, e := stockExplorerPath()
	if e != nil {
		return e
	}
	if f, e := os.Stat(path); e != nil || !f.Mode().IsRegular() {
		return errors.New("Windows Explorer executable unavailable")
	}
	if recoveryExplorerReady() {
		return nil
	}
	cmd := exec.Command(path)
	cmd.Dir = filepath.Dir(path)
	if e = cmd.Start(); e != nil {
		return e
	}
	go cmd.Wait()
	for i := 0; i < 48; i++ {
		if recoveryExplorerReady() {
			return nil
		}
		time.Sleep(250 * time.Millisecond)
	}
	return errors.New("Explorer did not become ready. Press Ctrl+Shift+Esc, Run new task, explorer.exe")
}

func parseBrutalBeatNames(raw string, globals []string, gesture string) ([]string, error) {
	beats := strings.Split(raw, ",")
	if len(beats) < 1 || len(beats) > 4 || gesture != "" && len(beats) != 1 {
		return nil, errors.New("invalid display heartbeat set")
	}
	seen := map[string]bool{}
	names := append(append([]string(nil), globals...), beats...)
	if gesture != "" {
		names = append(names, gesture)
	}
	for _, name := range names {
		if !validOverlayEvent(name) || seen[name] {
			return nil, errors.New("Recovery events must be valid and unique")
		}
		seen[name] = true
	}
	return beats, nil
}

// Worker starts before the supervisor can stop Explorer. It owns no kill
// rights, watches exact parent identity and dock heartbeat, and fails open.
func RunBrutalWatch(parent uint32, started uint64, ready, stop, arm, beat, transition string, shellPID uint32, shellStarted uint64, monitorDevice, topBarHiddenName, gestureReadyName, surfaceList, expectedWork string, stagingPath ...string) (result error) {
	if windows.GetCurrentProcessToken().IsElevated() {
		return errors.New("Recovery must run as the normal Windows user")
	}
	var stage *stagingSession
	if len(stagingPath) > 1 {
		return errors.New("Invalid staging watchdog configuration")
	}
	if len(stagingPath) == 1 && stagingPath[0] != "" {
		ss, err := readStagingSession(stagingPath[0])
		if err != nil || ss.Parent != parent || ss.Started != started || ss.Stop != stop || ss.ShellPID != shellPID || ss.ShellStarted != shellStarted {
			return errors.New("Staging watchdog session mismatch")
		}
		stage = &ss
		setStageTraySession(ss)
	}
	beatNames, e := parseBrutalBeatNames(beat, []string{ready, stop, arm, transition, topBarHiddenName}, gestureReadyName)
	if e != nil {
		return e
	}
	if pDPIAwareness.Find() == nil {
		pDPIAwareness.Call(^uintptr(3))
	}
	initialDisplays, plan, e := readBrutalDisplayTopology(true)
	if e != nil || len(plan) != len(beatNames) || !strings.EqualFold(plan[0].Device, monitorDevice) || (stage != nil && len(beatNames) != 1) {
		return errors.New("Temporary shell monitor and heartbeat sets do not match")
	}
	p, id, e := requireStockExplorer()
	if e != nil || p != shellPID || id.Started != shellStarted {
		return errors.New("The original Explorer shell changed")
	}
	s := &model.State{OverlayParent: parent, OverlayStarted: started, OverlayReady: ready, OverlayStop: stop, OverlayArm: arm}
	g, e := openOverlayChildGuard(s)
	if e != nil {
		return e
	}
	defer windows.CloseHandle(g.parent)
	defer windows.CloseHandle(g.stop)
	refs, e := model.ParseShellSurfaces(surfaceList)
	if e != nil || len(refs) != 2*len(beatNames) {
		windows.CloseHandle(g.ready)
		return errors.New("Temporary shell requires the exact dock and desktop for every display")
	}
	var surfaceHandles []windows.Handle
	defer func() {
		for _, h := range surfaceHandles {
			windows.CloseHandle(h)
		}
	}()
	for _, ref := range refs {
		if ref.PID == shellPID {
			windows.CloseHandle(g.ready)
			return errors.New("Stock Explorer cannot be a WinGo surface")
		}
		handle, e := openShellSurface(ref, parent, started)
		if e != nil {
			windows.CloseHandle(g.ready)
			return e
		}
		surfaceHandles = append(surfaceHandles, handle)
	}
	var trayHandle windows.Handle
	if stage != nil && stage.TrayCompat {
		var ref trayHostRef
		if e = stageRead(stageTrayHostFile(*stage), &ref); e != nil || ref.Ref.Role != "tray" || ref.Ref.PID == shellPID {
			windows.CloseHandle(g.ready)
			return errors.New("Experimental tray host identity unavailable")
		}
		trayHandle, e = openShellSurfacePath(ref.Ref, parent, started, stage.BaseExe)
		if e != nil {
			windows.CloseHandle(g.ready)
			return e
		}
		defer windows.CloseHandle(trayHandle)
	}
	armHandle, e := openBrutalEvent(arm, windows.SYNCHRONIZE)
	if e != nil {
		windows.CloseHandle(g.ready)
		return e
	}
	defer windows.CloseHandle(armHandle)
	var beatHandles []windows.Handle
	defer func() {
		for _, h := range beatHandles {
			windows.CloseHandle(h)
		}
	}()
	for _, name := range beatNames {
		h, e := openBrutalEvent(name, windows.SYNCHRONIZE|windows.EVENT_MODIFY_STATE)
		if e != nil {
			windows.CloseHandle(g.ready)
			return e
		}
		beatHandles = append(beatHandles, h)
	}
	transitionDone, e := openBrutalEvent(transition, windows.SYNCHRONIZE)
	if e != nil {
		windows.CloseHandle(g.ready)
		return e
	}
	defer windows.CloseHandle(transitionDone)
	topBarHidden, e := openBrutalEvent(topBarHiddenName, windows.SYNCHRONIZE)
	if e != nil {
		windows.CloseHandle(g.ready)
		return e
	}
	defer windows.CloseHandle(topBarHidden)
	original, e := windows.OpenProcess(windows.SYNCHRONIZE|windows.PROCESS_QUERY_LIMITED_INFORMATION, false, shellPID)
	if e != nil {
		windows.CloseHandle(g.ready)
		return e
	}
	defer windows.CloseHandle(original)
	var creation, exit, kernel, user windows.Filetime
	if e = windows.GetProcessTimes(original, &creation, &exit, &kernel, &user); e != nil || uint64(creation.HighDateTime)<<32|uint64(creation.LowDateTime) != shellStarted {
		windows.CloseHandle(g.ready)
		return errors.New("Original Explorer process handle changed")
	}
	recoverStop, e := openBrutalEvent(stop, windows.EVENT_MODIFY_STATE)
	if e != nil {
		windows.CloseHandle(g.ready)
		return e
	}
	defer windows.CloseHandle(recoverStop)
	var touchLease *temporaryTouchpadLease
	var gestureReady windows.Handle
	if gestureReadyName != "" {
		gestureReady, e = openBrutalEvent(gestureReadyName, windows.SYNCHRONIZE|windows.EVENT_MODIFY_STATE)
		if e != nil {
			windows.CloseHandle(g.ready)
			return e
		}
		defer windows.CloseHandle(gestureReady)
		if eventIsSet(g.parent) || eventIsSet(g.stop) {
			windows.CloseHandle(g.ready)
			return errors.New("Gesture session canceled before takeover")
		}
		touchLease, e = beginTemporaryTouchpadLease(true)
		if e != nil {
			windows.CloseHandle(g.ready)
			return e
		}
		// Guard owns the journal and always revokes the dock's ability to
		// dispatch before recovery, including a failure before Explorer stop.
		defer func() {
			_ = windows.ResetEvent(gestureReady)
			_ = windows.SetEvent(recoverStop)
			if _, e := touchLease.restore(); e != nil {
				if result == nil {
					result = e
				} else {
					result = fmt.Errorf("%v; gesture recovery pending: %w", result, e)
				}
			}
		}()
		if eventIsSet(g.parent) || eventIsSet(g.stop) || !touchLease.healthy() {
			windows.CloseHandle(g.ready)
			return errors.New("Gesture session failed readiness verification")
		}
		if e = windows.SetEvent(gestureReady); e != nil {
			windows.CloseHandle(g.ready)
			return e
		}
	}
	originalArrange, metricsOK := readMinimizedArrange()
	workLease := newTopBarWorkLeaseSet(initialDisplays)
	if !workLease.valid() || expectedWork == "" || workLease.fingerprint() != expectedWork {
		windows.CloseHandle(g.ready)
		return errors.New("Supervisor and recovery worker did not agree on the original display work area")
	}
	workApplied := false
	workMode := false
	lastWorkAttempt := time.Time{}
	var workPendingSince time.Time
	var workPendingMode bool
	alwaysVisible := true
	if !allShellSurfacesAlive(surfaceHandles) {
		windows.CloseHandle(g.ready)
		return errors.New("Temporary shell surfaces changed before activation")
	}
	if !sameBrutalDisplays(initialDisplays) {
		windows.CloseHandle(g.ready)
		return errors.New("Display configuration changed before temporary shell activation")
	}
	if e = g.markReady(); e != nil {
		return e
	}
	preflightStatus, e := windows.WaitForMultipleObjects([]windows.Handle{g.parent, g.stop, armHandle}, false, windows.INFINITE)
	if e != nil {
		return fmt.Errorf("Watchdog preflight wait: %w", e)
	}
	if !eventIsSet(armHandle) {
		if preflightStatus == windows.WAIT_OBJECT_0 || preflightStatus == windows.WAIT_OBJECT_0+1 {
			return errors.New("Temporary shell canceled before Explorer was stopped")
		}
		return fmt.Errorf("Watchdog did not receive the activation event (wait=%d)", preflightStatus)
	} // no Explorer stop could have begun
	// From this point any termination, heartbeat failure, stock shell restart
	// or intentional exit must leave a usable Explorer session.
	defer windows.SetEvent(recoverStop)
	if metricsOK {
		setMinimizedHidden(true)
	}
	watch, _ := model.NewTemporaryShellFleetWatch(len(beatHandles), time.Now())
	reason := ""
	lastDisplayCheck := time.Time{}
	var trayUnknownSince time.Time
	var handoff model.StagingHandoff
	generation := uint32(1)
	for {
		if stage != nil {
			var message model.StagingMessage
			readErr := stageRead(filepath.Join(stage.Dir, "handoff.json"), &message)
			if readErr == nil && message.Generation > generation {
				switch {
				case !handoff.Active():
					if !allShellSurfacesAlive(surfaceHandles) || eventIsSet(g.parent) || eventIsSet(g.stop) || !stockShellAbsent() {
						reason = "Staging preflight lost current shell"
						break
					}
					if _, e = stage.candidate(message.SHA256); e != nil {
						reason = e.Error()
						break
					}
					if e = handoff.Prepare(time.Now(), generation, message); e != nil {
						reason = e.Error()
						break
					}
					message.Phase = "prepared"
					if e = stageWrite(filepath.Join(stage.Dir, "ack.json"), message); e != nil {
						reason = "Staging acknowledgment failed"
						break
					}
				case message.Phase == "launched":
					next, err := stageOpenNext(*stage, &handoff, generation, message, surfaceHandles)
					if err != nil {
						reason = err.Error()
						break
					}
					for _, v := range surfaceHandles {
						windows.CloseHandle(v)
					}
					surfaceHandles = next
					generation = message.Generation
					watch, _ = model.NewTemporaryShellFleetWatch(len(beatHandles), time.Now())
					message.Phase = "committed"
					message.Surfaces = ""
					if e = stageWrite(filepath.Join(stage.Dir, "ack.json"), message); e != nil {
						reason = "Staging commit acknowledgment failed"
						break
					}
				}
			}
			if reason != "" {
				break
			}
			if handoff.Expired(time.Now()) {
				reason = "Staging handoff timeout; returning to Windows"
				break
			}
		}
		waitHandles := append([]windows.Handle{g.parent, g.stop}, beatHandles...)
		heartbeatEnd := uint32(len(waitHandles))
		trayIndex := heartbeatEnd
		if trayHandle != 0 {
			waitHandles = append(waitHandles, trayHandle)
		}
		surfaceStart := uint32(len(waitHandles))
		// Only an acknowledged, deadline-bounded handoff may omit the old
		// process handles from the wait. Parent, global stop and topology
		// are monitored throughout.
		if !handoff.Active() {
			waitHandles = append(waitHandles, surfaceHandles...)
		}
		status, e := windows.WaitForMultipleObjects(waitHandles, false, 750)
		if e == nil && trayHandle != 0 && status == windows.WAIT_OBJECT_0+trayIndex {
			reason = "Experimental tray host exited"
			break
		}
		if e == nil && status >= windows.WAIT_OBJECT_0+surfaceStart && status < windows.WAIT_OBJECT_0+uint32(len(waitHandles)) {
			reason = "WinGo desktop or top bar exited"
			break
		}
		displayCheckDue := time.Since(lastDisplayCheck) >= 750*time.Millisecond
		if displayCheckDue {
			lastDisplayCheck = time.Now()
			if !sameBrutalDisplays(initialDisplays) {
				reason = "Display configuration changed; returning to Windows"
				break
			}
		}
		if touchLease != nil && !touchLease.healthy() {
			reason = "Temporary gesture settings changed; returning to Windows"
			break
		}
		if e != nil {
			reason = fmt.Sprintf("Watchdog wait failed: %v", e)
			break
		}
		if metricsOK && status != windows.WAIT_OBJECT_0 && status != windows.WAIT_OBJECT_0+1 {
			setMinimizedHidden(true)
		}
		heartbeatIndex := -1
		if status >= windows.WAIT_OBJECT_0+2 && status < windows.WAIT_OBJECT_0+heartbeatEnd {
			heartbeatIndex = int(status - windows.WAIT_OBJECT_0 - 2)
			_ = windows.ResetEvent(beatHandles[heartbeatIndex])
		}
		// A briefly missing shell window before the original process actually
		// exits must not be mistaken for a restarted Explorer.
		absent := eventIsSet(original) && stockShellAbsent()
		if trayHandle != 0 && eventIsSet(original) {
			observed := stageAwareStockTray()
			if observed.State == stockTrayIdentityUnknown {
				if trayUnknownSince.IsZero() {
					trayUnknownSince = time.Now()
				}
				if time.Since(trayUnknownSince) > 1500*time.Millisecond {
					reason = "Experimental tray shell identity became unknown; returning to Windows"
					break
				}
			} else {
				trayUnknownSince = time.Time{}
			}
		}
		if absent && status != windows.WAIT_OBJECT_0 && status != windows.WAIT_OBJECT_0+1 {
			alwaysVisible = !eventIsSet(topBarHidden)
			if workApplied && workMode == alwaysVisible && displayCheckDue && !workLease.matches(alwaysVisible) {
				workApplied = false
			}
			if !workApplied || workMode != alwaysVisible {
				now := time.Now()
				if workPendingSince.IsZero() || workPendingMode != alwaysVisible {
					workPendingSince = now
					workPendingMode = alwaysVisible
					lastWorkAttempt = time.Time{}
				}
				if now.Sub(lastWorkAttempt) >= 700*time.Millisecond {
					lastWorkAttempt = now
					if workLease.apply(alwaysVisible) {
						workApplied = true
						workMode = alwaysVisible
						workPendingSince = time.Time{}
					}
				}
				if !workPendingSince.IsZero() && now.Sub(workPendingSince) >= 4*time.Second {
					reason = "Could not verify the temporary top bar work area; returning to Windows"
					break
				}
			} else {
				workPendingSince = time.Time{}
			}
		}
		p, id, e := requireStockExplorer()
		newShell := e == nil && (p != shellPID || id.Started != shellStarted)
		if handoff.Active() {
			switch {
			case newShell:
				reason = "Windows restarted Explorer during staging"
			case status == windows.WAIT_OBJECT_0:
				reason = "Staging supervisor exited"
			case status == windows.WAIT_OBJECT_0+1:
				reason = "Return to Windows requested"
			case handoff.Expired(time.Now()):
				reason = "Staging handoff timeout"
			case !absent:
				reason = "Windows shell reappeared during staging"
			}
		} else {
			reason = watch.ObserveReason(time.Now(), heartbeatIndex, absent, newShell, status == windows.WAIT_OBJECT_0, status == windows.WAIT_OBJECT_0+1)
		}
		if reason != "" {
			break
		}
	}

	_ = windows.SetEvent(recoverStop)
	if touchLease != nil {
		_ = windows.ResetEvent(gestureReady)
	}
	// If stop raced with the supervisor arming, don't exit just because the
	// old shell still exists. Wait until the one possible termination resolves,
	// the exact old process exits, or the supervisor has exited. While the old
	// shell is alive the user retains Windows; no late stop can escape recovery.
	for !eventIsSet(transitionDone) && !eventIsSet(g.parent) && !eventIsSet(original) {
		_, e := windows.WaitForMultipleObjects([]windows.Handle{transitionDone, g.parent, original}, false, 1000)
		if e != nil {
			break
		}
	}
	barrierError := waitShellSurfacesGone(surfaceHandles, 3500)
	if trayHandle != 0 {
		if status, e := windows.WaitForSingleObject(trayHandle, 3500); e != nil || status != windows.WAIT_OBJECT_0 {
			if barrierError == nil {
				barrierError = errors.New("Experimental tray host exit not confirmed")
			}
		}
	}
	if stage != nil && handoff.Active() {
		// New children may exist before the complete manifest is published.
		// Their global stop and parent guard are still active. Observe any
		// exact child already announced, then allow the independent child
		// exit deadline before fail-open recovery.
		var refs []model.SurfaceProcessRef
		if stageRead(filepath.Join(stage.Dir, "booting.json"), &refs) == nil && len(refs) <= 2 {
			if candidate, e := stage.candidate(handoff.Hash); e == nil {
				for _, ref := range refs {
					if ref.PID == shellPID {
						continue
					}
					if handle, e := openShellSurfacePath(ref, parent, started, candidate); e == nil {
						_, _ = windows.WaitForSingleObject(handle, 3500)
						windows.CloseHandle(handle)
					}
				}
			}
		}
		time.Sleep(2700 * time.Millisecond)
	}
	if metricsOK {
		setMinimizedHidden(originalArrange&model.MinimizedHideFlag != 0)
	}
	// An SPI write can succeed before the readback changes, so restoration
	// must inspect the actual owned bounds even if apply never reported success.
	workLease.restore()
	if touchLease != nil {
		_ = touchLease.restoreRegistry()
	} // durable journal remains until the cache is verified after Explorer returns
	if e := restoreStockExplorer(); e != nil {
		return fmt.Errorf("%s; restore failed: %w", reason, e)
	}
	if e := workLease.verifyRestored(); e != nil {
		return fmt.Errorf("%s; %w", reason, e)
	}
	// Report the reason only after recovery has been verified. A normal
	// user-initiated Return is not an error.
	if barrierError != nil {
		return fmt.Errorf("%s; Windows restored but surface exit remains unverified: %w", reason, barrierError)
	}
	if reason == "Return to Windows requested" || reason == "WinGo supervisor exited" {
		return nil
	}
	return fmt.Errorf("%s; returned to Windows safely", reason)
}

func (h *host) brutalPreflight() error {
	if !h.state.OverlayBrutal || !h.state.IndependentDock() {
		return nil
	}
	// Emergency chords remain independent of optional global shortcuts.
	primary := !h.state.OverlayMulti || h.state.OverlayPrimary
	if primary {
		for _, v := range []struct{ id, mods, key uintptr }{{brutalFallbackRunID, hkCtrl | hkAlt, 'R'}, {brutalRestoreID, hkCtrl | hkAlt | hkShift, 0x7b}} {
			if n, _, _ := pRegisterHotkey.Call(h.hwnd, v.id, v.mods|0x4000, v.key); n == 0 {
				h.brutalCleanup()
				return errors.New("Emergency recovery shortcut unavailable; Explorer was not stopped")
			}
		}
	}
	var e error
	h.brutalBeat, e = openBrutalEvent(h.state.OverlayBeat, windows.EVENT_MODIFY_STATE)
	if e != nil {
		h.brutalCleanup()
		return e
	}
	h.brutalRunReady, e = openBrutalEvent(h.state.OverlayRunReady, windows.EVENT_MODIFY_STATE)
	if e != nil {
		h.brutalCleanup()
		return e
	}
	if !primary && h.state.OverlayTouchpadReady != "" {
		h.brutalCleanup()
		return errors.New("Secondary dock cannot own gestures")
	}
	if primary {
		if e = h.startDockTouchpad(); e != nil {
			h.brutalCleanup()
			return e
		}
	}
	return nil
}
func (h *host) brutalCleanup() {
	if !h.state.OverlayBrutal || !h.state.IndependentDock() {
		return
	}
	h.stopDockTouchpad()
	if h.brutalHook != nil {
		h.brutalHook.close()
		h.brutalHook = nil
		h.state.BrutalStartKey = false
	}
	for _, id := range []uintptr{brutalRunID, brutalFallbackRunID, brutalRestoreID} {
		pUnregisterHotkey.Call(h.hwnd, id)
	}
	for _, ev := range []windows.Handle{h.brutalBeat, h.brutalRunReady} {
		if ev != 0 {
			windows.CloseHandle(ev)
		}
	}
	h.brutalBeat = 0
	h.brutalRunReady = 0
	h.brutalWinR = false
}
func (h *host) brutalTick() {
	if !h.state.OverlayBrutal || !h.state.IndependentDock() || h.brutalBeat == 0 {
		return
	}
	_ = windows.SetEvent(h.brutalBeat)
	if h.brutalHook != nil && !h.brutalHook.alive() {
		_ = brutalSignalStop(h.state)
		return
	}
	if h.state.OverlayMulti && !h.state.OverlayPrimary {
		if !h.state.BrutalActive && h.brutalIsArmed() && stockShellAbsent() && h.brutalInitialWorkAreaReady() {
			h.state.BrutalActive = true
			h.syncTopBarHidden()
			h.redraw(h.hwnd)
			if !h.markBrutalDockReady() {
				_ = brutalSignalStop(h.state)
			}
		}
		return
	}
	if h.brutalWinR || !h.brutalIsArmed() || !stockShellAbsent() || !h.brutalInitialWorkAreaReady() {
		return
	}
	n, _, _ := pRegisterHotkey.Call(h.hwnd, brutalRunID, hkWin|0x4000, 'R')
	h.brutalNeedsRunHook = n == 0
	h.brutalWinR = true // provisional until fallback has initialized
	h.enableShortcuts()
	mask := h.brutalShortcutMask()
	// Always provide bare Win Start in temporary shell. Hook handles only
	// unregistered default core chords; native registrations remain primary.
	hook, e := startBrutalRunHook(h.hwnd, h.state.OverlayStop, mask)
	if e == nil {
		h.brutalHook = hook
		h.state.BrutalStartKey = true
		h.refreshBrutalShortcutMask()
	} else if h.brutalNeedsRunHook {
		h.brutalWinR = false
		h.disableShortcuts()
		return
	}
	h.state.BrutalActive = true
	h.startWindowAttention()
	h.state.Status = "Temporary shell active — Win+R, explorer.exe to restore"
	h.refreshBatteryStatus()
	h.redraw(h.hwnd)
	if !h.markBrutalDockReady() {
		_ = brutalSignalStop(h.state)
	}
}
func (h *host) markBrutalDockReady() bool {
	if h.layerError != nil || h.layerHidden || !h.state.UsesTopBar() || h.backend != "Layered Win32" || h.frame.Image == nil || h.brutalRunReady == 0 {
		return false
	}
	visible, _, _ := pVisible.Call(h.hwnd)
	return visible != 0 && windows.SetEvent(h.brutalRunReady) == nil
}
func (h *host) brutalShortcutMask() model.ShellChordAction {
	mask := model.ShellChordStart | model.ShellChordTopBar | model.ShellChordWorkspaces
	if h.brutalNeedsRunHook {
		mask |= model.ShellChordRun
	}
	if !h.state.ShortcutsEnabled {
		return mask
	}
	mask |= model.ShellChordSwitch
	if h.state.Devices.AudioAvailable {
		mask |= model.ShellChordVolumeUp | model.ShellChordVolumeDown | model.ShellChordVolumeMute
	}
	for i, v := range winGoHotkeys {
		if _, custom := h.state.ShortcutOverrides[v.name]; custom {
			continue
		}
		var bit model.ShellChordAction
		var key uintptr
		switch v.action {
		case "files":
			bit = model.ShellChordFiles
			key = 'E'
		case "studio":
			bit = model.ShellChordStudio
			key = 'I'
		case "show-desktop":
			bit = model.ShellChordDesktop
			key = 'D'
		case "search":
			bit = model.ShellChordSearch
			key = 'S'
		case "close-window":
			bit = model.ShellChordClose
			key = 'Q'
		}
		if bit == 0 {
			continue
		}
		k, ok := h.shortcutRegs[i]
		if !ok || k.mods != hkWin || k.key != key {
			reserved := false
			for _, registered := range h.shortcutRegs {
				if registered.mods == hkWin && registered.key == key {
					reserved = true
					break
				}
			}
			if !reserved {
				mask |= bit
			}
		}

	}
	return mask
}
func (h *host) refreshBrutalShortcutMask() {
	if h.brutalHook == nil {
		return
	}
	mask := h.brutalShortcutMask()
	brutalHookMask.Store(uint32(mask))
	for i, v := range winGoHotkeys {
		if i >= len(h.state.ShortcutBindings) {
			break
		}
		var bit model.ShellChordAction
		var label string
		switch v.action {
		case "files":
			bit = model.ShellChordFiles
			label = "Win + E"
		case "studio":
			bit = model.ShellChordStudio
			label = "Win + I"
		case "show-desktop":
			bit = model.ShellChordDesktop
			label = "Win + D"
		case "search":
			bit = model.ShellChordSearch
			label = "Win + S"
		case "close-window":
			bit = model.ShellChordClose
			label = "Win + Q"
		}
		if bit == 0 {
			continue
		}
		row := &h.state.ShortcutBindings[i]
		if native, ok := h.shortcutRegs[i]; ok {
			row.Actual = native.label
			row.Registered = true
		} else {
			row.Actual = ""
			row.Registered = false
		}
		if v.action == "search" {
			if _, custom := h.state.ShortcutOverrides[v.name]; !custom {
				row.Requested = v.choices[0].label
				if mask&bit != 0 {
					row.Requested += " / " + label
				}
			}
		}
		if mask&bit != 0 {
			if v.action == "search" && row.Registered {
				row.Actual += " / " + label
			} else {
				row.Actual = label
			}
			row.Registered = true
		}
	}
}
func (h *host) brutalShortcut(id uintptr) bool {
	if !h.state.OverlayBrutal || !h.state.IndependentDock() {
		return false
	}
	switch id {
	case brutalTopBarID:
		h.toggleTopBar()
		return true
	case brutalWorkspacesID:
		if !h.state.BrutalActive {
			return true
		}
		h.stopSwitchFocus()
		if h.state.Panel == "Workspaces" {
			h.state.Panel = ""
			h.state.Focus = ""
			h.state.Menu = model.ContextMenu{}
		} else {
			h.closeWindowSwitcher()
			h.workspaceAction("workspace:panel")
		}
		h.redraw(h.hwnd)
		if h.state.Panel == "Workspaces" {
			pSetForeground.Call(h.hwnd)
		}
		return true
	case brutalVolumeMuteID:
		h.mediaVolumeKey(0)
		return true
	case brutalVolumeDownID:
		h.mediaVolumeKey(-1)
		return true
	case brutalVolumeUpID:
		h.mediaVolumeKey(1)
		return true
	case brutalSwitchID:
		h.stepWindowSwitcher(1)
		return true
	case brutalSwitchBackID:
		h.stepWindowSwitcher(-1)
		return true
	case brutalSwitchCancelID:
		h.cancelWindowSwitcher()
		return true
	case brutalSwitchCommitID:
		h.commitWindowSwitcher()
		return true
	case brutalStartID:
		h.stopSwitchFocus()
		h.state.Menu = model.ContextMenu{}
		closing := h.state.Panel == "Start"
		h.state.Act("panel:Start")
		if closing {
			h.restoreStartPriorFocus()
		}
		// When the layered window already exists, claim keyboard focus
		// before the expensive render so the first typed key is not lost.
		if h.state.Panel == "Start" && !h.layerHidden {
			h.focusStartPopup()
		}
		h.redraw(h.hwnd)
		if h.state.Panel == "Start" {
			if fg, _, _ := pForeground.Call(); fg != h.hwnd {
				h.focusStartPopup()
			}
		}
		return true
	case brutalFilesID:
		h.launchSurface("files", "")
		h.redraw(h.hwnd)
		return true
	case brutalStudioID:
		h.launchSurface("studio", "")
		h.redraw(h.hwnd)
		return true
	case brutalSearchID:
		if h.state.ShortcutEdit != "" {
			h.state.ShortcutMessage = "Choose a different unreserved combination"
			h.redraw(h.hwnd)
			return true
		}
		if h.state.BrutalActive && h.state.ShortcutsEnabled && model.ShellChordAction(brutalHookMask.Load())&model.ShellChordSearch != 0 {
			h.openShortcutSearch()
			h.redraw(h.hwnd)
			h.focusStartPopup()
		}
		return true
	case brutalCloseID:
		if h.state.ShortcutEdit != "" {
			h.state.ShortcutMessage = "Choose a different unreserved combination"
			h.redraw(h.hwnd)
			return true
		}
		if h.state.BrutalActive && h.state.ShortcutsEnabled && model.ShellChordAction(brutalHookMask.Load())&model.ShellChordClose != 0 {
			h.requestForegroundClose()
			h.redraw(h.hwnd)
		}
		return true
	case brutalDesktopID:
		h.showDesktopAction()
		h.redraw(h.hwnd)
		return true
	case brutalRunID, brutalFallbackRunID:
		h.runAction("run:panel")
		pSetForeground.Call(h.hwnd)
		h.redraw(h.hwnd)
		return true
	case brutalRestoreID:
		if e := brutalSignalStop(h.state); e != nil {
			h.state.Status = fmt.Sprintf("Restore request failed: %v", e)
			h.redraw(h.hwnd)
		}
		return true
	}
	return false
}
func isExplorerRestoreCommand(file, args string) bool {
	if strings.TrimSpace(args) != "" {
		return false
	}
	f := strings.TrimSpace(file)
	if strings.EqualFold(f, "explorer.exe") || strings.EqualFold(f, "explorer") {
		return true
	}
	path, e := stockExplorerPath()
	return e == nil && strings.EqualFold(filepath.Clean(f), filepath.Clean(path))
}
