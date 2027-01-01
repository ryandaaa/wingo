//go:build windows

package native

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
)

// This fixture uses the same exact process handles/path check and phase
// transitions as staging, but never touches Explorer, work area, registry,
// real window surfaces, touchpad configuration, or external applications.
func TestNativeStagingSideBySideHandoff(t *testing.T) {
	if windows.GetCurrentProcessToken().IsElevated() {
		t.Skip("production verifier rejects elevated fixture")
	}
	exe, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	root := t.TempDir()
	hash, e := stageFileHash(exe)
	if e != nil {
		t.Fatal(e)
	}
	name, e := model.StagingExeName(hash)
	if e != nil {
		t.Fatal(e)
	}
	candidate := filepath.Join(root, name)
	raw, e := os.ReadFile(exe)
	if e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(candidate, raw, 0600); e != nil {
		t.Fatal(e)
	}
	parent := windows.GetCurrentProcessId()
	started := processWindowIdentity(parent).Started
	s := stagingSession{Parent: parent, Started: started, Root: root, ShellPID: ^uint32(0)}
	type child struct {
		ref           model.SurfaceProcessRef
		handle, event windows.Handle
		done          chan error
	}
	startChild := func(path, role string) child {
		t.Helper()
		name, event, e := newOverlayEvent()
		if e != nil {
			t.Fatal(e)
		}
		cmd := exec.Command(path, "-test.run=^TestShellSurfaceDisposableChild$")
		cmd.Env = append(os.Environ(), "WINGO_SURFACE_TEST_CHILD="+name)
		if e = cmd.Start(); e != nil {
			windows.CloseHandle(event)
			t.Fatal(e)
		}
		done := make(chan error, 1)
		go func() { done <- cmd.Wait() }()
		pid := uint32(cmd.Process.Pid)
		ref := model.SurfaceProcessRef{Role: role, PID: pid, Started: processWindowIdentity(pid).Started}
		h, e := openShellSurfacePath(ref, parent, started, path)
		if e != nil {
			windows.SetEvent(event)
			windows.CloseHandle(event)
			t.Fatal(e)
		}
		t.Cleanup(func() {
			_ = windows.SetEvent(event)
			select {
			case err := <-done:
				if err != nil {
					t.Error(err)
				}
			case <-time.After(9 * time.Second):
				t.Error("fixture did not exit")
			}
			windows.CloseHandle(h)
			windows.CloseHandle(event)
		})
		return child{ref: ref, handle: h, event: event, done: done}
	}
	oldA, oldB := startChild(exe, "dock"), startChild(exe, "desktop")
	old := []windows.Handle{oldA.handle, oldB.handle}
	var handoff model.StagingHandoff
	m := model.StagingMessage{Generation: 2, Phase: "prepare", SHA256: hash}
	if e = handoff.Prepare(time.Now(), 1, m); e != nil {
		t.Fatal(e)
	}
	// The old generation must exit before any verified successor promotion.
	if !allShellSurfacesAlive(old) {
		t.Fatal("old child exited before prepare")
	}
	_ = windows.SetEvent(oldA.event)
	_ = windows.SetEvent(oldB.event)
	if e = waitShellSurfacesGone(old, 3500); e != nil {
		t.Fatal(e)
	}
	nextA, nextB := startChild(candidate, "dock"), startChild(candidate, "desktop")
	if _, e = openShellSurface(nextA.ref, parent, started); e == nil {
		t.Fatal("ordinary verifier accepted different exe")
	}
	refs, e := model.EncodeShellSurfaces([]model.SurfaceProcessRef{nextA.ref, nextB.ref})
	if e != nil {
		t.Fatal(e)
	}
	m.Phase = "launched"
	m.Surfaces = refs
	bad := m
	bad.SHA256 = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	if _, e = stageOpenNext(s, &handoff, 1, bad, old); e == nil {
		t.Fatal("wrong binary accepted")
	}
	verified, e := stageOpenNext(s, &handoff, 1, m, old)
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		for _, h := range verified {
			windows.CloseHandle(h)
		}
	}()
	if handoff.Active() || !allShellSurfacesAlive(verified) {
		t.Fatal("handoff not committed")
	}
	// The ordinary global-stop behavior is represented by the successor
	// generation's private exit event; stable handles verify both exited.
	_ = windows.SetEvent(nextA.event)
	_ = windows.SetEvent(nextB.event)
	if e = waitShellSurfacesGone(verified, 3500); e != nil {
		t.Fatal(e)
	}
}
func TestNativeStagingAtomicStatusAndChecksum(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "status.json")
	msg := model.StagingMessage{Generation: 1, Phase: "active", SHA256: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}
	if e := stageWrite(path, msg); e != nil {
		t.Fatal(e)
	}
	msg.Generation = 2
	if e := stageWrite(path, msg); e != nil {
		t.Fatal(e)
	}
	var got model.StagingMessage
	if e := stageRead(path, &got); e != nil || got != msg {
		t.Fatal(got, e)
	}
	if e := os.WriteFile(path, []byte("{\"generation\":2} {}"), 0600); e != nil {
		t.Fatal(e)
	}
	if e := stageRead(path, &got); e == nil {
		t.Fatal("trailing data accepted")
	}
}

