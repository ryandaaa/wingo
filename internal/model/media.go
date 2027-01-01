package model

import (
	"math"
	"strconv"
	"strings"
	"time"
)

// MediaSession represents the current Windows media session, not a separate
// player. Source is the exact AppUserModelID, retained only in memory.
type MediaSession struct {
	Source, Title, Artist, Status                                             string
	Active, Playing, CanPlay, CanPause, CanToggle, CanNext, CanPrevious, Busy bool
	CanSeek                                                                   bool
	Timeline                                                                  MediaTimeline
}

func (m MediaSession) Can(action string) bool {
	if !m.Active {
		return false
	}
	if strings.HasPrefix(action, "seek:") {
		_, ok := m.SeekTarget(action)
		return ok
	}
	switch action {
	case "play":
		return !m.Playing && (m.CanPlay || m.CanToggle)
	case "pause":
		return m.Playing && (m.CanPause || m.CanToggle)
	case "next":
		return m.CanNext
	case "previous":
		return m.CanPrevious
	}
	return false
}
func (m MediaSession) SameTarget(other MediaSession) bool {
	return m.Active && other.Active && m.Source != "" && m.Source == other.Source && m.Title != "" && m.Title == other.Title && m.Artist == other.Artist
}

// Windows uses 100ns ticks for all timeline fields. Invalid or unknown
// timeline properties are hidden, never replaced by fabricated duration.
const MediaTicksPerSecond int64 = 10_000_000

type MediaTimeline struct {
	Start, End, MinSeek, MaxSeek, Position int64
	Updated                                time.Time
	Rate                                   float64
}

func (t MediaTimeline) Valid() bool {
	return t.Start >= 0 && t.End > t.Start && t.End-t.Start <= 7*24*3600*MediaTicksPerSecond && t.Position >= t.Start && t.Position <= t.End
}
func (t MediaTimeline) Seekable() bool {
	return t.Valid() && t.MinSeek >= t.Start && t.MaxSeek <= t.End && t.MinSeek < t.MaxSeek
}
func (t MediaTimeline) PositionAt(now time.Time, playing bool) int64 {
	if !t.Valid() {
		return 0
	}
	pos := t.Position
	// Use a source-reported rate and last update, not an assumed 1x clock.
	age := now.Sub(t.Updated)
	if playing && !t.Updated.IsZero() && age >= 0 && age <= 30*time.Minute && !math.IsNaN(t.Rate) && t.Rate >= .25 && t.Rate <= 4 {
		delta := int64(float64(age) / 100 * t.Rate)
		pos += min(delta, t.End-pos)
	}
	return pos
}
func (m MediaSession) SeekTarget(action string) (int64, bool) {
	v, ok := strings.CutPrefix(action, "seek:")
	if !ok || !m.Active || !m.CanSeek || !m.Timeline.Seekable() {
		return 0, false
	}
	n, e := strconv.Atoi(v)
	if e != nil || n < 0 || n > 100 {
		return 0, false
	}
	t := m.Timeline
	target := t.Start + (t.End-t.Start)*int64(n)/100
	return max(t.MinSeek, min(t.MaxSeek, target)), true
}
func (m MediaSession) SameTimeline(other MediaSession) bool {
	a, b := m.Timeline, other.Timeline
	return m.SameTarget(other) && a.Seekable() && b.Seekable() && a.Start == b.Start && a.End == b.End && a.MinSeek == b.MinSeek && a.MaxSeek == b.MaxSeek
}

// Verify the exact still-current target before sending a queued control.
func (m MediaSession) MatchesCommand(expected MediaSession, action string) bool {
	return m.SameTarget(expected) && m.Can(action) && (!strings.HasPrefix(action, "seek:") || m.SameTimeline(expected))
}
