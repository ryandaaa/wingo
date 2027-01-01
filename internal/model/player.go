package model

import (
	"path/filepath"
	"strings"
)

const PlayerMaxTracks = 256
const PlayerSecond int64 = 10_000_000

type PlayerMediaState uint8

const (
	PlayerEmpty PlayerMediaState = iota
	PlayerStopped
	PlayerPlaying
	PlayerPaused
	PlayerShutdown
)

type PlayerSnapshot struct {
	State                          PlayerMediaState
	Known                          bool
	Position, Duration             int64 // Windows 100-nanosecond units
	PositionKnown, DurationKnown   bool
	Width, Height                  int32
	VideoKnown                     bool
	Volume                         float64
	VolumeKnown, Muted, MutedKnown bool
}
type PlayerRepeat uint8

const (
	PlayerRepeatOff PlayerRepeat = iota
	PlayerRepeatTrack
	PlayerRepeatList
)

type Player struct {
	Queue                      []string
	Index, QueueScroll         int
	Generation                 uint64
	Repeat                     PlayerRepeat
	Loading                    bool
	Snapshot                   PlayerSnapshot
	Error, Notice              string
	QueueOpen, Fullscreen      bool
	seenPlaying                bool
	lastPosition, lastDuration int64
}

func IsPlayerMedia(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".wav", ".mp3", ".m4a", ".aac", ".flac", ".wma", ".ogg", ".mp4", ".m4v", ".mov", ".avi", ".wmv", ".mkv", ".webm":
		return true
	}
	return false
}
func CleanPlayerQueue(paths []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, p := range paths {
		if len(out) >= PlayerMaxTracks {
			break
		}
		if !filepath.IsAbs(p) || strings.HasPrefix(p, `\\`) || len(p) > 4096 || strings.ContainsRune(p, 0) || !IsPlayerMedia(p) {
			continue
		}
		p = filepath.Clean(p)
		key := strings.ToLower(p)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, p)
	}
	return out
}
func (p *Player) SetQueue(paths []string) bool {
	q := CleanPlayerQueue(paths)
	if len(q) == 0 {
		return false
	}
	p.Queue = q
	p.QueueScroll = 0
	p.QueueOpen = len(q) > 1
	return p.Select(0)
}
func (p *Player) Current() string {
	if p.Index < 0 || p.Index >= len(p.Queue) {
		return ""
	}
	return p.Queue[p.Index]
}
func (p *Player) Select(index int) bool {
	if index < 0 || index >= len(p.Queue) {
		return false
	}
	p.Index = index
	p.Generation++
	p.Loading = true
	p.Error = ""
	p.Notice = ""
	p.Snapshot = PlayerSnapshot{}
	p.seenPlaying = false
	p.lastPosition, p.lastDuration = 0, 0
	return true
}

// Clear an end latch when the user seeks or explicitly stops, not while
// ordinary playing samples arrive.
func (p *Player) CancelEndLatch() { p.seenPlaying = false; p.lastPosition, p.lastDuration = 0, 0 }
func (p *Player) NextIndex() int {
	if p.Current() == "" {
		return -1
	}
	if p.Repeat == PlayerRepeatTrack {
		return p.Index
	}
	if p.Index+1 < len(p.Queue) {
		return p.Index + 1
	}
	if p.Repeat == PlayerRepeatList {
		return 0
	}
	return -1
}

// An end transition is accepted only after observing actual playback near
// the known duration. A stop, unknown sample, or failed open cannot invent
// an end event or start an unrelated next file.
func (p *Player) Observe(s PlayerSnapshot) int {
	previous := p.Snapshot
	p.Snapshot = s
	if !s.Known {
		p.CancelEndLatch()
		return -1
	}
	if s.State == PlayerStopped || s.State == PlayerPaused || s.State == PlayerPlaying {
		p.Loading = false
	}
	if s.State == PlayerPlaying {
		p.seenPlaying = true
		if s.PositionKnown && s.DurationKnown && s.Duration > 0 && s.Position >= 0 && s.Position <= s.Duration {
			p.lastPosition, p.lastDuration = s.Position, s.Duration
		} else {
			p.lastPosition, p.lastDuration = 0, 0
		}
		return -1
	}
	if s.State == PlayerPaused {
		p.CancelEndLatch()
		return -1
	}
	if s.State == PlayerStopped && previous.Known && previous.State == PlayerPlaying && p.seenPlaying {
		near := p.lastDuration > 0 && p.lastPosition > 0 && p.lastDuration-p.lastPosition >= 0 && p.lastDuration-p.lastPosition <= PlayerSecond
		if s.PositionKnown && s.DurationKnown && s.Duration > 0 && s.Position >= s.Duration {
			near = true
		}
		p.CancelEndLatch()
		if near {
			return p.NextIndex()
		}
	}
	p.CancelEndLatch()
	return -1
}
func (p *Player) SeekPosition(fraction float64) (int64, bool) {
	if !p.Snapshot.DurationKnown || p.Snapshot.Duration <= 0 || fraction != fraction || fraction < 0 || fraction > 1 {
		return 0, false
	}
	if fraction == 1 {
		return p.Snapshot.Duration, true
	}
	return int64(float64(p.Snapshot.Duration) * fraction), true
}
