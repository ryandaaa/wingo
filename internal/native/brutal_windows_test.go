//go:build windows

package native

import (
	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
	"testing"
)

// Only inspect our own process identity and create test events. Never stop
// Explorer, send a shutdown message or alter a system setting in automated QA.
func TestBrutalGuardRejectsInvalidEvents(t *testing.T) {
	names := make([]string, 6)
	for i := range names {
		n, h, e := newOverlayEvent()
		if e != nil {
			t.Fatal(e)
		}
		names[i] = n
		defer windows.CloseHandle(h)
	}
	pid := windows.GetCurrentProcessId()
	id := processWindowIdentity(pid)
	s := &model.State{OverlayParent: pid, OverlayStarted: id.Started, OverlayBrutal: true, OverlayReady: names[0], OverlayStop: names[1], OverlayArm: names[2], OverlayBeat: names[3], OverlayRunReady: names[4], OverlayTopBarHidden: names[5]}
	g, e := openOverlayChildGuard(s)
	if e != nil {
		t.Fatal(e)
	}
	windows.CloseHandle(g.parent)
	windows.CloseHandle(g.stop)
	windows.CloseHandle(g.ready)
	s.OverlayRunReady = s.OverlayStop
	if g, e := openOverlayChildGuard(s); e == nil {
		windows.CloseHandle(g.parent)
		windows.CloseHandle(g.stop)
		windows.CloseHandle(g.ready)
		t.Fatal("accepted duplicate recovery event")
	}
	if e := brutalSignalStop(&model.State{}); e == nil {
		t.Fatal("normal overlay accepted brutal stop")
	}
}
func TestBrutalRestoreCommandExact(t *testing.T) {
	for _, v := range []string{"explorer.exe", "Explorer", "EXPLORER.EXE"} {
		if !isExplorerRestoreCommand(v, "") {
			t.Fatal(v)
		}
	}
	for _, v := range []struct{ exe, args string }{{"explorer.exe", "C:\\Users"}, {"cmd.exe", ""}, {"C:\\Temporary\\explorer.exe", ""}, {"explorer.exe /select,", ""}} {
		if isExplorerRestoreCommand(v.exe, v.args) {
			t.Fatal("accepted unrelated command", v)
		}
	}
	p, e := stockExplorerPath()
	if e == nil && !isExplorerRestoreCommand(p, "") {
		t.Fatal("canonical Explorer path rejected")
	}
}

func TestBrutalHeartbeatSetRejectsDuplicatesAndGestureMulti(t *testing.T) {
	var names []string
	for i := 0; i < 8; i++ {
		n, h, e := newOverlayEvent()
		if e != nil {
			t.Fatal(e)
		}
		defer windows.CloseHandle(h)
		names = append(names, n)
	}
	global := names[:5]
	beats := names[5:7]
	if got, e := parseBrutalBeatNames(beats[0]+","+beats[1], global, ""); e != nil || len(got) != 2 {
		t.Fatal(got, e)
	}
	for _, raw := range []string{"", beats[0] + "," + beats[0], beats[0] + "," + global[0], "bad", beats[0] + ","} {
		if _, e := parseBrutalBeatNames(raw, global, ""); e == nil {
			t.Fatal("accepted invalid heartbeat set", raw)
		}
	}
	if _, e := parseBrutalBeatNames(beats[0]+","+beats[1], global, names[7]); e == nil {
		t.Fatal("multi display gesture takeover accepted")
	}
	if _, e := parseBrutalBeatNames(beats[0], global, names[7]); e != nil {
		t.Fatal("single display gesture contract rejected", e)
	}
}
