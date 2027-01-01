package model

import (
	"path/filepath"
	"testing"
)

func TestPlayerLaunchArgsAndGeneration(t *testing.T) {
	path := filepath.Join(t.TempDir(), "local media.wav")
	args := ChildSurfaceArgs("media", path, true, false)
	if len(args) != 3 || args[0] != "-media" || args[1] != path || args[2] != "-dark" {
		t.Fatalf("media args: %v", args)
	}
	p := Player{}
	if !p.SetQueue([]string{path}) {
		t.Fatal("queue")
	}
	generation := p.Generation
	if !p.Select(0) || p.Generation <= generation {
		t.Fatal("selection did not invalidate a stale slider")
	}
}

func TestPlayerQueueAndOnlyVerifiedEnd(t *testing.T) {
	dir := t.TempDir()
	a, b := filepath.Join(dir, "a.wav"), filepath.Join(dir, "b.mp4")
	var p Player
	if !p.SetQueue([]string{a, a, "relative.mp3", b, filepath.Join(dir, "not.txt")}) || len(p.Queue) != 2 || p.Current() != a {
		t.Fatal("queue")
	}
	s := PlayerSnapshot{Known: true, State: PlayerPlaying, Position: 9 * PlayerSecond, Duration: 10 * PlayerSecond, PositionKnown: true, DurationKnown: true}
	if p.Observe(s) != -1 {
		t.Fatal("playing advanced")
	}
	s.State = PlayerStopped
	if p.Observe(s) != 1 {
		t.Fatal("verified near end did not advance")
	}
	p.Select(0)
	s.State = PlayerPlaying
	s.Position = PlayerSecond
	p.Observe(s)
	s.State = PlayerStopped
	if p.Observe(s) != -1 {
		t.Fatal("ordinary stop advanced")
	}
	p.Select(1)
	p.Repeat = PlayerRepeatList
	s.State = PlayerPlaying
	s.Position = 9 * PlayerSecond
	p.Observe(s)
	s.State = PlayerStopped
	if p.Observe(s) != 0 {
		t.Fatal("repeat list")
	}
	p.Select(1)
	p.Repeat = PlayerRepeatTrack
	s.State = PlayerPlaying
	p.Observe(s)
	p.CancelEndLatch()
	s.State = PlayerStopped
	if p.Observe(s) != -1 {
		t.Fatal("manual stop advanced")
	}
	p.Snapshot = PlayerSnapshot{DurationKnown: true, Duration: 5 * PlayerSecond}
	if v, ok := p.SeekPosition(.5); !ok || v != 25_000_000 {
		t.Fatal("seek")
	}
	if _, ok := p.SeekPosition(1.1); ok {
		t.Fatal("invalid seek accepted")
	}
}
