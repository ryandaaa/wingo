package model

import (
	"testing"
	"time"
)

func TestMediaTimelineBoundedSeekAndIdentity(t *testing.T) {
	const sec = MediaTicksPerSecond
	now := time.Now()
	s := MediaSession{Source: "player", Title: "song", Artist: "artist", Active: true, Playing: true, CanSeek: true, Timeline: MediaTimeline{Start: 10 * sec, End: 100 * sec, MinSeek: 20 * sec, MaxSeek: 90 * sec, Position: 30 * sec, Updated: now, Rate: 1.5}}
	if !s.Can("seek:50") || s.Can("seek:-1") || s.Can("seek:101") || s.Can("seek:a") {
		t.Fatal("seek validation")
	}
	if got, ok := s.SeekTarget("seek:0"); !ok || got != 20*sec {
		t.Fatal("seek lower", got, ok)
	}
	if got, ok := s.SeekTarget("seek:100"); !ok || got != 90*sec {
		t.Fatal("seek upper", got, ok)
	}
	if p := s.Timeline.PositionAt(now.Add(2*time.Second), true); p != 33*sec {
		t.Fatal("rate extrapolation", p)
	}
	if p := s.Timeline.PositionAt(now.Add(2*time.Second), false); p != 30*sec {
		t.Fatal("paused changed", p)
	}
	if p := s.Timeline.PositionAt(now.Add(time.Hour), true); p != 30*sec {
		t.Fatal("stale extrapolation", p)
	}
	q := s
	q.Title = "next"
	if s.MatchesCommand(q, "seek:25") || s.SameTimeline(q) {
		t.Fatal("changed track")
	}
	q = s
	q.Timeline.End++
	if s.SameTimeline(q) {
		t.Fatal("changed duration")
	}
	q = s
	q.Timeline.Position = 200 * sec
	if q.Can("seek:30") {
		t.Fatal("invalid timeline")
	}
	q = s
	q.CanSeek = false
	if q.Can("seek:30") {
		t.Fatal("unsupported seek")
	}
}