// Disposable child verifies generation-stop is separate from the global
// recovery stop and that the child guard validates the pinned supervisor.
func TestStagingGuardFixtureChild(t *testing.T) {
	path := os.Getenv("WINGO_STAGING_GUARD_FIXTURE")
	if path == "" {
		return
	}
	var f stagingGuardFixture
	if e := stageRead(path, &f); e != nil {
		t.Fatal(e)
	}
	s := f.state()
	g, e := openOverlayChildGuard(&s)
	if e != nil {
		t.Fatal(e)
	}
	defer windows.CloseHandle(g.parent)
	defer windows.CloseHandle(g.stop)
	defer windows.CloseHandle(g.generation)
	if e = g.markReady(); e != nil {
		t.Fatal(e)
	}
	status, e := windows.WaitForMultipleObjects([]windows.Handle{g.parent, g.stop, g.generation}, false, 12000)
	if e != nil || status != windows.WAIT_OBJECT_0+2 || eventIsSet(g.stop) {
		t.Fatal("generation stop did not isolate global stop", status, e)
	}
}
func TestNativeStagingGuardGenerationStop(t *testing.T) {
	if windows.GetCurrentProcessToken().IsElevated() {
		t.Skip("ordinary user only")
	}
	exe, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	// Session lives next to the pinned supervisor executable, exactly as in
	// staging, but these private events never touch the actual Windows shell.
	dir, e := os.MkdirTemp(filepath.Dir(exe), ".wingo-stage-")
	if e != nil {
		t.Fatal(e)
	}
	defer os.RemoveAll(dir)
	var hs []windows.Handle
	event := func() string {
		n, h, e := newOverlayEvent()
		if e != nil {
			t.Fatal(e)
		}
		hs = append(hs, h)
		return n
	}
	defer func() {
		for _, h := range hs {
			windows.CloseHandle(h)
		}
	}()
	pid := windows.GetCurrentProcessId()
	started := processWindowIdentity(pid).Started
	stop := event()
	global := hs[len(hs)-1]
	ss := stagingSession{Protocol: model.StagingProtocol, Parent: pid, Started: started, Root: filepath.Dir(exe), Dir: dir, BaseExe: exe, Stop: stop, ShellPID: ^uint32(0), ShellStarted: 1}
	if e = stageWrite(filepath.Join(dir, "session.json"), ss); e != nil {
		t.Fatal(e)
	}
	f := stagingGuardFixture{Parent: pid, Started: started, Stop: stop, Ready: event(), Arm: event(), Beat: event(), RunReady: event(), Hidden: event(), Session: dir, GenerationStop: event()}
	gen := hs[len(hs)-1]
	ready := hs[1]
	// Encode only fixture events and process identity, not user data.
	path := filepath.Join(dir, "fixture.json")
	if e = stageWrite(path, f); e != nil {
		t.Fatal(e)
	}
	cmd := exec.Command(exe, "-test.run=^TestStagingGuardFixtureChild$")
	cmd.Env = append(os.Environ(), "WINGO_STAGING_GUARD_FIXTURE="+path)
	if e = cmd.Start(); e != nil {
		t.Fatal(e)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	defer func() {
		_ = windows.SetEvent(gen)
		select {
		case e := <-done:
			if e != nil {
				t.Error(e)
			}
		case <-time.After(13 * time.Second):
			t.Error("fixture timeout")
		}
	}()
	if status, e := windows.WaitForSingleObject(ready, 5000); e != nil || status != windows.WAIT_OBJECT_0 {
		t.Fatal("guard fixture not ready", status, e)
	}
	if e = windows.SetEvent(gen); e != nil {
		t.Fatal(e)
	}
	if eventIsSet(global) {
		t.Fatal("global stop signaled during generation stop")
	}
}

type stagingGuardFixture struct {
	Parent                                                            uint32
	Started                                                           uint64
	Stop, Ready, Arm, Beat, RunReady, Hidden, Session, GenerationStop string
}

func (f stagingGuardFixture) state() model.State {
	return model.State{Surface: model.SurfaceDock, OverlayBrutal: true, OverlayParent: f.Parent, OverlayStarted: f.Started, OverlayStop: f.Stop, OverlayReady: f.Ready, OverlayArm: f.Arm, OverlayBeat: f.Beat, OverlayRunReady: f.RunReady, OverlayTopBarHidden: f.Hidden, StagingSession: f.Session, StagingGenerationStop: f.GenerationStop}
}

// Hosted runner may be elevated. If it has a linked *limited* token, run
// the disposable fixtures under that existing ordinary token instead of
// weakening the verifier. No token permission increases, registry changes,
// Explorer manipulation, or new accounts.
func TestNativeStagingOrdinaryTokenFixture(t *testing.T) {
	if os.Getenv("GITHUB_ACTIONS") != "true" || !windows.GetCurrentProcessToken().IsElevated() {
		t.Skip("only elevated hosted runner needs this optional fixture")
	}
	token, e := windows.GetCurrentProcessToken().GetLinkedToken()
	if e != nil {
		t.Skipf("no linked ordinary token: %v", e)
	}
	defer token.Close()
	if token.IsElevated() {
		t.Skip("linked token not ordinary")
	}
	exe, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, "-test.run=^(TestNativeStagingSideBySideHandoff|TestNativeStagingGuardGenerationStop)$", "-test.v")
	cmd.SysProcAttr = &syscall.SysProcAttr{Token: syscall.Token(token)}
	// Creating a process using the limited token may be disallowed by the
	// hosted runner's policy. That is an honest skip, not an authentication bypass.
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	if e = cmd.Start(); e != nil {
		t.Skipf("runner cannot start linked ordinary token: %v", e)
	}
	if e = cmd.Wait(); e != nil {
		t.Fatalf("ordinary-token staging fixtures failed: %v %s", e, out.String())
	}
	// Explicitly running exact tests from the non-elevated token also covers
	// the verifier's real child/creation identity and generation-stop paths.
	if !strings.Contains(out.String(), "--- PASS: TestNativeStagingSideBySideHandoff") || !strings.Contains(out.String(), "--- PASS: TestNativeStagingGuardGenerationStop") {
		t.Fatalf("ordinary-token tests were not both executed: %s", out.String())
	}
	t.Log(out.String())
}
